package middleware

import (
	"net/http"
	"strings"

	"github.com/baditaflorin/three_js_visualization/internal/config"
)

// AuthMiddleware provides API key authentication
func AuthMiddleware(cfg *config.Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Skip authentication in development mode if API key is not set
			if cfg.IsDevelopment() && cfg.Security.APIKey == "" {
				next.ServeHTTP(w, r)
				return
			}

			// Skip authentication for health check and admin endpoints
			if r.URL.Path == "/health" || r.URL.Path == "/ready" || strings.HasPrefix(r.URL.Path, "/admin/") {
				next.ServeHTTP(w, r)
				return
			}

			// Extract API key from header
			apiKey := r.Header.Get("X-API-Key")
			if apiKey == "" {
				// Try Authorization header with Bearer scheme
				auth := r.Header.Get("Authorization")
				if strings.HasPrefix(auth, "Bearer ") {
					apiKey = strings.TrimPrefix(auth, "Bearer ")
				}
			}

			// Validate API key
			if apiKey == "" {
				respondUnauthorized(w, "missing API key")
				return
			}

			if apiKey != cfg.Security.APIKey {
				respondUnauthorized(w, "invalid API key")
				return
			}

			// API key is valid, proceed
			next.ServeHTTP(w, r)
		})
	}
}

func respondUnauthorized(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("WWW-Authenticate", "Bearer")
	w.WriteHeader(http.StatusUnauthorized)
	w.Write([]byte(`{"error":"unauthorized","message":"` + message + `"}`))
}
