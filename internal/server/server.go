package server

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/baditaflorin/three_js_visualization/internal/config"
	"github.com/baditaflorin/three_js_visualization/internal/handlers"
	"github.com/baditaflorin/three_js_visualization/internal/middleware"
)

// Server represents the HTTP server
type Server struct {
	cfg         *config.Config
	httpServer  *http.Server
	rateLimiter *middleware.RateLimiter
}

// New creates a new server instance
func New(cfg *config.Config) *Server {
	return &Server{
		cfg:         cfg,
		rateLimiter: middleware.NewRateLimiter(cfg),
	}
}

// Start starts the HTTP server
func (s *Server) Start() error {
	// Create router
	mux := http.NewServeMux()

	// Register handlers
	s.registerHandlers(mux)

	// Build middleware chain
	handler := s.buildMiddlewareChain(mux)

	// Create HTTP server
	s.httpServer = &http.Server{
		Addr:         s.cfg.GetListenAddress(),
		Handler:      handler,
		ReadTimeout:  s.cfg.Server.ReadTimeout,
		WriteTimeout: s.cfg.Server.WriteTimeout,
		IdleTimeout:  s.cfg.Server.IdleTimeout,
	}

	// Start server in a goroutine
	errChan := make(chan error, 1)
	go func() {
		log.Printf("Starting server on %s (environment: %s)", s.cfg.GetListenAddress(), s.cfg.Server.Environment)
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errChan <- err
		}
	}()

	// Wait for interrupt signal or error
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-errChan:
		return fmt.Errorf("server error: %w", err)
	case sig := <-sigChan:
		log.Printf("Received signal: %v, initiating graceful shutdown...", sig)
		return s.Shutdown()
	}
}

// Shutdown performs graceful shutdown
func (s *Server) Shutdown() error {
	// Create shutdown context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Stop rate limiter cleanup routine
	s.rateLimiter.Stop()

	// Shutdown HTTP server
	log.Println("Shutting down HTTP server...")
	if err := s.httpServer.Shutdown(ctx); err != nil {
		return fmt.Errorf("server shutdown failed: %w", err)
	}

	log.Println("Server shutdown complete")
	return nil
}

// registerHandlers registers all HTTP handlers
func (s *Server) registerHandlers(mux *http.ServeMux) {
	// Health checks
	mux.Handle("/health", handlers.NewHealthHandler())
	mux.Handle("/ready", handlers.NewReadinessHandler())
	mux.Handle("/metrics", handlers.NewMetricsHandler())

	// API endpoints
	mux.Handle("/check", handlers.NewCheckHandler(s.cfg))
	mux.Handle("/get-icon", handlers.NewFaviconHandler(s.cfg))

	// Admin panel (no auth required to access the panel itself)
	adminFS := http.FileServer(http.Dir("web/admin"))
	mux.Handle("/admin/", http.StripPrefix("/admin/", adminFS))

	// Static files for the game
	fs := http.FileServer(http.Dir("web/static"))
	mux.Handle("/", fs)
}

// buildMiddlewareChain builds the middleware chain
func (s *Server) buildMiddlewareChain(handler http.Handler) http.Handler {
	// Apply middleware in reverse order (last to first)
	// Order matters: outer middleware wraps inner middleware

	// 1. Panic recovery (outermost - catches all panics)
	handler = middleware.PanicRecoveryMiddleware(handler)

	// 2. Logging (log all requests)
	handler = middleware.LoggingMiddleware(handler)

	// 3. Security headers (add to all responses)
	handler = middleware.SecurityHeadersMiddleware(s.cfg)(handler)

	// 4. CORS (handle CORS for all requests)
	handler = middleware.CORSMiddleware(s.cfg)(handler)

	// 5. Request size limit (prevent large payloads)
	handler = middleware.RequestSizeLimitMiddleware(s.cfg)(handler)

	// 6. Rate limiting (prevent abuse)
	handler = s.rateLimiter.Middleware(handler)

	// 7. Authentication (verify API keys)
	handler = middleware.AuthMiddleware(s.cfg)(handler)

	return handler
}
