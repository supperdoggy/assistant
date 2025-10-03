# Quick Start Guide

Get your Assistant Bot up and running in 5 minutes!

## 📋 Prerequisites

- Telegram Bot Token (get one from [@BotFather](https://t.me/botfather))
- Webhook endpoints for calendar and transcription services
- Docker & Docker Compose (recommended) or Go 1.23+

## 🚀 Method 1: Docker (Recommended)

### Step 1: Clone and Setup

```bash
git clone <your-repo-url>
cd assistant-bot
```

### Step 2: Configure Environment

```bash
cp .env.example .env
```

Edit `.env`:
```bash
BOT_TOKEN=your_telegram_bot_token_here
WEBHOOK=https://your-calendar-webhook.com/endpoint
TRANSCRIPTION_WEBHOOK=https://your-transcription-webhook.com/endpoint
HEALTH_CHECK_PORT=8080  # Optional, defaults to 8080
```

### Step 3: Run with Docker Compose

```bash
make docker-run
```

That's it! Your bot is now running.

### Step 4: Verify It's Working

Check health:
```bash
curl http://localhost:8080/health
```

Expected response:
```json
{
  "status": "healthy",
  "uptime": "10s",
  "timestamp": "2025-10-03T22:00:00Z"
}
```

View logs:
```bash
make docker-logs
```

## 💻 Method 2: Local Development

### Step 1: Install Dependencies

```bash
go mod download
```

### Step 2: Configure Environment

```bash
cp .env.example .env
# Edit .env with your credentials
```

### Step 3: Run

```bash
make run
```

Or directly:
```bash
export BOT_TOKEN="your_token"
export WEBHOOK="https://your-webhook.com"
export TRANSCRIPTION_WEBHOOK="https://your-transcription.com"
go run ./cmd/main.go
```

## 🧪 Testing Your Bot

### 1. Send a Voice Message

Open Telegram, find your bot, and send a voice message. The bot will:
1. Download the voice message
2. Send it to your calendar webhook
3. Return the transcribed text
4. Clean up the downloaded file

### 2. Send an Audio File

Send an audio file (MP3, WAV, etc.). The bot will:
1. Download the audio file
2. Send it to your transcription webhook
3. Return the transcribed text
4. Clean up the downloaded file

### 3. Check Health Status

```bash
# Liveness check (for Kubernetes)
curl http://localhost:8080/health/live

# Readiness check (for Kubernetes)
curl http://localhost:8080/health/ready

# Full health status
curl http://localhost:8080/health
```

## 🔧 Common Commands

```bash
# Build the binary
make build

# Run tests
make test

# Run tests with coverage
make test-coverage

# Stop the bot (Docker)
make docker-stop

# View logs (Docker)
make docker-logs

# Clean build artifacts
make clean

# Format code
make fmt
```

## 📊 Monitoring

### View Logs

**Docker:**
```bash
docker-compose logs -f
```

**Direct:**
Logs are output to stdout in JSON format:
```json
{
  "level": "info",
  "msg": "Bot started successfully",
  "calendar_webhook": "https://...",
  "transcription_webhook": "https://...",
  "health_port": "8080"
}
```

### Health Monitoring

Set up monitoring on:
- `http://localhost:8080/health` - Detailed health
- `http://localhost:8080/health/live` - Liveness
- `http://localhost:8080/health/ready` - Readiness

## 🐛 Troubleshooting

### Bot not responding

1. Check if the bot is running:
   ```bash
   make docker-logs
   ```

2. Verify your bot token:
   ```bash
   curl https://api.telegram.org/bot<YOUR_TOKEN>/getMe
   ```

3. Check health endpoint:
   ```bash
   curl http://localhost:8080/health
   ```

### Webhook errors

Check logs for webhook-related errors:
```bash
docker-compose logs -f | grep webhook
```

Verify your webhook endpoints are accessible:
```bash
curl -I https://your-webhook-url.com
```

### File cleanup issues

Files are automatically cleaned up after processing. If you see files remaining:
1. Check logs for cleanup errors
2. Verify write permissions in the working directory
3. Files are named with pattern: `<file_id>.ogg` or `<file_id>.<ext>`

### Health check fails

If health checks return non-200 status:
1. Verify the port is correct in your configuration
2. Check if another service is using port 8080
3. Look for errors in the logs

## 🔄 Updating

### Docker

```bash
git pull
make docker-stop
make docker-build
make docker-run
```

### Local

```bash
git pull
go mod download
make build
./bin/assistant-bot
```

## 🛑 Stopping the Bot

### Docker
```bash
make docker-stop
```

Or:
```bash
docker-compose down
```

### Local
Press `Ctrl+C` - the bot will shut down gracefully.

## 📚 Next Steps

- Read [README.md](README.md) for full documentation
- Check [TESTING.md](TESTING.md) for testing information
- Review [Makefile](Makefile) for all available commands
- Configure resource limits in [docker-compose.yml](docker-compose.yml)

## 🆘 Getting Help

If you encounter issues:
1. Check the [Troubleshooting](#-troubleshooting) section
2. Review logs for error messages
3. Open an issue on GitHub with:
   - Error messages from logs
   - Your configuration (excluding sensitive data)
   - Steps to reproduce the issue

## 🎉 Success!

If everything is working, you should see in the logs:
```
Bot started successfully
```

And your Telegram bot should respond to voice and audio messages!

---

**Tip:** Run `make help` to see all available commands.
