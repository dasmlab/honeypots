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
	"dasm-honeypot/internal/mutation"
	"dasm-honeypot/pkg/models"
)

type Server struct {
	router      *mux.Router
	log         *logrus.Logger
	attackCount map[string]int
	mu          sync.RWMutex
}

func New(log *logrus.Logger) *Server {
	s := &Server{
		router:      mux.NewRouter(),
		log:         log,
		attackCount: make(map[string]int),
	}
	s.setupRoutes()
	return s
}

func (s *Server) setupRoutes() {
	s.router.HandleFunc("/health", s.healthHandler).Methods("GET")
	s.router.HandleFunc("/api/users", s.apiHandler).Methods("GET", "POST")
	s.router.HandleFunc("/api/products", s.apiHandler).Methods("GET", "POST")
	s.router.HandleFunc("/api/login", s.apiHandler).Methods("GET", "POST")
	s.router.HandleFunc("/api/search", s.apiHandler).Methods("GET", "POST")
	s.router.PathPrefix("/").HandlerFunc(s.catchAllHandler)
}

func (s *Server) healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok", "service": "dasm-honeypot"})
}

func (s *Server) apiHandler(w http.ResponseWriter, r *http.Request) {
	// Collect all input
	inputs := s.collectInputs(r)
	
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
	attackCount := s.attackCount[r.RemoteAddr]
	s.attackCount[r.RemoteAddr] = attackCount + 1
	s.mu.Unlock()
	
	// Log the attack
	if detectedPattern != nil {
		event := models.AttackEvent{
			Timestamp:  time.Now(),
			IP:         r.RemoteAddr,
			UserAgent:  r.UserAgent(),
			AttackType: detectedPattern.Category,
			Payload:    strings.Join(inputs, " | "),
			Endpoint:   r.URL.Path,
			Method:     r.Method,
		}
		logger.LogAttack(event)
		
		s.log.WithFields(logrus.Fields{
			"ip":         r.RemoteAddr,
			"attack_type": detectedPattern.Category,
			"payload":    event.Payload,
			"endpoint":   r.URL.Path,
		}).Warn("SQL injection detected")
		
		// Mutate response
		mutation.Mutate()
	}
	
	// Generate response
	depth := mutation.GetDepth(attackCount)
	response := generator.GenerateDatabaseResponse(
		func() string {
			if detectedPattern != nil {
				return detectedPattern.Category
			}
			return "generic"
		}(),
		depth,
	)
	
	// Add some delay to simulate database query
	if detectedPattern != nil {
		time.Sleep(time.Duration(50+attackCount*10) * time.Millisecond)
	}
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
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
