.PHONY: build run clean install test setup help

# Variables
BINARY_NAME=linkedin-bot
BUILD_DIR=bin
CMD_DIR=cmd/bot
DATA_DIR=data

# Default target
help:
	@echo "LinkedIn Automation Tool - Available commands:"
	@echo "  make setup      - Initial project setup (creates dirs, .env)"
	@echo "  make install    - Install Go dependencies"
	@echo "  make build      - Build the application"
	@echo "  make run        - Run the application"
	@echo "  make clean      - Clean build artifacts and data"
	@echo "  make test       - Run tests"
	@echo "  make deps       - Update dependencies"

# Initial setup
setup:
	@echo "🚀 Setting up LinkedIn Automation Tool..."
	@mkdir -p $(DATA_DIR)
	@mkdir -p $(BUILD_DIR)
	@mkdir -p user-data
	@if [ ! -f .env ]; then \
		echo "📝 Creating .env file from template..."; \
		cp .env.example .env 2>/dev/null || echo "⚠️  .env.example not found, create .env manually"; \
	else \
		echo "✅ .env already exists"; \
	fi
	@echo "✅ Setup complete! Edit .env with your credentials."

# Install dependencies
install:
	@echo "📦 Installing Go dependencies..."
	@go mod download
	@go mod tidy
	@echo "✅ Dependencies installed"

# Build the application
build:
	@echo "🔨 Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(BINARY_NAME) $(CMD_DIR)/main.go
	@echo "✅ Build complete: $(BUILD_DIR)/$(BINARY_NAME)"

# Run the application
run:
	@echo "▶️  Running LinkedIn Automation Bot..."
	@go run $(CMD_DIR)/main.go

# Run with race detector
run-race:
	@echo "▶️  Running with race detector..."
	@go run -race $(CMD_DIR)/main.go

# Clean build artifacts
clean:
	@echo "🧹 Cleaning build artifacts..."
	@rm -rf $(BUILD_DIR)
	@echo "✅ Clean complete"

# Clean all data (including profiles and sessions)
clean-all: clean
	@echo "🧹 Cleaning all data..."
	@rm -rf $(DATA_DIR)
	@rm -rf user-data
	@echo "⚠️  All data removed!"

# Run tests
test:
	@echo "🧪 Running tests..."
	@go test -v ./...

# Run tests with coverage
test-coverage:
	@echo "🧪 Running tests with coverage..."
	@go test -v -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "✅ Coverage report: coverage.html"

# Update dependencies
deps:
	@echo "⬆️  Updating dependencies..."
	@go get -u ./...
	@go mod tidy
	@echo "✅ Dependencies updated"

# Format code
fmt:
	@echo "💅 Formatting code..."
	@go fmt ./...
	@echo "✅ Code formatted"

# Lint code (requires golangci-lint)
lint:
	@echo "🔍 Linting code..."
	@golangci-lint run ./... 2>/dev/null || echo "⚠️  golangci-lint not installed"

# Run the bot in the background
run-background:
	@echo "▶️  Running bot in background..."
	@nohup go run $(CMD_DIR)/main.go > bot.log 2>&1 &
	@echo "✅ Bot started in background. Check bot.log for output"

# Stop background bot
stop:
	@echo "🛑 Stopping bot..."
	@pkill -f "linkedin-bot" || echo "No bot process found"

# View logs
logs:
	@tail -f bot.log

# Check environment
check-env:
	@echo "🔍 Checking environment..."
	@if [ -f .env ]; then \
		echo "✅ .env file exists"; \
		grep -q "LINKEDIN_EMAIL" .env && echo "✅ LINKEDIN_EMAIL set" || echo "❌ LINKEDIN_EMAIL missing"; \
		grep -q "LINKEDIN_PASSWORD" .env && echo "✅ LINKEDIN_PASSWORD set" || echo "❌ LINKEDIN_PASSWORD missing"; \
	else \
		echo "❌ .env file not found. Run 'make setup' first"; \
	fi

# Development mode (with auto-reload - requires air)
dev:
	@echo "🔄 Starting development mode..."
	@air || echo "⚠️  'air' not installed. Install: go install github.com/cosmtrek/air@latest"

# Show project statistics
stats:
	@echo "📊 Project Statistics:"
	@echo "Total Go files: $$(find . -name '*.go' | wc -l)"
	@echo "Lines of code: $$(find . -name '*.go' -exec wc -l {} + | tail -1 | awk '{print $$1}')"
	@echo "Data directory size: $$(du -sh $(DATA_DIR) 2>/dev/null || echo '0B')"