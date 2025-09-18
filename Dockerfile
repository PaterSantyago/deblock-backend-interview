FROM golang:1.23-alpine

# Install system dependencies
RUN apk add --no-cache git curl

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN go build -o build/ethereum-monitor ./cmd/ethereum-monitor

# Create logs directory
RUN mkdir -p /app/logs

# Expose port
EXPOSE 8080

# Set working directory for running
WORKDIR /app

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=60s --retries=3 \
  CMD curl -f http://localhost:8080/health || exit 1

# Default command
CMD ["./build/ethereum-monitor"]