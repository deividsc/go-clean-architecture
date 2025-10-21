# Makefile for golang-clean project

.PHONY: help run docker-up docker-down docker-logs clean build test

# Default target
help: ## Show this help message
	@echo "Available targets:"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# Application targets
run: ## Run the Go application
	@echo "Starting the application..."
	go run cmd/api/main.go

build: ## Build the Go application
	@echo "Building the application..."
	go build -o bin/api cmd/api/main.go

test: ## Run tests
	@echo "Running tests..."
	go test ./...

# Docker targets
docker-up: ## Start MySQL database using docker-compose
	@echo "Starting MySQL database..."
	docker-compose -f docker/docker-compose.yml up -d

docker-down: ## Stop MySQL database
	@echo "Stopping MySQL database..."
	docker-compose -f docker/docker-compose.yml down

docker-logs: ## Show MySQL container logs
	@echo "Showing MySQL logs..."
	docker-compose -f docker/docker-compose.yml logs -f mysql

docker-restart: ## Restart MySQL database
	@echo "Restarting MySQL database..."
	docker-compose -f docker/docker-compose.yml restart

# Development workflow
dev-setup: docker-up ## Setup development environment (start database)
	@echo "Development environment ready!"
	@echo "Database is starting up... wait a few seconds before running the app"
	@echo "Run 'make run' to start the application"

dev-run: docker-up ## Start database and run application
	@echo "Starting database and application..."
	@sleep 5  # Wait for database to be ready
	make run

# Cleanup targets
clean: ## Clean up build artifacts and stop containers
	@echo "Cleaning up..."
	docker-compose -f docker/docker-compose.yml down -v
	rm -rf bin/
	go clean

# Database management
db-reset: ## Reset database (recreate containers and volumes)
	@echo "Resetting database..."
	docker-compose -f docker/docker-compose.yml down -v
	docker-compose -f docker/docker-compose.yml up -d
