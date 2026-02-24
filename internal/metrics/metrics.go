package metrics

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	// Attack metrics
	attackEventsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "honeypot_attack_events_total",
			Help: "Total number of attack events detected",
		},
		[]string{"attack_type", "endpoint"},
	)

	attackDepth = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "honeypot_attack_depth",
			Help:    "Depth that attackers go into the honeypot (how many requests)",
			Buckets: prometheus.LinearBuckets(1, 5, 20), // 1, 6, 11, 16, ... up to 96
		},
		[]string{"attack_type", "ip"},
	)

	attackDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "honeypot_attack_duration_seconds",
			Help:    "Duration of time attackers spend in the honeypot",
			Buckets: []float64{0.1, 0.5, 1, 5, 10, 30, 60, 300, 600}, // 100ms to 10 minutes
		},
		[]string{"attack_type"},
	)

	// HTTP metrics
	httpRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "honeypot_http_requests_total",
			Help: "Total HTTP requests",
		},
		[]string{"method", "path", "status"},
	)

	httpRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "honeypot_http_request_duration_seconds",
			Help:    "HTTP request duration",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path"},
	)

	// Session tracking
	attackerSessions = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "honeypot_active_attacker_sessions",
			Help: "Number of active attacker sessions",
		},
		[]string{"ip"},
	)
)

func init() {
	// Register all metrics
	prometheus.MustRegister(attackEventsTotal)
	prometheus.MustRegister(attackDepth)
	prometheus.MustRegister(attackDuration)
	prometheus.MustRegister(httpRequestsTotal)
	prometheus.MustRegister(httpRequestDuration)
	prometheus.MustRegister(attackerSessions)
}

// RecordAttack records an attack event
func RecordAttack(attackType, endpoint string) {
	attackEventsTotal.WithLabelValues(attackType, endpoint).Inc()
}

// RecordAttackDepth records how deep an attacker has gone
func RecordAttackDepth(attackType, ip string, depth int) {
	attackDepth.WithLabelValues(attackType, ip).Observe(float64(depth))
}

// RecordAttackDuration records how long an attacker has been active
func RecordAttackDuration(attackType string, duration time.Duration) {
	attackDuration.WithLabelValues(attackType).Observe(duration.Seconds())
}

// SetActiveSession sets the number of active sessions for an IP
func SetActiveSession(ip string, active bool) {
	if active {
		attackerSessions.WithLabelValues(ip).Set(1)
	} else {
		attackerSessions.WithLabelValues(ip).Set(0)
	}
}

// MuxPromMiddleware creates middleware for Gorilla Mux to track HTTP metrics
func MuxPromMiddleware() mux.MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			method := r.Method
			path := r.URL.Path

			// Create a response writer wrapper to capture status code
			wrapped := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

			next.ServeHTTP(wrapped, r)

			status := strconv.Itoa(wrapped.statusCode)
			httpRequestsTotal.WithLabelValues(method, path, status).Inc()
			httpRequestDuration.WithLabelValues(method, path).Observe(time.Since(start).Seconds())
		})
	}
}

// MetricsHandler returns the Prometheus metrics handler
func MetricsHandler() http.Handler {
	return promhttp.Handler()
}

// responseWriter wraps http.ResponseWriter to capture status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}
