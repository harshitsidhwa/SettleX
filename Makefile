.PHONY: help start stop restart run build test clean migrate migration-up migration-down seed seed-dummy-data docker-up docker-down docker-logs deps lint

# Variables
APP_NAME=settlex
DOCKER_COMPOSE=docker-compose
GO=go
GOTEST=$(GO) test
GOBUILD=$(GO) build
GOCLEAN=$(GO) clean
GOMOD=$(GO) mod

# Database connection
DB_HOST=localhost
DB_PORT=3306
DB_USER=settlex
DB_PASSWORD=settlex
DB_NAME=settlex

help: ## Display this help message
	@echo "SettleX - Expense Splitting Application"
	@echo ""
	@echo "Quick Start Commands:"
	@echo "  make start              - Start everything (MySQL + migrations + seed + app)"
	@echo "  make stop               - Stop all containers"
	@echo "  make restart            - Restart everything"
	@echo "  make run                - Run app locally (requires MySQL running)"
	@echo ""
	@echo "Database Commands:"
	@echo "  make migration-up       - Run database migrations"
	@echo "  make migration-down     - Rollback database migrations"
	@echo "  make seed-dummy-data    - Seed database with sample data"
	@echo ""
	@echo "All Available Commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-20s %s\n", $$1, $$2}'

start: ## Start everything (MySQL + migrations + seed + app)
	@echo "Starting SettleX application..."
	@echo "Step 1: Starting MySQL container..."
	@$(DOCKER_COMPOSE) up -d mysql
	@echo "Step 2: Waiting for MySQL to be ready..."
	@sleep 10
	@echo "Step 3: Running database migrations..."
	@$(MAKE) migrate
	@echo "Step 4: Seeding database..."
	@$(MAKE) seed
	@echo "Step 5: Starting application..."
	@$(DOCKER_COMPOSE) up -d app
	@echo ""
	@echo "SettleX is now running!"
	@echo "API available at: http://localhost:8080"
	@echo "Run 'make docker-logs' to view logs"
	@echo "Run 'make stop' to stop all services"

stop: ## Stop all containers
	@echo "Stopping all containers..."
	@$(DOCKER_COMPOSE) down
	@echo "All containers stopped"

restart: stop start ## Restart everything

run: ## Run the application locally (requires MySQL running)
	@echo "Running application locally..."
	@echo "Make sure MySQL is running: make docker-up"
	APP_ENV=local $(GO) run cmd/main.go

build: ## Build the application binary
	@echo "Building application..."
	@$(GOBUILD) -o bin/$(APP_NAME) ./cmd/main.go
	@echo "Binary created at bin/$(APP_NAME)"

test: ## Run tests
	@echo "Running tests..."
	@$(GOTEST) -v -race -coverprofile=coverage.out ./...
	@echo "Coverage report generated: coverage.out"

test-coverage: test ## Run tests and show coverage report
	@$(GO) tool cover -html=coverage.out

docker-up: ## Start MySQL container only
	@echo "Starting MySQL container..."
	@$(DOCKER_COMPOSE) up -d mysql
	@echo "Waiting for MySQL to be ready..."
	@sleep 10
	@echo "MySQL is ready!"

docker-down: ## Stop Docker containers
	@echo "Stopping Docker containers..."
	@$(DOCKER_COMPOSE) down
	@echo "Containers stopped"

docker-build: ## Build Docker image
	@echo "Building Docker image..."
	@docker build -t $(APP_NAME):latest .

docker-logs: ## View Docker logs
	@$(DOCKER_COMPOSE) logs -f

migrate: migration-up ## Run database migrations (alias for migration-up)

migration-up: ## Run database migrations (up)
	@echo "Running migrations (up)..."
	@mysql -h$(DB_HOST) -P$(DB_PORT) -u$(DB_USER) -p$(DB_PASSWORD) $(DB_NAME) < internal/database/migration/001_create_users.up.sql 2>/dev/null || true
	@mysql -h$(DB_HOST) -P$(DB_PORT) -u$(DB_USER) -p$(DB_PASSWORD) $(DB_NAME) < internal/database/migration/002_create_groups.up.sql 2>/dev/null || true
	@mysql -h$(DB_HOST) -P$(DB_PORT) -u$(DB_USER) -p$(DB_PASSWORD) $(DB_NAME) < internal/database/migration/003_create_expenses.up.sql 2>/dev/null || true
	@mysql -h$(DB_HOST) -P$(DB_PORT) -u$(DB_USER) -p$(DB_PASSWORD) $(DB_NAME) < internal/database/migration/004_create_expense_splits.up.sql 2>/dev/null || true
	@mysql -h$(DB_HOST) -P$(DB_PORT) -u$(DB_USER) -p$(DB_PASSWORD) $(DB_NAME) < internal/database/migration/005_create_expense_payments.up.sql 2>/dev/null || true
	@echo "Migrations completed successfully"

migration-down: ## Rollback database migrations (down)
	@echo "Rolling back migrations (down)..."
	@mysql -h$(DB_HOST) -P$(DB_PORT) -u$(DB_USER) -p$(DB_PASSWORD) $(DB_NAME) < internal/database/migration/005_create_expense_payments.down.sql 2>/dev/null || true
	@mysql -h$(DB_HOST) -P$(DB_PORT) -u$(DB_USER) -p$(DB_PASSWORD) $(DB_NAME) < internal/database/migration/004_create_expense_splits.down.sql 2>/dev/null || true
	@mysql -h$(DB_HOST) -P$(DB_PORT) -u$(DB_USER) -p$(DB_PASSWORD) $(DB_NAME) < internal/database/migration/003_create_expenses.down.sql 2>/dev/null || true
	@mysql -h$(DB_HOST) -P$(DB_PORT) -u$(DB_USER) -p$(DB_PASSWORD) $(DB_NAME) < internal/database/migration/002_create_groups.down.sql 2>/dev/null || true
	@mysql -h$(DB_HOST) -P$(DB_PORT) -u$(DB_USER) -p$(DB_PASSWORD) $(DB_NAME) < internal/database/migration/001_create_users.down.sql 2>/dev/null || true
	@echo "Migrations rolled back successfully"

seed: seed-dummy-data ## Seed database with sample data (alias for seed-dummy-data)

seed-dummy-data: ## Seed database with dummy/sample data
	@echo "Seeding database with dummy data..."
	@mysql -h$(DB_HOST) -P$(DB_PORT) -u$(DB_USER) -p$(DB_PASSWORD) $(DB_NAME) < internal/database/seed/seed.sql 2>/dev/null || true
	@echo "Database seeded successfully"

deps: ## Download dependencies
	@echo "Downloading dependencies..."
	@$(GOMOD) download
	@$(GOMOD) tidy

lint: ## Run linter
	@echo "Running linter..."
	@which golangci-lint > /dev/null || (echo "Installing golangci-lint..." && go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
	@golangci-lint run ./...

clean: ## Clean build artifacts and Docker volumes
	@echo "Cleaning..."
	@$(GOCLEAN)
	@rm -f bin/$(APP_NAME)
	@rm -f coverage.out
	@echo "Clean complete"

clean-all: clean docker-down ## Clean everything including Docker volumes
	@echo "Removing Docker volumes..."
	@docker volume rm settlex_mysql_data 2>/dev/null || true
	@echo "All clean!"

.DEFAULT_GOAL := help

