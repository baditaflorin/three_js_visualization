# Glowdrop Proxy - Secure HTTP Proxy & Game Platform

A production-ready, security-hardened HTTP proxy server with a browser-based game frontend. Built with Go, featuring comprehensive security controls, rate limiting, SSRF protection, and a full admin interface.

## 🔒 Security Features

### Core Security

- ✅ **Parameterized Queries**: No SQL injection vulnerabilities (no database currently used)
- ✅ **Input Validation**: Comprehensive validation and sanitization on all inputs
- ✅ **SSRF Protection**: Blocks private IPs, cloud metadata endpoints, and malicious patterns
- ✅ **Rate Limiting**: Per-IP and global rate limiting to prevent abuse
- ✅ **Authentication**: API key-based authentication with environment configuration
- ✅ **CORS Control**: Configurable origin validation (no wildcards in production)
- ✅ **Security Headers**: CSP, X-Frame-Options, HSTS, and more
- ✅ **Request Size Limits**: Prevents memory exhaustion attacks
- ✅ **Panic Recovery**: Graceful error handling without information leakage

### Resilience Features

- ✅ **Graceful Shutdown**: Proper connection draining on SIGTERM/SIGINT
- ✅ **Health Checks**: `/health`, `/ready`, and `/metrics` endpoints
- ✅ **Timeouts**: Configurable timeouts for all operations
- ✅ **Circuit Breaker**: Protected HTTP client with redirect validation
- ✅ **Structured Logging**: Request/response logging without sensitive data

## 📋 Architecture

### Project Structure

```
.
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
├── internal/
│   ├── config/                  # Configuration management
│   │   ├── config.go           # Env-driven config with validation
│   │   └── config_test.go      # Config tests
│   ├── handlers/                # HTTP request handlers
│   │   ├── check.go            # HTTP check endpoint
│   │   ├── favicon.go          # Favicon proxy endpoint
│   │   └── health.go           # Health check endpoints
│   ├── middleware/              # HTTP middleware
│   │   ├── auth.go             # API key authentication
│   │   ├── cors.go             # CORS handling
│   │   ├── ratelimit.go        # Rate limiting
│   │   └── security.go         # Security headers & panic recovery
│   ├── security/                # Security utilities
│   │   └── ssrf.go             # SSRF-protected HTTP client
│   ├── server/                  # Server setup
│   │   └── server.go           # HTTP server with middleware chain
│   └── validator/               # Input validation
│       ├── validator.go        # Comprehensive input validation
│       └── validator_test.go   # Validation tests
├── tests/
│   ├── integration/             # Integration tests
│   └── security/                # Security-focused tests
├── web/
│   ├── admin/                   # Admin GUI
│   │   └── index.html          # Config & testing interface
│   └── static/                  # Game frontend
│       └── index.html          # Glowdrop game
├── deployments/
├── scripts/
├── .env.example                 # Environment configuration template
├── Dockerfile                   # Multi-stage production build
├── docker-compose.yml          # Docker Compose setup
├── Makefile                    # Build & development commands
└── README.md                   # This file
```

### Middleware Chain

Requests flow through middleware in this order:

1. **Panic Recovery** - Catches all panics
2. **Logging** - Logs requests/responses
3. **Security Headers** - Adds security headers
4. **CORS** - Handles CORS preflight and validation
5. **Request Size Limit** - Prevents large payloads
6. **Rate Limiting** - Enforces rate limits
7. **Authentication** - Validates API keys
8. **Handler** - Processes the request

## 🚀 Quick Start

### Prerequisites

- Go 1.21+ (for local development)
- Docker & Docker Compose (for containerized deployment)
- Make (optional, for convenience commands)

### Local Development

1. **Clone and setup:**

```bash
git clone <repository>
cd three_js_visualization
```

2. **Configure environment:**

```bash
cp .env.example .env
# Edit .env with your configuration
```

3. **Install dependencies:**

```bash
make deps
```

4. **Run tests:**

```bash
make test-all
```

5. **Run the server:**

```bash
make run
```

6. **Access the application:**

- Game: http://localhost:8080/
- Admin Panel: http://localhost:8080/admin/
- Health Check: http://localhost:8080/health

### Docker Deployment

1. **Build and run:**

```bash
make docker-build
make docker-run
```

Or with docker-compose:

```bash
make docker-compose-up
```

2. **Stop:**

```bash
make docker-stop
# or
make docker-compose-down
```

## ⚙️ Configuration

All configuration is done via environment variables. See `.env.example` for all options.

### Essential Variables

| Variable | Description | Required | Default |
|----------|-------------|----------|---------|
| `ENVIRONMENT` | Environment: development, staging, production | No | development |
| `SERVER_PORT` | Server port | No | 8080 |
| `API_KEY` | API key for authentication | Yes (production) | - |
| `ALLOWED_ORIGINS` | Comma-separated CORS origins | No | * |
| `ENABLE_SSRF_PROTECTION` | Enable SSRF protection | No | true |

### Security Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `BLOCK_PRIVATE_IPS` | Block private IP ranges | true |
| `BLOCK_CLOUD_METADATA` | Block cloud metadata endpoints | true |
| `MAX_REQUEST_BODY_SIZE` | Max request size in bytes | 1048576 (1MB) |
| `RATE_LIMIT_PER_IP` | Requests per minute per IP | 60 |
| `RATE_LIMIT_GLOBAL` | Total requests per minute | 1000 |

### Generating API Keys

```bash
make generate-api-key
# or
openssl rand -hex 32
```

## 🧪 Testing

### Run All Tests

```bash
make test-all
```

### Test Categories

```bash
make test-unit           # Unit tests only
make test-integration    # Integration tests
make test-security       # Security tests
make test-coverage       # Generate coverage report
```

### Test Coverage

The test suite includes:

- ✅ Unit tests for configuration, validation, and security
- ✅ Integration tests for HTTP endpoints
- ✅ Security tests for SSRF, auth, CORS, and injection attempts
- ✅ Malformed input handling
- ✅ Rate limiting behavior
- ✅ Error handling and recovery

## 🔍 API Endpoints

### Core API

#### POST /check

Check HTTP endpoint status.

**Request:**
```json
{
  "url": "https://example.com",
  "port": 443,
  "method": "GET"
}
```

**Response:**
```json
{
  "status": "success",
  "code": 200,
  "message": "OK",
  "url": "https://example.com:443",
  "time": "123ms"
}
```

**Headers:**
- `X-API-Key: your-api-key` (required in production)

#### GET /get-icon

Fetch website favicon.

**Request:**
```
GET /get-icon?url=https://github.com
```

**Response:**
- Binary image data (image/x-icon, image/png, etc.)

### Health & Monitoring

- `GET /health` - Health check (always returns 200 if server is up)
- `GET /ready` - Readiness check
- `GET /metrics` - Basic metrics

### Admin Panel

- `GET /admin/` - Configuration and testing GUI

## 🛡️ Security Best Practices

### Production Deployment

1. **Always set API_KEY:**
```bash
API_KEY=$(openssl rand -hex 32)
```

2. **Configure allowed origins:**
```bash
ALLOWED_ORIGINS=https://yourdomain.com,https://app.yourdomain.com
```

3. **Enable all security features:**
```bash
ENABLE_SSRF_PROTECTION=true
BLOCK_PRIVATE_IPS=true
BLOCK_CLOUD_METADATA=true
```

4. **Use HTTPS:**
- Deploy behind a reverse proxy (nginx, Caddy) with TLS
- Set `ENVIRONMENT=production` to enable HSTS

5. **Monitor and log:**
```bash
docker-compose logs -f glowdrop-proxy
```

### SSRF Protection

The following are automatically blocked:

- Private IP ranges (10.0.0.0/8, 192.168.0.0/16, 172.16.0.0/12)
- Loopback addresses (127.0.0.0/8, ::1)
- Link-local addresses (169.254.0.0/16)
- Cloud metadata endpoints (169.254.169.254)
- URLs containing credentials (user:pass@)
- Path traversal attempts (..)

### Rate Limiting

Default limits:
- 60 requests/minute per IP
- 1000 requests/minute globally
- 10 burst allowance

Customize in .env:
```bash
RATE_LIMIT_PER_IP=100
RATE_LIMIT_GLOBAL=2000
RATE_LIMIT_BURST=20
```

## 🔧 Development

### Available Make Commands

```bash
make help              # Show all commands
make build            # Build binary
make run              # Run with .env
make test             # Run all tests
make fmt              # Format code
make lint             # Run linters
make docker-build     # Build Docker image
make clean            # Clean build artifacts
make pre-commit       # Pre-commit checks
```

### Code Quality

Before committing:

```bash
make pre-commit
```

This runs:
- Code formatting (`go fmt`)
- Linting (`go vet`)
- All tests with coverage

### Adding New Endpoints

1. Create handler in `internal/handlers/`
2. Implement input validation using `internal/validator/`
3. Register in `internal/server/server.go`
4. Add tests in `tests/integration/`
5. Update documentation

## 📊 Monitoring

### Health Checks

```bash
curl http://localhost:8080/health
curl http://localhost:8080/ready
curl http://localhost:8080/metrics
```

### Docker Health

```bash
docker ps  # Check health status
docker logs glowdrop-proxy
```

### Metrics

Basic metrics available at `/metrics`:
- Uptime
- Timestamp

## 🐛 Troubleshooting

### Server won't start

1. Check .env configuration:
```bash
make check-env
```

2. Verify port is available:
```bash
lsof -i :8080
```

3. Check logs:
```bash
docker-compose logs glowdrop-proxy
```

### Tests failing

1. Clean and rebuild:
```bash
make clean
make deps
make test-all
```

2. Check Go version:
```bash
go version  # Requires 1.21+
```

### SSRF protection too strict

Disable in development only:

```bash
ENABLE_SSRF_PROTECTION=false
```

**Never disable in production!**

## 📝 License

MIT License

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make changes with tests
4. Run `make pre-commit`
5. Submit pull request

## 📞 Support

- Report issues: GitHub Issues
- Documentation: This README
- Security issues: Please report responsibly

---

**Built with security, resilience, and clean design in mind.**
