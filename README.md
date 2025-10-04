# Assistant Bot

A production-ready Telegram bot for voice and audio transcription with calendar integration.

## Features

- 🎙️ **Voice & Audio Transcription** - Processes voice messages and audio files
- 🔄 **Webhook Integration** - Sends data to calendar and transcription services
- 🔐 **User Whitelist** - Only processes messages from whitelisted Telegram users
- 🏥 **Health Checks** - Kubernetes-ready liveness and readiness probes
- 📊 **Structured Logging** - Production-grade logging with zap
- 🔒 **Secure** - Runs as non-root user in Docker
- 🧹 **Auto Cleanup** - Automatically removes downloaded files
- 🚀 **Graceful Shutdown** - Handles SIGTERM/SIGINT properly
- ✅ **Well Tested** - Comprehensive unit tests with 43.6% coverage

## Architecture

```
assistant-bot/
├── cmd/
│   └── main.go                 # Application entry point
├── pkg/
│   ├── bot/                    # Telegram bot wrapper
│   ├── config/                 # Configuration management
│   ├── handler/                # Message handlers
│   ├── health/                 # Health check endpoints
│   └── testutil/               # Testing utilities
├── Dockerfile                  # Multi-stage Docker build
├── docker-compose.yml          # Docker Compose configuration
└── Makefile                    # Build and deployment commands
```

## Quick Start

### Prerequisites

- Go 1.23+
- Docker & Docker Compose (optional)
- Telegram Bot Token

### Environment Variables

```bash
# Required
BOT_TOKEN=your_telegram_bot_token
WEBHOOK=https://your-calendar-webhook.com/endpoint
TRANSCRIPTION_WEBHOOK=https://your-transcription-webhook.com/endpoint
WHITE_LIST=123456789,987654321  # Comma-separated list of allowed Telegram user IDs

# Optional
HEALTH_CHECK_PORT=8080  # Default: 8080
```

### Running Locally

```bash
# Setup environment
cp .env.example .env
# Edit .env with your credentials

# Run directly
make run

# Or build and run
make build
./bin/assistant-bot
```

### Running with Docker

```bash
# Build Docker image
make docker-build

# Run with docker-compose
make docker-run

# View logs
make docker-logs

# Stop
make docker-stop
```

## Development

### Running Tests

```bash
# Run all tests
make test

# Run tests with coverage
make test-coverage

# Run tests with race detection
go test -race ./...
```

### Test Coverage

Current coverage by package:
- `pkg/config`: 100.0%
- `pkg/health`: 76.7%
- `pkg/bot`: 75.0%
- `pkg/testutil`: 74.6%
- `pkg/handler`: 28.0%

**Overall: 43.6%**

### Code Quality

```bash
# Format code
make fmt

# Run linters
make lint

# Tidy dependencies
make tidy
```

## API Endpoints

### Health Checks

- **`GET /health`** - Detailed health status with uptime
  ```json
  {
    "status": "healthy",
    "uptime": "1h23m45s",
    "timestamp": "2025-10-03T22:00:00Z"
  }
  ```

- **`GET /health/live`** - Kubernetes liveness probe
  ```json
  {"status": "alive"}
  ```

- **`GET /health/ready`** - Kubernetes readiness probe
  ```json
  {"status": "ready"}
  ```

## Deployment

### Docker

The application uses a multi-stage Docker build for optimal image size (~20MB).

**Security Features:**
- Runs as non-root user (uid:1000)
- Read-only root filesystem
- No new privileges
- Resource limits enforced

### Kubernetes

```yaml
apiVersion: v1
kind: Deployment
metadata:
  name: assistant-bot
spec:
  replicas: 1
  template:
    spec:
      containers:
      - name: assistant-bot
        image: assistant-bot:latest
        env:
        - name: BOT_TOKEN
          valueFrom:
            secretKeyRef:
              name: bot-secrets
              key: token
        livenessProbe:
          httpGet:
            path: /health/live
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 30
        readinessProbe:
          httpGet:
            path: /health/ready
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 10
```

## Monitoring

### Logging

All logs are structured using zap and include:
- User ID tracking
- File IDs
- Webhook URLs
- Error details
- Performance metrics

Example log output:
```json
{
  "level": "info",
  "msg": "Voice message processed successfully",
  "user_id": 12345,
  "text_length": 150,
  "timestamp": "2025-10-03T22:00:00Z"
}
```

### Metrics

Health check endpoints can be scraped by Prometheus or similar monitoring tools.

## Error Handling

The bot implements comprehensive error handling:
- User-friendly error messages sent to Telegram
- Detailed error logging for debugging
- Automatic file cleanup on errors
- Graceful degradation

## Makefile Commands

```bash
make build           # Build the application
make run             # Run the application locally
make test            # Run tests
make test-coverage   # Run tests with coverage
make clean           # Clean build artifacts
make docker-build    # Build Docker image
make docker-run      # Run with docker-compose
make docker-stop     # Stop docker-compose services
make docker-logs     # View logs
make lint            # Lint code
make fmt             # Format code
make tidy            # Tidy dependencies
make deps            # Install dependencies
make help            # Show help message
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Write tests for new features
4. Ensure all tests pass: `make test`
5. Format code: `make fmt`
6. Submit a pull request

## License

MIT License

## Support

For issues and questions, please open an issue on GitHub.
