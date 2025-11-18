package handlers

import (
	"encoding/json"
	"net/http"
	"time"
)

var startTime = time.Now()

// HealthHandler handles health check requests
type HealthHandler struct{}

// NewHealthHandler creates a new health handler
func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

// ServeHTTP handles the health check request
func (h *HealthHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	health := map[string]interface{}{
		"status": "healthy",
		"uptime": time.Since(startTime).String(),
		"time":   time.Now().UTC().Format(time.RFC3339),
	}

	respondJSON(w, http.StatusOK, health)
}

// ReadinessHandler handles readiness check requests
type ReadinessHandler struct{}

// NewReadinessHandler creates a new readiness handler
func NewReadinessHandler() *ReadinessHandler {
	return &ReadinessHandler{}
}

// ServeHTTP handles the readiness check request
func (h *ReadinessHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// In a real application, you might check dependencies here
	// (database connections, external services, etc.)

	ready := map[string]interface{}{
		"status": "ready",
		"time":   time.Now().UTC().Format(time.RFC3339),
	}

	respondJSON(w, http.StatusOK, ready)
}

// MetricsHandler provides basic metrics
type MetricsHandler struct{}

// NewMetricsHandler creates a new metrics handler
func NewMetricsHandler() *MetricsHandler {
	return &MetricsHandler{}
}

// ServeHTTP handles the metrics request
func (h *MetricsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	metrics := map[string]interface{}{
		"uptime_seconds": time.Since(startTime).Seconds(),
		"timestamp":      time.Now().UTC().Unix(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(metrics)
}
