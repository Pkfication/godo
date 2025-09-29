# Makefile for Todo API

# Variables
BINARY_NAME=main
DOCKER_COMPOSE=docker-compose
GOOSE=goose -dir internal/db/migrations postgres

# Default target
.PHONY: help
help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# Development commands
.PHONY: run
run: ## Run the application locally
	go run cmd/server/main.go

.PHONY: run-worker
run-worker: ## Run the worker
	go run cmd/worker/main.go

.PHONY: run-migrate
run-migrate: ## Run migrations
	go run cmd/migrate/main.go -command=up

.PHONY: build
build: ## Build the application
	go build -o $(BINARY_NAME) cmd/server/main.go

.PHONY: clean
clean: ## Clean build artifacts
	go clean
	rm -f $(BINARY_NAME)

.PHONY: test
test: ## Run tests
	go test -v ./...

.PHONY: test-coverage
test-coverage: ## Run tests with coverage
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

.PHONY: lint
lint: ## Run linter
	golangci-lint run

.PHONY: fmt
fmt: ## Format code
	go fmt ./...

.PHONY: mod-tidy
mod-tidy: ## Tidy go modules
	go mod tidy

.PHONY: mod-download
mod-download: ## Download go modules
	go mod download

# Database commands
.PHONY: migrate-up
migrate-up: ## Run database migrations up
	go run cmd/migrate/main.go -command=up

.PHONY: migrate-down
migrate-down: ## Run database migrations down
	go run cmd/migrate/main.go -command=down

.PHONY: migrate-status
migrate-status: ## Show migration status
	go run cmd/migrate/main.go -command=status

.PHONY: migrate-create
migrate-create: ## Create a new migration (usage: make migrate-create NAME=create_users_table)
	go run cmd/migrate/main.go -command=create -name=$(NAME)

# Docker commands
.PHONY: docker-build
docker-build: ## Build Docker image
	docker build -t todo-api .

.PHONY: docker-run
docker-run: ## Run Docker container
	docker run -p 8080:8080 --env-file env.example todo-api

.PHONY: docker-compose-up
docker-compose-up: ## Start services with docker-compose
	$(DOCKER_COMPOSE) up -d

.PHONY: docker-compose-down
docker-compose-down: ## Stop services with docker-compose
	$(DOCKER_COMPOSE) down

.PHONY: docker-compose-logs
docker-compose-logs: ## Show docker-compose logs
	$(DOCKER_COMPOSE) logs -f

.PHONY: docker-compose-build
docker-compose-build: ## Build services with docker-compose
	$(DOCKER_COMPOSE) build

.PHONY: docker-compose-restart
docker-compose-restart: ## Restart services with docker-compose
	$(DOCKER_COMPOSE) restart

# Development setup
.PHONY: setup
setup: ## Setup development environment
	@echo "Setting up development environment..."
	@if [ ! -f .env ]; then cp env.example .env; echo "Created .env file from env.example"; fi
	go mod download
	@echo "Setup complete! Run 'make docker-compose-up' to start the database."

.PHONY: reset-db
reset-db: ## Reset database to clean state
	@echo "Resetting database..."
	@./reset_db.sh

.PHONY: dev
dev: ## Start development environment
	$(DOCKER_COMPOSE) up -d postgres
	@echo "Waiting for database to be ready..."
	@sleep 5
	make migrate-up
	@echo "Starting development server..."
	make run

# Production commands
.PHONY: prod-build
prod-build: ## Build for production
	CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o $(BINARY_NAME) cmd/server/main.go

.PHONY: prod-deploy
prod-deploy: ## Deploy to production (customize as needed)
	@echo "Production deployment not configured. Please customize this target."

# Utility commands
.PHONY: check-deps
check-deps: ## Check if all dependencies are installed
	@command -v go >/dev/null 2>&1 || { echo "Go is not installed. Please install Go 1.22+"; exit 1; }
	@command -v docker >/dev/null 2>&1 || { echo "Docker is not installed. Please install Docker"; exit 1; }
	@command -v docker-compose >/dev/null 2>&1 || { echo "Docker Compose is not installed. Please install Docker Compose"; exit 1; }
	@echo "All dependencies are installed."

.PHONY: health
health: ## Check API health
	@curl -f http://localhost:8080/health || echo "API is not running"

# Default target
.DEFAULT_GOAL := help
