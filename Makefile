# Makefile for PubSub server

.PHONY: build run test clean docker-build docker-run help

# Variables
BINARY_NAME=pubsub-server
BUILD_DIR=build
DOCKER_IMAGE=plivo-pubsub
DEFAULT_API_KEY=development-secret-key
DEFAULT_PORT=8080

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the server binary
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY_NAME) cmd/server/main.go
	@echo "Build complete: $(BUILD_DIR)/$(BINARY_NAME)"

run: build ## Build and run the server (default: with authentication)
	@echo "Starting server with authentication (API key: $(DEFAULT_API_KEY))..."
	./$(BUILD_DIR)/$(BINARY_NAME) -api-key "$(DEFAULT_API_KEY)"

run-no-auth: build ## Build and run the server without authentication
	@echo "Starting server without authentication..."
	./$(BUILD_DIR)/$(BINARY_NAME)

run-custom: build ## Build and run server with custom API key (usage: make run-custom API_KEY=your-key)
	@echo "Starting server with custom API key..."
	./$(BUILD_DIR)/$(BINARY_NAME) -api-key "$(API_KEY)"

run-dev: build ## Build and run server for development (custom port and auth)
	@echo "Starting development server on port 9000 with auth..."
	./$(BUILD_DIR)/$(BINARY_NAME) -addr :9000 -api-key "$(DEFAULT_API_KEY)"

run-background: build ## Build and run server in background
	@echo "Starting server in background..."
	./$(BUILD_DIR)/$(BINARY_NAME) &
	@echo "Server started in background. Use 'make stop' to stop it."

run-background-auth: build ## Build and run server in background with authentication
	@echo "Starting server in background with authentication..."
	./$(BUILD_DIR)/$(BINARY_NAME) -api-key "$(DEFAULT_API_KEY)" &
	@echo "Server started in background with API key: $(DEFAULT_API_KEY)"
	@echo "Use 'make stop' to stop it."

stop: ## Stop background server
	@echo "Stopping server..."
	pkill -f $(BINARY_NAME) || echo "No server running"

test: ## Run tests
	go test ./...

clean: ## Clean build artifacts
	@echo "Cleaning..."
	rm -rf $(BUILD_DIR)
	docker rmi $(DOCKER_IMAGE) 2>/dev/null || true

docker-build: ## Build Docker image
	@echo "Building Docker image..."
	docker build -t $(DOCKER_IMAGE) .

docker-run: docker-build ## Build and run Docker container
	@echo "Running Docker container..."
	docker run -p 8080:8080 $(DOCKER_IMAGE)

docker-compose-up: ## Start with docker-compose
	docker-compose up --build

docker-compose-down: ## Stop docker-compose
	docker-compose down

tidy: ## Tidy Go modules
	go mod tidy

fmt: ## Format Go code
	go fmt ./...

vet: ## Vet Go code
	go vet ./...

lint: ## Run golangci-lint (requires golangci-lint to be installed)
	golangci-lint run

deps: ## Download Go dependencies
	go mod download

test-api: ## Test HTTP API (requires server to be running)
	@echo "Testing HTTP API..."
	./examples/test-api.sh

test-api-auth: ## Test HTTP API with authentication (requires server with auth)
	@echo "Testing HTTP API with authentication..."
	./examples/test-api-auth.sh

test-quick: build run-background-auth ## Quick test - start server and run API tests
	@echo "Running quick test with authentication..."
	@sleep 3
	@$(MAKE) test-api-auth || true
	@$(MAKE) stop

demo: build ## Run a complete demo (start server, test, stop)
	@echo "🚀 Starting PubSub Demo..."
	@$(MAKE) run-background-auth
	@sleep 3
	@echo "📊 Testing API endpoints..."
	@$(MAKE) test-api-auth || echo "Some tests may have failed"
	@echo "🛑 Stopping server..."
	@$(MAKE) stop
	@echo "✅ Demo complete!"

dev: ## Start development server with auto-reload (requires air)
	air

install-tools: ## Install development tools
	go install github.com/cosmtrek/air@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

status: ## Show server status
	@echo "Checking server status..."
	@if pgrep -f $(BINARY_NAME) > /dev/null; then \
		echo "✅ Server is running (PID: $$(pgrep -f $(BINARY_NAME)))"; \
		echo "🌐 Health check:"; \
		curl -s http://localhost:$(DEFAULT_PORT)/health 2>/dev/null | jq '.' || curl -s -H "X-API-Key: $(DEFAULT_API_KEY)" http://localhost:$(DEFAULT_PORT)/health 2>/dev/null | jq '.' || echo "❌ Server not responding"; \
	else \
		echo "❌ Server is not running"; \
	fi

logs: ## Show server logs (if running in background)
	@echo "Server logs:"
	@tail -f /tmp/pubsub-server.log 2>/dev/null || echo "No log file found. Server may not be running or not logging to file."

.PHONY: run run-no-auth run-custom run-dev run-background run-background-auth stop test-api-auth test-quick demo status logs
