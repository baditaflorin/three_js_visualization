package handlers

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/baditaflorin/three_js_visualization/internal/config"
	"github.com/baditaflorin/three_js_visualization/internal/security"
	"github.com/baditaflorin/three_js_visualization/internal/validator"
)

// FaviconHandler handles favicon fetch requests
type FaviconHandler struct {
	cfg    *config.Config
	client *http.Client
}

// NewFaviconHandler creates a new favicon handler
func NewFaviconHandler(cfg *config.Config) *FaviconHandler {
	return &FaviconHandler{
		cfg:    cfg,
		client: security.CreateProtectedHTTPClient(cfg, cfg.Timeouts.FaviconFetch),
	}
}

// ServeHTTP handles the favicon request
func (h *FaviconHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Only accept GET requests
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "method_not_allowed", "only GET requests are allowed")
		return
	}

	// Get URL from query parameter
	rawURL := r.URL.Query().Get("url")
	if rawURL == "" {
		respondError(w, http.StatusBadRequest, "missing_parameter", "url parameter is required")
		return
	}

	// Validate the URL
	validated, err := validator.ValidateFaviconRequest(rawURL, h.cfg)
	if err != nil {
		if validationErr, ok := err.(*validator.ValidationError); ok {
			respondError(w, http.StatusBadRequest, "validation_error", validationErr.Message)
		} else {
			respondError(w, http.StatusBadRequest, "validation_error", "URL validation failed")
		}
		return
	}

	// Construct favicon URL
	faviconURL, err := constructFaviconURL(validated.URL)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid_url", "failed to construct favicon URL")
		return
	}

	// Fetch the favicon
	ctx, cancel := context.WithTimeout(r.Context(), h.cfg.Timeouts.FaviconFetch)
	defer cancel()

	if err := h.fetchAndProxyFavicon(ctx, w, faviconURL); err != nil {
		respondError(w, http.StatusBadGateway, "fetch_failed", "failed to fetch favicon")
		return
	}
}

// constructFaviconURL constructs the favicon URL from a base URL
func constructFaviconURL(baseURL string) (string, error) {
	parsed, err := url.Parse(baseURL)
	if err != nil {
		return "", fmt.Errorf("failed to parse URL: %w", err)
	}

	// Construct favicon URL: scheme://host/favicon.ico
	faviconURL := fmt.Sprintf("%s://%s/favicon.ico", parsed.Scheme, parsed.Host)
	return faviconURL, nil
}

// fetchAndProxyFavicon fetches the favicon and streams it to the response
func (h *FaviconHandler) fetchAndProxyFavicon(ctx context.Context, w http.ResponseWriter, faviconURL string) error {
	// Create request
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, faviconURL, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	// Set user agent
	req.Header.Set("User-Agent", "GlowdropProxy/1.0")

	// Perform request
	resp, err := h.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to fetch favicon: %w", err)
	}
	defer resp.Body.Close()

	// Check if the response is successful
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("favicon fetch returned status %d", resp.StatusCode)
	}

	// Validate content type (must be an image)
	contentType := resp.Header.Get("Content-Type")
	if !isImageContentType(contentType) {
		return fmt.Errorf("invalid content type: %s", contentType)
	}

	// Set response headers
	w.Header().Set("Content-Type", contentType)
	if contentLength := resp.Header.Get("Content-Length"); contentLength != "" {
		w.Header().Set("Content-Length", contentLength)
	}

	// Cache control
	w.Header().Set("Cache-Control", "public, max-age=3600")

	// Stream the favicon to the response
	_, err = io.Copy(w, resp.Body)
	return err
}

// isImageContentType checks if a content type is an image
func isImageContentType(contentType string) bool {
	// Remove charset and other parameters
	if idx := strings.Index(contentType, ";"); idx != -1 {
		contentType = contentType[:idx]
	}

	contentType = strings.TrimSpace(strings.ToLower(contentType))

	validTypes := []string{
		"image/x-icon",
		"image/vnd.microsoft.icon",
		"image/ico",
		"image/icon",
		"image/png",
		"image/jpeg",
		"image/jpg",
		"image/gif",
		"image/svg+xml",
		"image/webp",
	}

	for _, valid := range validTypes {
		if contentType == valid {
			return true
		}
	}

	return false
}
