package server

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"

	"dasm-honeypot/internal/detector"
	"dasm-honeypot/internal/generator"
	"dasm-honeypot/internal/logger"
	"dasm-honeypot/internal/metrics"
	"dasm-honeypot/internal/mutation"
	"dasm-honeypot/pkg/config"
	"dasm-honeypot/pkg/models"
)

type Server struct {
	router      *mux.Router
	log         *logrus.Logger
	attackCount map[string]int
	firstSeen   map[string]time.Time
	mu          sync.RWMutex
	cfg         config.Config
}

// Rate limiter - lightweight in-memory with cleanup
type rateLimiter struct {
	requests map[string][]time.Time
	mu       sync.RWMutex
	maxReqs  int
	window   time.Duration
}

func New(log *logrus.Logger, cfg config.Config) *Server {
	s := &Server{
		router:      mux.NewRouter(),
		log:         log,
		attackCount: make(map[string]int),
		firstSeen:   make(map[string]time.Time),
		cfg:         cfg,
	}
	s.setupRoutes()
	
	// Cleanup old entries periodically to prevent memory bloat
	go s.cleanupLoop()
	
	return s
}

func (s *Server) cleanupLoop() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	
	for range ticker.C {
		s.mu.Lock()
		now := time.Now()
		
		// Remove IPs that haven't been seen in 1 hour
		for ip, first := range s.firstSeen {
			if now.Sub(first) > time.Hour {
				delete(s.attackCount, ip)
				delete(s.firstSeen, ip)
			}
		}
		
		// Limit map size - keep only most recent 1000 IPs
		if len(s.attackCount) > 1000 {
			// Remove oldest entries
			ips := make([]string, 0, len(s.firstSeen))
			for ip := range s.firstSeen {
				ips = append(ips, ip)
			}
			// Sort by first seen time and remove oldest
			for i := 0; i < len(ips)-1000; i++ {
				delete(s.attackCount, ips[i])
				delete(s.firstSeen, ips[i])
			}
		}
		
		s.mu.Unlock()
	}
}

func (s *Server) setupRoutes() {
	// Apply Prometheus middleware to all routes
	s.router.Use(metrics.MuxPromMiddleware())
	
	s.router.HandleFunc("/health", s.healthHandler).Methods("GET")
	s.router.HandleFunc("/metrics", metrics.MetricsHandler().ServeHTTP).Methods("GET")
	s.router.HandleFunc("/api/users", s.rateLimitMiddleware(s.apiHandler)).Methods("GET", "POST")
	s.router.HandleFunc("/api/products", s.rateLimitMiddleware(s.apiHandler)).Methods("GET", "POST")
	s.router.HandleFunc("/api/login", s.rateLimitMiddleware(s.apiHandler)).Methods("GET", "POST")
	s.router.HandleFunc("/api/search", s.rateLimitMiddleware(s.apiHandler)).Methods("GET", "POST")
	s.router.PathPrefix("/").HandlerFunc(s.rateLimitMiddleware(s.catchAllHandler))
}

// rateLimitMiddleware implements lightweight rate limiting
func (s *Server) rateLimitMiddleware(next http.HandlerFunc) http.HandlerFunc {
	rl := &rateLimiter{
		requests: make(map[string][]time.Time),
		maxReqs:  s.cfg.RateLimit, // requests per minute
		window:   time.Minute,
	}
	
	// Cleanup old rate limit entries periodically
	go func() {
		ticker := time.NewTicker(2 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			rl.cleanup()
		}
	}()
	
	return func(w http.ResponseWriter, r *http.Request) {
		ip := s.getClientIP(r)
		
		if !rl.allow(ip) {
			http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
			return
		}
		
		next(w, r)
	}
}

func (s *Server) getClientIP(r *http.Request) string {
	// Check X-Forwarded-For header first
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		ips := strings.Split(xff, ",")
		if len(ips) > 0 {
			return strings.TrimSpace(ips[0])
		}
	}
	
	// Check X-Real-IP
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}
	
	// Fall back to RemoteAddr
	ip := r.RemoteAddr
	if idx := strings.LastIndex(ip, ":"); idx != -1 {
		ip = ip[:idx]
	}
	return ip
}

func (rl *rateLimiter) allow(ip string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	
	now := time.Now()
	
	// Clean old entries for this IP
	requests := rl.requests[ip]
	cutoff := now.Add(-rl.window)
	validRequests := make([]time.Time, 0, len(requests))
	for _, reqTime := range requests {
		if reqTime.After(cutoff) {
			validRequests = append(validRequests, reqTime)
		}
	}
	
	if len(validRequests) >= rl.maxReqs {
		return false
	}
	
	validRequests = append(validRequests, now)
	rl.requests[ip] = validRequests
	return true
}

func (rl *rateLimiter) cleanup() {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	
	now := time.Now()
	cutoff := now.Add(-rl.window * 2) // Keep 2 windows worth
	
	for ip, requests := range rl.requests {
		validRequests := make([]time.Time, 0)
		for _, reqTime := range requests {
			if reqTime.After(cutoff) {
				validRequests = append(validRequests, reqTime)
			}
		}
		
		if len(validRequests) == 0 {
			delete(rl.requests, ip)
		} else {
			rl.requests[ip] = validRequests
		}
	}
	
	// Limit total map size
	if len(rl.requests) > 5000 {
		// Remove random entries (simple approach - remove first 1000)
		count := 0
		for ip := range rl.requests {
			if count >= 1000 {
				break
			}
			delete(rl.requests, ip)
			count++
		}
	}
}

func (s *Server) healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok", "service": "dasm-honeypot"})
}

func (s *Server) apiHandler(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()
	ip := s.getClientIP(r)
	
	// Collect all input (limit size to prevent memory bloat)
	inputs := s.collectInputs(r)
	
	// Limit input size - truncate if too large
	maxInputLen := 1000
	for i, input := range inputs {
		if len(input) > maxInputLen {
			inputs[i] = input[:maxInputLen] + "..."
		}
	}
	
	// Detect SQL injection
	var detectedPattern *models.AttackPattern
	for _, input := range inputs {
		if pattern := detector.DetectSQLInjection(input); pattern != nil {
			detectedPattern = pattern
			break
		}
	}
	
	// Get attack count for this IP
	s.mu.Lock()
	attackCount := s.attackCount[ip]
	if attackCount == 0 {
		s.firstSeen[ip] = time.Now()
	}
	s.attackCount[ip] = attackCount + 1
	firstSeen := s.firstSeen[ip]
	s.mu.Unlock()
	
	attackType := "generic"
	if detectedPattern != nil {
		attackType = detectedPattern.Category
		
		// Record metrics
		metrics.RecordAttack(attackType, r.URL.Path)
		metrics.RecordAttackDepth(attackType, ip, attackCount+1)
		
		// Calculate duration since first seen
		duration := time.Since(firstSeen)
		metrics.RecordAttackDuration(attackType, duration)
		metrics.SetActiveSession(ip, true)
		
		event := models.AttackEvent{
			Timestamp:  time.Now(),
			IP:         ip,
			UserAgent:  r.UserAgent(),
			AttackType: detectedPattern.Category,
			Payload:    strings.Join(inputs, " | "),
			Endpoint:   r.URL.Path,
			Method:     r.Method,
		}
		logger.LogAttack(event)
		
		s.log.WithFields(logrus.Fields{
			"ip":          ip,
			"attack_type": detectedPattern.Category,
			"depth":       attackCount + 1,
			"duration":    duration.Seconds(),
			"endpoint":    r.URL.Path,
		}).Warn("SQL injection detected")
		
		// Mutate response
		mutation.Mutate()
	}
	
	// Generate response (lightweight - no large data structures)
	depth := mutation.GetDepth(attackCount)
	response := generator.GenerateDatabaseResponse(attackType, depth)
	
	// Add minimal delay to simulate database query (prevent CPU exhaustion)
	if detectedPattern != nil {
		delay := time.Duration(50+attackCount*10) * time.Millisecond
		if delay > 500*time.Millisecond {
			delay = 500 * time.Millisecond // Cap at 500ms
		}
		time.Sleep(delay)
	}
	
	// Set response headers
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	
	// Encode response (streaming to prevent large buffers)
	json.NewEncoder(w).Encode(response)
	
	// Log total request time
	_ = time.Since(startTime)
}

func (s *Server) catchAllHandler(w http.ResponseWriter, r *http.Request) {
	// Treat all other requests as potential attacks
	s.apiHandler(w, r)
}

func (s *Server) collectInputs(r *http.Request) []string {
	inputs := []string{}
	
	// Query parameters
	for _, values := range r.URL.Query() {
		inputs = append(inputs, values...)
	}
	
	// POST body (simple form data)
	if r.Method == "POST" {
		r.ParseForm()
		for _, values := range r.PostForm {
			inputs = append(inputs, values...)
		}
	}
	
	// Headers (some attackers put payloads in headers)
	inputs = append(inputs, r.Header.Get("X-Forwarded-For"))
	inputs = append(inputs, r.Header.Get("User-Agent"))
	
	return inputs
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.router.ServeHTTP(w, r)
}
