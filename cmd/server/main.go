package main

import (
	"fmt"
	"log"
	"os"

	"github.com/baditaflorin/three_js_visualization/internal/config"
	"github.com/baditaflorin/three_js_visualization/internal/server"
)

func main() {
	// Set up logging
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load configuration: %v\n", err)
		fmt.Fprintf(os.Stderr, "\nPlease ensure all required environment variables are set.\n")
		fmt.Fprintf(os.Stderr, "See .env.example for reference.\n")
		os.Exit(1)
	}

	// Print configuration summary (without sensitive data)
	printConfigSummary(cfg)

	// Create and start server
	srv := server.New(cfg)

	log.Println("Server starting...")
	if err := srv.Start(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func printConfigSummary(cfg *config.Config) {
	log.Println("Configuration loaded successfully:")
	log.Printf("  Environment: %s", cfg.Server.Environment)
	log.Printf("  Port: %d", cfg.Server.Port)
	log.Printf("  SSRF Protection: %v", cfg.Security.EnableSSRFProtection)
	log.Printf("  Rate Limit (per IP): %d/min", cfg.Limits.RateLimitPerIP)
	log.Printf("  Rate Limit (global): %d/min", cfg.Limits.RateLimitGlobal)
	log.Printf("  Max Request Size: %d bytes", cfg.Security.MaxRequestBodySize)
	log.Printf("  Allowed Origins: %v", cfg.Security.AllowedOrigins)

	// Only log API key status, never the actual key
	if cfg.Security.APIKey != "" {
		log.Printf("  API Key: configured (%d characters)", len(cfg.Security.APIKey))
	} else {
		log.Printf("  API Key: not configured")
	}
}
