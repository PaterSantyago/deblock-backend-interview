# Ethereum Transaction Monitor - Makefile

.PHONY: help build test test-unit test-integration test-bdd test-docker lint format clean install-tools setup-hooks run docker-build docker-run docker-test

# Default target
help: ## Show this help message
	@echo "Ethereum Transaction Monitor - Available Commands:"
	@echo ""
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

# Build targets
build: ## Build the application
	@echo "Building ethereum-monitor..."
	go build -o bin/ethereum-monitor cmd/ethereum-monitor/main.go

build-linux: ## Build for Linux
	@echo "Building for Linux..."
	GOOS=linux GOARCH=amd64 go build -o bin/ethereum-monitor-linux cmd/ethereum-monitor/main.go

build-windows: ## Build for Windows
	@echo "Building for Windows..."
	GOOS=windows GOARCH=amd64 go build -o bin/ethereum-monitor-windows.exe cmd/ethereum-monitor/main.go

build-darwin: ## Build for macOS
	@echo "Building for macOS..."
	GOOS=darwin GOARCH=amd64 go build -o bin/ethereum-monitor-darwin cmd/ethereum-monitor/main.go

# Test targets
test: ## Run all tests
	@echo "Running all tests..."
	go test -v ./...

test-unit: ## Run unit tests only
	@echo "Running unit tests..."
	go test -v ./internal/domain/... ./internal/application/... ./internal/infrastructure/...

test-integration: ## Run integration tests
	@echo "Running integration tests..."
	go test -v ./internal/testing/...

test-bdd: ## Run BDD tests
	@echo "Running BDD tests..."
	go test -v ./internal/features/...


test-docker: ## Run tests in Docker environment
	@echo "Running tests in Docker..."
	docker-compose -f docker-compose.test.yml up --build --abort-on-container-exit

test-coverage: ## Run tests with coverage
	@echo "Running tests with coverage..."
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Code quality targets
lint: ## Run linters
	@echo "Running linters..."
	export PATH=$$PATH:$$(go env GOPATH)/bin && golangci-lint run --timeout=5m

format: ## Format code
	@echo "Formatting code..."
	gofmt -s -w .
	goimports -w .
	export PATH=$$PATH:$$(go env GOPATH)/bin && gofumpt -w .

format-check: ## Check code formatting
	@echo "Checking code formatting..."
	@if [ "$$(gofmt -s -l . | wc -l)" -gt 0 ]; then \
		echo "Code is not formatted. Run 'make format' to fix."; \
		exit 1; \
	fi
	@if [ "$$(goimports -l . | wc -l)" -gt 0 ]; then \
		echo "Imports are not formatted. Run 'make format' to fix."; \
		exit 1; \
	fi

# Installation targets
install-tools: ## Install development tools
	@echo "Installing development tools..."
	go install golang.org/x/tools/cmd/goimports@v0.22.0
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@v1.61.0
	go install mvdan.cc/gofumpt@v0.5.0

setup-hooks: ## Set up pre-commit hooks
	@echo "Setting up pre-commit hooks..."
	./scripts/setup-pre-commit.sh

# Run targets
run: ## Run the application
	@echo "Running ethereum-monitor..."
	go run cmd/ethereum-monitor/main.go

run-docker: ## Run with Docker Compose
	@echo "Running with Docker Compose..."
	docker-compose up -d

# Docker targets
docker-build: ## Build Docker image
	@echo "Building Docker image..."
	docker build -t ethereum-monitor .

docker-run: ## Run Docker container
	@echo "Running Docker container..."
	docker run -d --name ethereum-monitor ethereum-monitor

docker-stop: ## Stop Docker container
	@echo "Stopping Docker container..."
	docker stop ethereum-monitor || true
	docker rm ethereum-monitor || true

# Clean targets
clean: ## Clean build artifacts
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	rm -f coverage.out coverage.html
	go clean

clean-docker: ## Clean Docker artifacts
	@echo "Cleaning Docker artifacts..."
	docker-compose down -v
	docker system prune -f

# Development targets
dev-setup: install-tools setup-hooks ## Set up development environment
	@echo "Development environment setup complete!"

dev-test: format-check lint test ## Run full development test suite
	@echo "All development checks passed!"

# CI targets
ci-test: ## Run CI test suite
	@echo "Running CI test suite..."
	make format-check
	make lint
	make test
	make test-docker

# Release targets
release: build-linux build-windows build-darwin ## Build release binaries
	@echo "Release binaries built in bin/ directory"

# Database targets
mongo-start: ## Start MongoDB
	@echo "Starting MongoDB..."
	docker run -d --name mongodb -p 27017:27017 mongo:latest

mongo-stop: ## Stop MongoDB
	@echo "Stopping MongoDB..."
	docker stop mongodb || true
	docker rm mongodb || true

kafka-start: ## Start Kafka
	@echo "Starting Kafka..."
	docker-compose up -d zookeeper kafka

kafka-stop: ## Stop Kafka
	@echo "Stopping Kafka..."
	docker-compose down

# Monitoring targets
logs: ## Show application logs
	@echo "Showing application logs..."
	docker-compose logs -f

status: ## Show service status
	@echo "Showing service status..."
	docker-compose ps

# Help target
.DEFAULT_GOAL := help