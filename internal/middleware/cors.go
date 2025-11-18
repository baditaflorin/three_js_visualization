package middleware

import (
	"net/http"

	"github.com/baditaflorin/three_js_visualization/internal/config"
	"github.com/baditaflorin/three_js_visualization/internal/validator"
)

// CORSMiddleware provides CORS handling with origin validation
func CORSMiddleware(cfg *config.Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")

			// Validate and sanitize origin
			cleanOrigin, err := validator.ValidateOrigin(origin)
			if err != nil {
				// Invalid origin, but don't block the request
				// Just don't set CORS headers
				next.ServeHTTP(w, r)
				return
			}

			// Check if origin is allowed
			if cleanOrigin != "" && cfg.IsOriginAllowed(cleanOrigin) {
				w.Header().Set("Access-Control-Allow-Origin", cleanOrigin)
				w.Header().Set("Access-Control-Allow-Credentials", "true")
			} else if cfg.IsOriginAllowed("*") {
				// Wildcard is allowed (only in non-production)
				w.Header().Set("Access-Control-Allow-Origin", "*")
			}

			// Set other CORS headers
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-API-Key, Authorization")
			w.Header().Set("Access-Control-Max-Age", "3600")

			// Handle preflight requests
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusNoContent)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
