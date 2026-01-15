.PHONY: help build test lint clean coverage install

# Variables
BINARY_NAME=http2-analyzer
BUILD_DIR=bin
CMD_DIR=cmd/http2-analyzer
COVERAGE_FILE=coverage.out

# Default target
help:
	@echo "HTTP/2 Analyzer - Makefile commands:"
	@echo "  make build      - Build the binary"
	@echo "  make test       - Run tests"
	@echo "  make lint       - Run linters"
	@echo "  make coverage   - Generate coverage report"
	@echo "  make clean      - Remove build artifacts"
	@echo "  make install    - Install binary to GOPATH/bin"
	@echo "  make all        - Build, test, and lint"

# Build the binary
build:
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY_NAME) ./$(CMD_DIR)
	@echo "✓ Binary built: $(BUILD_DIR)/$(BINARY_NAME)"

# Run tests
test:
	@echo "Running tests..."
	go test -v -race ./...
	@echo "✓ Tests passed"

# Run tests with coverage
coverage:
	@echo "Generating coverage report..."
	go test -coverprofile=$(COVERAGE_FILE) ./...
	go tool cover -html=$(COVERAGE_FILE)
	@echo "✓ Coverage report: $(COVERAGE_FILE)"

# Run linters
lint:
	@echo "Running linters..."
	@if command -v golangci-lint > /dev/null; then \
		golangci-lint run ./...; \
		echo "✓ Linting passed"; \
	else \
		echo "⚠ golangci-lint not installed. Run: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"; \
	fi

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...
	@if command -v goimports > /dev/null; then \
		goimports -w .; \
	fi
	@echo "✓ Code formatted"

# Clean build artifacts
clean:
	@echo "Cleaning..."
	rm -rf $(BUILD_DIR)
	rm -f $(COVERAGE_FILE)
	go clean
	@echo "✓ Cleaned"

# Install binary
install: build
	@echo "Installing $(BINARY_NAME)..."
	go install ./$(CMD_DIR)
	@echo "✓ Installed to $(GOPATH)/bin/$(BINARY_NAME)"

# Run all checks
all: fmt lint test build
	@echo "✓ All checks passed"

# Development: auto-rebuild on changes (requires entr)
dev:
	@echo "Watching for changes... (requires 'entr')"
	find . -name '*.go' | entr -r make build
