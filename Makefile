.PHONY: help build run test clean docker-up docker-down migrate-up migrate-down

# Variables
APP_NAME=segundo-cerebro
DOCKER_COMPOSE=docker-compose
GO=go
GOTEST=$(GO) test
GOBUILD=$(GO) build
MAIN_PATH=./cmd/api

# Default target
help:
	@echo "Available targets:"
	@echo "  make build        - Build the application"
	@echo "  make run          - Run the application"
	@echo "  make test         - Run tests"
	@echo "  make test-coverage - Run tests with coverage"
	@echo "  make clean        - Clean build artifacts"
	@echo "  make docker-up    - Start Docker containers"
	@echo "  make docker-down  - Stop Docker containers"
	@echo "  make migrate-up   - Run database migrations"
	@echo "  make migrate-down - Rollback database migrations"
	@echo "  make lint         - Run linters"
	@echo "  make fmt          - Format code"
	@echo "  make dev          - Run in development mode"

# Build the application
build:
	@echo "Building $(APP_NAME)..."
	$(GOBUILD) -o bin/$(APP_NAME) $(MAIN_PATH)
	@echo "Build complete: bin/$(APP_NAME)"

# Run the application
run:
	@echo "Running $(APP_NAME)..."
	$(GO) run $(MAIN_PATH)

# Run in development mode with air (hot reload)
dev:
	@which air > /dev/null || (echo "Installing air..." && go install github.com/cosmtrek/air@latest)
	@echo "Starting development server with hot reload..."
	@air

# Run tests
test:
	@echo "Running tests..."
	$(GOTEST) -v ./...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf bin/
	@rm -f coverage.out coverage.html
	@echo "Clean complete"

# Start Docker containers
docker-up:
	@echo "Starting Docker containers..."
	$(DOCKER_COMPOSE) up -d
	@echo "Containers started"

# Stop Docker containers
docker-down:
	@echo "Stopping Docker containers..."
	$(DOCKER_COMPOSE) down
	@echo "Containers stopped"

# Database migrations
migrate-up:
	@echo "Running migrations..."
	@psql -U postgres -d segundo_cerebro -f ../../segundo-cerebro-schema.sql
	@echo "Migrations complete"

migrate-down:
	@echo "Rolling back migrations..."
	@psql -U postgres -d segundo_cerebro -c "DROP SCHEMA public CASCADE; CREATE SCHEMA public;"
	@echo "Rollback complete"

# Lint code
lint:
	@which golangci-lint > /dev/null || (echo "Installing golangci-lint..." && go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
	@echo "Running linters..."
	@golangci-lint run ./...

# Format code
fmt:
	@echo "Formatting code..."
	@gofmt -s -w .
	@$(GO) mod tidy
	@echo "Format complete"

# Install dependencies
deps:
	@echo "Installing dependencies..."
	@$(GO) mod download
	@$(GO) mod verify
	@echo "Dependencies installed"

# Generate swagger docs
swagger:
	@which swag > /dev/null || (echo "Installing swag..." && go install github.com/swaggo/swag/cmd/swag@latest)
	@echo "Generating Swagger documentation..."
	@swag init -g cmd/api/main.go -o docs
	@echo "Swagger docs generated"

# Run database in Docker
db-start:
	@docker run -d \
		--name segundo-cerebro-postgres \
		-e POSTGRES_USER=postgres \
		-e POSTGRES_PASSWORD=postgres \
		-e POSTGRES_DB=segundo_cerebro \
		-p 5432:5432 \
		postgres:15-alpine

# Stop database
db-stop:
	@docker stop segundo-cerebro-postgres
	@docker rm segundo-cerebro-postgres

# Database console
db-console:
	@docker exec -it segundo-cerebro-postgres psql -U postgres -d segundo_cerebro

# Seed database
db-seed:
	@echo "Seeding database..."
	@psql -U postgres -d segundo_cerebro -f ../../seed-data.sql
	@echo "Database seeded"
