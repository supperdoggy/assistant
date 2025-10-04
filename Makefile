.PHONY: build run test clean docker-build docker-run docker-stop lint help

# Variables
APP_NAME=assistant-bot
DOCKER_IMAGE=$(APP_NAME):latest
DOCKER_CONTAINER=$(APP_NAME)

# Build the application
build:
	@echo "Building application..."
	go build -o bin/$(APP_NAME) ./cmd/main.go

# Run the application locally
run:
	@echo "Running application..."
	go run ./cmd/main.go

# Run tests
test:
	@echo "Running tests..."
	go test -v -race ./...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	go test -v -race -coverprofile=coverage.out -covermode=atomic ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "\nCoverage Summary:"
	@go tool cover -func=coverage.out | tail -1

# Clean build artifacts
clean:
	@echo "Cleaning..."
	rm -rf bin/
	rm -f coverage.out coverage.html

# Build Docker image
docker-build:
	@echo "Building Docker image..."
	docker build -t $(DOCKER_IMAGE) .

# Run with docker-compose
docker-run:
	@echo "Starting with docker-compose..."
	docker-compose up -d

# Stop docker-compose services
docker-stop:
	@echo "Stopping docker-compose services..."
	docker-compose down

# View logs
docker-logs:
	@echo "Viewing logs..."
	docker-compose logs -f

# Lint code
lint:
	@echo "Running linters..."
	golangci-lint run ./...

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Tidy dependencies
tidy:
	@echo "Tidying dependencies..."
	go mod tidy

# Install dependencies
deps:
	@echo "Installing dependencies..."
	go mod download

create-image:
	docker build -t telegram-assistant-bot .

save-image:
	docker save telegram-assistant-bot:latest -o telegram-assistant-bot.tar

deploy:
	scp telegram-assistant-bot.tar root@music-services:/root/

# Help
help:
	@echo "Available commands:"
	@echo "  make build           - Build the application"
	@echo "  make run             - Run the application locally"
	@echo "  make test            - Run tests"
	@echo "  make test-coverage   - Run tests with coverage"
	@echo "  make clean           - Clean build artifacts"
	@echo "  make docker-build    - Build Docker image"
	@echo "  make docker-run      - Run with docker-compose"
	@echo "  make docker-stop     - Stop docker-compose services"
	@echo "  make docker-logs     - View logs"
	@echo "  make lint            - Lint code"
	@echo "  make fmt             - Format code"
	@echo "  make tidy            - Tidy dependencies"
	@echo "  make deps            - Install dependencies"
	@echo "  make help            - Show this help message"
