.PHONY: help build test test-verbose test-coverage bench clean fmt vet lint run install

# Default target
help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# Build the application
build: ## Build the binary
	go build -v -o rule-110-cellular-automata .

# Run the application with default settings
run: ## Run the application
	go run .

# Run all tests
test: ## Run tests
	go test -v

# Run tests with verbose output
test-verbose: ## Run tests with verbose output
	go test -v -race

# Run tests with coverage
test-coverage: ## Run tests with coverage report
	go test -v -race -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run benchmarks
bench: ## Run benchmarks
	go test -v -bench=. -benchmem

# Format code
fmt: ## Format Go code
	go fmt ./...

# Run vet for static analysis
vet: ## Run go vet
	go vet ./...

# Clean build artifacts and test files
clean: ## Clean build artifacts
	go clean
	rm -f rule-110-cellular-automata
	rm -f coverage.out coverage.html

# Install dependencies
install: ## Install/update dependencies
	go mod tidy
	go mod download

# Check code quality (requires golangci-lint)
lint: ## Run linter (requires golangci-lint)
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "golangci-lint not installed. Install it with: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"; \
	fi

# Run all quality checks
check: fmt vet test ## Run format, vet, and tests

# Development workflow
dev: clean fmt vet test build ## Complete development workflow

# Release build
release: ## Build optimized release binary
	CGO_ENABLED=0 go build -ldflags="-w -s" -a -installsuffix cgo -o rule-110-cellular-automata .

# Show project information
info: ## Show project information
	@echo "Go version: $$(go version)"
	@echo "Module: $$(head -1 go.mod | cut -d' ' -f2)"
	@echo "Dependencies:"
	@go list -m all | grep -v "$$(head -1 go.mod | cut -d' ' -f2)"
