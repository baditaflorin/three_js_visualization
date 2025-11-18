.PHONY: help build run test test-unit test-integration test-security test-all clean deps docker-build docker-run docker-stop lint fmt vet security-scan

# Variables
BINARY_NAME=glowdrop-proxy
DOCKER_IMAGE=glowdrop-proxy:latest
GO=go
GOFLAGS=-v

# Default target
help: ## Show this help message
	@echo "Glowdrop Proxy - Build & Development Commands"
	@echo ""
	@echo "Usage: make [target]"
	@echo ""
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

# Build
build: ## Build the application binary
	@echo "Building $(BINARY_NAME)..."
	$(GO) build $(GOFLAGS) -o bin/$(BINARY_NAME) cmd/server/main.go
	@echo "Build complete: bin/$(BINARY_NAME)"

build-linux: ## Build for Linux (production)
	@echo "Building for Linux..."
	GOOS=linux GOARCH=amd64 $(GO) build $(GOFLAGS) -o bin/$(BINARY_NAME)-linux cmd/server/main.go
	@echo "Build complete: bin/$(BINARY_NAME)-linux"

# Dependencies
deps: ## Download and tidy dependencies
	@echo "Downloading dependencies..."
	$(GO) mod download
	$(GO) mod tidy
	@echo "Dependencies updated"

# Run
run: ## Run the application (requires .env file)
	@if [ ! -f .env ]; then \
		echo "Error: .env file not found. Copy .env.example to .env and configure it."; \
		exit 1; \
	fi
	@echo "Starting server..."
	@set -a && . ./.env && set +a && $(GO) run cmd/server/main.go

dev: ## Run in development mode with hot reload (requires .env)
	@if [ ! -f .env ]; then \
		cp .env.example .env; \
		echo "Created .env from .env.example - please configure it"; \
	fi
	@echo "Running in development mode..."
	@set -a && . ./.env && set +a && $(GO) run cmd/server/main.go

# Testing
test: test-all ## Run all tests

test-unit: ## Run unit tests only
	@echo "Running unit tests..."
	$(GO) test -v ./internal/config/...
	$(GO) test -v ./internal/validator/...

test-integration: ## Run integration tests
	@echo "Running integration tests..."
	$(GO) test -v ./tests/integration/...

test-security: ## Run security tests
	@echo "Running security tests..."
	$(GO) test -v ./tests/security/...

test-all: ## Run all tests with coverage
	@echo "Running all tests with coverage..."
	$(GO) test -v -race -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

test-coverage: ## Show test coverage
	@echo "Generating coverage report..."
	$(GO) test -coverprofile=coverage.out ./...
	$(GO) tool cover -func=coverage.out
	@echo ""
	@echo "Detailed HTML report: make test-all"

# Code Quality
fmt: ## Format code
	@echo "Formatting code..."
	$(GO) fmt ./...

vet: ## Run go vet
	@echo "Running go vet..."
	$(GO) vet ./...

lint: fmt vet ## Run linters (fmt + vet)
	@echo "Code quality checks complete"

# Security
security-scan: ## Run security vulnerability scan
	@echo "Running security scan..."
	@which gosec > /dev/null || (echo "Installing gosec..." && go install github.com/securego/gosec/v2/cmd/gosec@latest)
	gosec ./...

# Docker
docker-build: ## Build Docker image
	@echo "Building Docker image..."
	docker build -t $(DOCKER_IMAGE) .
	@echo "Docker image built: $(DOCKER_IMAGE)"

docker-run: ## Run Docker container
	@if [ ! -f .env ]; then \
		echo "Error: .env file not found. Copy .env.example to .env and configure it."; \
		exit 1; \
	fi
	@echo "Starting Docker container..."
	docker run -d \
		--name glowdrop-proxy \
		--env-file .env \
		-p 8080:8080 \
		$(DOCKER_IMAGE)
	@echo "Container started. View logs: docker logs -f glowdrop-proxy"

docker-stop: ## Stop and remove Docker container
	@echo "Stopping Docker container..."
	docker stop glowdrop-proxy || true
	docker rm glowdrop-proxy || true
	@echo "Container stopped"

docker-compose-up: ## Start with docker-compose
	@if [ ! -f .env ]; then \
		echo "Error: .env file not found. Copy .env.example to .env and configure it."; \
		exit 1; \
	fi
	docker-compose up -d
	@echo "Services started. View logs: docker-compose logs -f"

docker-compose-down: ## Stop docker-compose services
	docker-compose down

# Cleanup
clean: ## Clean build artifacts
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	rm -f coverage.out coverage.html
	$(GO) clean
	@echo "Clean complete"

clean-all: clean ## Clean everything including Docker
	@echo "Removing Docker artifacts..."
	docker-compose down -v 2>/dev/null || true
	docker rmi $(DOCKER_IMAGE) 2>/dev/null || true
	@echo "Full clean complete"

# Installation
install: build ## Install binary to $GOPATH/bin
	@echo "Installing $(BINARY_NAME)..."
	$(GO) install cmd/server/main.go
	@echo "Installed to $(GOPATH)/bin"

# Development helpers
check-env: ## Validate .env configuration
	@if [ ! -f .env ]; then \
		echo "Error: .env file not found"; \
		exit 1; \
	fi
	@echo "Checking .env configuration..."
	@set -a && . ./.env && set +a && $(GO) run -tags validate cmd/server/main.go --validate-config 2>&1 || echo "Note: Config validation requires --validate-config flag support"

generate-api-key: ## Generate a secure API key
	@echo "Generated API key:"
	@openssl rand -hex 32 || head -c 32 /dev/urandom | base64

# Quick checks before commit
pre-commit: fmt vet test-all ## Run pre-commit checks (fmt, vet, test)
	@echo "✓ Pre-commit checks passed"

# Production deployment
deploy-build: clean deps build-linux ## Build production-ready binary
	@echo "Production build complete"
	@echo "Binary: bin/$(BINARY_NAME)-linux"
	@echo "Next steps:"
	@echo "  1. Upload binary to server"
	@echo "  2. Configure .env on server"
	@echo "  3. Run: ./$(BINARY_NAME)-linux"
