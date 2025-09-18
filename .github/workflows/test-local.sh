#!/bin/bash

# Test script for GitHub Actions workflows
# This script simulates the CI/CD pipeline locally

set -e

echo "🚀 Testing GitHub Actions Workflows Locally"
echo "============================================="

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Function to print colored output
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
            echo -e "ℹ️  $message"
            ;;
    esac
}

# Check if required tools are installed
check_dependencies() {
    print_status "INFO" "Checking dependencies..."
    
    local missing_deps=()
    
    if ! command -v go &> /dev/null; then
        missing_deps+=("go")
    fi
    
    if ! command -v node &> /dev/null; then
        missing_deps+=("node")
    fi
    
    if ! command -v npm &> /dev/null; then
        missing_deps+=("npm")
    fi
    
    if ! command -v docker &> /dev/null; then
        missing_deps+=("docker")
    fi
    
    if ! command -v docker-compose &> /dev/null; then
        missing_deps+=("docker-compose")
    fi
    
    if [ ${#missing_deps[@]} -ne 0 ]; then
        print_status "ERROR" "Missing dependencies: ${missing_deps[*]}"
        print_status "INFO" "Please install the missing dependencies and try again."
        exit 1
    fi
    
    print_status "SUCCESS" "All dependencies are installed"
}

# Test 1: Code Quality Checks
test_code_quality() {
    print_status "INFO" "Running code quality checks..."
    
    # Go vet
    if go vet ./...; then
        print_status "SUCCESS" "Go vet passed"
    else
        print_status "ERROR" "Go vet failed"
        return 1
    fi
    
    # Go fmt check
    if [ "$(gofmt -s -l . | wc -l)" -gt 0 ]; then
        print_status "ERROR" "Code is not formatted. Run 'gofmt -s -w .' to fix."
        gofmt -s -l .
        return 1
    else
        print_status "SUCCESS" "Go fmt check passed"
    fi
    
    # Go mod tidy check
    go mod tidy
    if [ -n "$(git diff --exit-code go.mod go.sum)" ]; then
        print_status "ERROR" "go.mod or go.sum needs to be updated"
        git diff go.mod go.sum
        return 1
    else
        print_status "SUCCESS" "Go mod tidy check passed"
    fi
}

# Test 2: Unit Tests
test_unit_tests() {
    print_status "INFO" "Running unit tests..."
    
    if go test -v ./internal/...; then
        print_status "SUCCESS" "Unit tests passed"
    else
        print_status "ERROR" "Unit tests failed"
        return 1
    fi
}

# Test 3: Integration Tests
test_integration_tests() {
    print_status "INFO" "Running integration tests..."
    
    if go test -v ./internal/testing/...; then
        print_status "SUCCESS" "Integration tests passed"
    else
        print_status "ERROR" "Integration tests failed"
        return 1
    fi
}

# Test 4: BDD Tests
test_bdd_tests() {
    print_status "INFO" "Running BDD tests..."
    
    cd features
    if go mod tidy && go run test_runner.go --format=pretty; then
        print_status "SUCCESS" "BDD tests passed"
        cd ..
    else
        print_status "ERROR" "BDD tests failed"
        cd ..
        return 1
    fi
}


# Test 6: Build Test
test_build() {
    print_status "INFO" "Testing build..."
    
    if go build -o build/ethereum-monitor ./cmd/ethereum-monitor; then
        print_status "SUCCESS" "Build successful"
    else
        print_status "ERROR" "Build failed"
        return 1
    fi
}

# Test 7: Docker Tests
test_docker() {
    print_status "INFO" "Testing Docker setup..."
    
    # Test Docker Compose configuration
    if docker-compose -f docker-compose.test.yml config > /dev/null; then
        print_status "SUCCESS" "Docker Compose configuration is valid"
    else
        print_status "ERROR" "Docker Compose configuration is invalid"
        return 1
    fi
    
    # Test Docker build
    if docker build -f Dockerfile.test -t ethereum-monitor-test . > /dev/null; then
        print_status "SUCCESS" "Docker build successful"
    else
        print_status "ERROR" "Docker build failed"
        return 1
    fi
}

# Main test function
run_tests() {
    local failed_tests=()
    
    print_status "INFO" "Starting local CI/CD pipeline test..."
    echo
    
    # Check dependencies
    check_dependencies
    echo
    
    # Run tests
    test_code_quality || failed_tests+=("Code Quality")
    echo
    
    test_unit_tests || failed_tests+=("Unit Tests")
    echo
    
    test_integration_tests || failed_tests+=("Integration Tests")
    echo
    
    test_bdd_tests || failed_tests+=("BDD Tests")
    echo
    
    echo
    
    test_build || failed_tests+=("Build")
    echo
    
    test_docker || failed_tests+=("Docker")
    echo
    
    # Summary
    echo "============================================="
    if [ ${#failed_tests[@]} -eq 0 ]; then
        print_status "SUCCESS" "All tests passed! 🎉"
        print_status "INFO" "Your code is ready for push/PR!"
    else
        print_status "ERROR" "The following tests failed:"
        for test in "${failed_tests[@]}"; do
            echo "  - $test"
        done
        print_status "INFO" "Please fix the failing tests before pushing."
        exit 1
    fi
}

# Run the tests
run_tests
