# Ethereum Transaction Monitor

A high-performance, production-ready Go service for monitoring Ethereum blockchain transactions in real-time. Built with modern Go best practices, this service provides comprehensive transaction monitoring, filtering, and output capabilities with support for multiple data sources and output formats.

## 🚀 Features

- **Real-time Transaction Monitoring**: Monitor Ethereum transactions as they occur on the blockchain
- **Address-based Filtering**: Track specific Ethereum addresses and their transaction activity
- **Multiple Output Formats**: Support for JSON, console, database, and Kafka output
- **Actor-based Architecture**: Highly concurrent and scalable design using Go's actor model
- **Comprehensive Testing**: Unit, integration, and BDD tests with high coverage
- **Docker Support**: Containerized deployment with Docker and Docker Compose
- **CI/CD Pipeline**: Automated testing and deployment with GitHub Actions
- **Pre-commit Hooks**: Code quality enforcement with automated linting and formatting

## 📋 Prerequisites

### Required Software
- **Go 1.23.4+**: [Download and install Go](https://golang.org/dl/)
- **Docker & Docker Compose**: [Install Docker](https://docs.docker.com/get-docker/)
- **Git**: [Install Git](https://git-scm.com/downloads)

### Optional Dependencies
- **MongoDB**: For persistent data storage (can run via Docker)
- **Kafka**: For event streaming (can run via Docker)
- **Node.js 18+**: For blockchain simulation testing

### Development Tools
- **golangci-lint**: For code linting
- **goimports**: For import management
- **gofumpt**: For enhanced code formatting

## 🏗️ Project Structure

```
deblock-backend-interview/
├── cmd/                           # Application entry points
│   └── ethereum-monitor/          # Main service binary
├── internal/                      # Private application code
│   ├── domain/                    # Domain models and interfaces
│   │   ├── types.go               # Core domain types
│   │   ├── ethereum.go            # Ethereum-specific interfaces
│   │   ├── actor.go               # Actor system interfaces
│   │   ├── events.go              # Event types and interfaces
│   │   └── ...                    # Other domain modules
│   ├── application/               # Application services and use cases
│   │   ├── actor_system.go        # Actor system implementation
│   │   ├── ethereum_service.go    # Main service implementation
│   │   ├── transaction_output.go  # Output handlers
│   │   └── ...                    # Other application modules
│   ├── infrastructure/            # External dependencies and adapters
│   │   ├── ethereum_client.go     # Ethereum client implementation
│   │   ├── kafka_publisher.go     # Kafka integration
│   │   ├── mongodb_persistence.go # MongoDB integration
│   │   └── ...                    # Other infrastructure modules
│   ├── testing/                   # Testing utilities and mocks
│   │   ├── mocks/                 # Mock implementations
│   │   └── ...                    # Other testing modules
│── features/                      # BDD test features
│   └── step_definitions/          # Cucumber step definitions
├── .github/workflows/             # GitHub Actions CI/CD
├── .githooks/                     # Pre-commit hooks
├── docker-compose.yml             # Service orchestration
├── docker-compose.tests.yml       # Test environment
├── Dockerfile                     # Service container
├── Dockerfile.tests               # Test container
├── go.mod                         # Go module dependencies
├── go.sum                         # Go module checksums
├── .golangci.yml                  # Linting configuration
└── README.md                      # This file
```

## 🚀 Quick Start

### 1. Clone the Repository
```bash
git clone <repository-url>
cd deblock-backend-interview
```

### 2. Install Dependencies
```bash
# Install Go dependencies
go mod download

# Install development tools
go install golang.org/x/tools/cmd/goimports@v0.22.0
go install github.com/golangci/golangci-lint/cmd/golangci-lint@v1.61.0
go install mvdan.cc/gofumpt@v0.5.0
```

### 3. Set Up Pre-commit Hooks
```bash
# Run the setup script
./scripts/setup-pre-commit.sh

# Or manually configure
git config core.hooksPath .githooks
chmod +x .githooks/pre-commit
```

### 4. Run Tests
```bash
# Run all tests
make test

# Or run specific test types
go test ./internal/domain/... -v
go test ./internal/application/... -v
go test ./internal/infrastructure/... -v
```

### 5. Start the Service
```bash
# Using Docker Compose (recommended)
docker-compose up -d

# Or run locally
go run cmd/ethereum-monitor/main.go
```

## 🧪 Testing

### Test Types
- **Unit Tests**: Test individual components in isolation
- **Integration Tests**: Test component interactions
- **BDD Tests**: Behavior-driven development tests using Cucumber

### Running Tests

#### All Tests
```bash
make test
```

#### Unit Tests Only
```bash
go test ./internal/domain/... -v
go test ./internal/application/... -v
go test ./internal/infrastructure/... -v
```

#### Integration Tests
```bash
go test ./internal/testing/... -v
```

#### BDD Tests
```bash
# Run BDD tests
go test ./internal/features/... -v

# Or using the test runner
go run ./features/test_runner.go
```

#### Docker-based Tests
```bash
# Run tests in Docker environment
docker-compose -f docker-compose.tests.yml up --build --abort-on-container-exit
```


### Test Coverage
```bash
# Generate coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## ⚙️ Configuration

### Environment Variables
```bash
# Ethereum RPC Configuration
ETH_RPC_URL=https://eth-mainnet.g.alchemy.com/v2/your-api-key
ETH_RPC_KEY=your-api-key

# Service Configuration
START_BLOCK=18000000
BATCH_SIZE=100
CONCURRENCY=10
RETRY_ATTEMPTS=3
RETRY_DELAY_MS=1000
BLOCK_DELAY_MS=2000

# Output Configuration
ENABLE_STDOUT=true
ENABLE_KAFKA=false

# Kafka Configuration (if enabled)
KAFKA_BROKERS=localhost:9092
KAFKA_TOPIC=ethereum-transactions
KAFKA_CLIENT_ID=ethereum-monitor

# MongoDB Configuration (if enabled)
MONGODB_URI=mongodb://localhost:27017
MONGODB_DATABASE=ethereum_monitor
```

### Configuration File
Create a `config.yaml` file:
```yaml
ethereum:
  rpc_url: "https://eth-mainnet.g.alchemy.com/v2/your-api-key"
  start_block: 18000000
  batch_size: 100
  concurrency: 10
  retry_attempts: 3
  retry_delay_ms: 1000
  block_delay_ms: 2000

output:
  enable_stdout: true
  enable_kafka: false
  kafka:
    brokers: ["localhost:9092"]
    topic: "ethereum-transactions"
    client_id: "ethereum-monitor"

mongodb:
  uri: "mongodb://localhost:27017"
  database: "ethereum_monitor"
```

## 🐳 Docker Deployment

### Using Docker Compose
```bash
# Start all services
docker-compose up -d

# View logs
docker-compose logs -f

# Stop services
docker-compose down
```

### Using Docker
```bash
# Build the image
docker build -t ethereum-monitor .

# Run the container
docker run -d \
  --name ethereum-monitor \
  -e ETH_RPC_URL=https://eth-mainnet.g.alchemy.com/v2/your-api-key \
  -e START_BLOCK=18000000 \
  ethereum-monitor
```
