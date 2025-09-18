#!/bin/bash

# Setup script for pre-commit hooks
# This script installs required tools and configures git hooks

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

print_status() {
    local status=$1
    local message=$2
    case $status in
        "SUCCESS")
            echo -e "${GREEN}✅ $message${NC}"
            ;;
        "ERROR")
            echo -e "${RED}❌ $message${NC}"
            ;;
        "WARNING")
            echo -e "${YELLOW}⚠️  $message${NC}"
            ;;
        "INFO")
            echo -e "${BLUE}ℹ️  $message${NC}"
            ;;
    esac
}

print_status "INFO" "Setting up pre-commit hooks for Go project..."

# Check if Go is installed
if ! command -v go >/dev/null 2>&1; then
    print_status "ERROR" "Go is not installed. Please install Go first."
    exit 1
fi

print_status "SUCCESS" "Go is installed: $(go version)"

# Install required tools
print_status "INFO" "Installing required Go tools..."

# Install gofmt (usually comes with Go)
if ! command -v gofmt >/dev/null 2>&1; then
    print_status "INFO" "Installing gofmt..."
    go install golang.org/x/tools/cmd/gofmt@latest
else
    print_status "SUCCESS" "gofmt is already installed"
fi

# Install goimports
if ! command -v goimports >/dev/null 2>&1; then
    print_status "INFO" "Installing goimports..."
    go install golang.org/x/tools/cmd/goimports@latest
else
    print_status "SUCCESS" "goimports is already installed"
fi

# Install golangci-lint
if ! command -v golangci-lint >/dev/null 2>&1; then
    print_status "INFO" "Installing golangci-lint..."
    go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
else
    print_status "SUCCESS" "golangci-lint is already installed"
fi

# Verify tools are in PATH
print_status "INFO" "Verifying tools are available..."

check_tool() {
    local tool=$1
    if command -v "$tool" >/dev/null 2>&1; then
        print_status "SUCCESS" "$tool is available"
        return 0
    else
        print_status "ERROR" "$tool is not in PATH"
        print_status "INFO" "Make sure your GOPATH/bin is in your PATH"
        return 1
    fi
}

check_tool "gofmt"
check_tool "goimports"
check_tool "golangci-lint"

# Configure git hooks
print_status "INFO" "Configuring git hooks..."

if [ ! -d ".git" ]; then
    print_status "INFO" "Initializing git repository..."
    git init
fi

git config core.hooksPath .githooks
print_status "SUCCESS" "Git hooks configured to use .githooks directory"

# Make pre-commit hook executable
chmod +x .githooks/pre-commit
print_status "SUCCESS" "Pre-commit hook is executable"

# Test the setup
print_status "INFO" "Testing pre-commit hook setup..."

# Create a test file to verify the hook works
echo 'package main

import "fmt"

func main() {
    fmt.Println("Hello, World!")
}' > test_precommit.go

# Add the file to git
git add test_precommit.go

print_status "INFO" "Testing pre-commit hook with test file..."

# The hook should run and pass
if .githooks/pre-commit; then
    print_status "SUCCESS" "Pre-commit hook test passed!"
else
    print_status "ERROR" "Pre-commit hook test failed!"
    exit 1
fi

# Clean up test file
git reset HEAD test_precommit.go
rm test_precommit.go

print_status "SUCCESS" "Pre-commit hooks setup completed!"
print_status "INFO" "The following tools are now configured:"
echo "  - gofmt (code formatting)"
echo "  - goimports (import management)"
echo "  - golangci-lint (comprehensive linting)"
echo "  - go vet (static analysis)"
echo "  - go test (unit testing)"
echo ""
print_status "INFO" "These tools will run automatically before each commit."
print_status "INFO" "To run the hooks manually: .githooks/pre-commit"
