.PHONY: build run worker seed test test-int newman run-test clean migrate-up migrate-down migrate-create deps fmt docker-up docker-down kafka-init swagger reset

# Build variables
BINARY_API=bin/api
BINARY_WORKER=bin/worker
GO=go
BUILD_FLAGS=-ldflags="-s -w"

# Database migration variables
MIGRATE_CMD=migrate
DB_URL?=postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSL_MODE)

# Load env vars if .env exists
ifneq (,$(wildcard ./.env))
	include .env
	export
endif

# Default values for DB connection
DB_HOST?=localhost
DB_PORT?=5432
DB_USER?=postgres
DB_PASSWORD?=postgres
DB_NAME?=promeys
DB_SSL_MODE?=disable

## Build

build: build-api build-worker

build-api:
	@echo "Building API..."
	@$(GO) build $(BUILD_FLAGS) -o $(BINARY_API) ./cmd/api

build-worker:
	@echo "Building Worker..."
	@$(GO) build $(BUILD_FLAGS) -o $(BINARY_WORKER) ./cmd/worker

## Swagger

swagger:
	@echo "Generating Swagger docs..."
	@which swag >/dev/null || $(GO) install github.com/swaggo/swag/cmd/swag@latest
	@swag init -g cmd/api/main.go --parseDependency

## Run

run:
	@echo "Running API..."
	@$(GO) run ./cmd/api

worker:
	@echo "Running Worker..."
	@$(GO) run ./cmd/worker

seed:
	@echo "Running database seeder..."
	@$(GO) run ./cmd/seeder

## Dependencies

deps:
	@echo "Downloading dependencies..."
	@$(GO) mod download
	@$(GO) mod tidy

## Testing

test:
	@echo "Running unit tests..."
	@$(GO) test -v -race -short ./...

test-int:
	@echo "Running integration tests..."
	@$(GO) test -v -race ./... -tags=integration

test-cover:
	@echo "Running tests with coverage..."
	@$(GO) test -v -race -coverprofile=coverage.out ./...
	@$(GO) tool cover -html=coverage.out -o coverage.html

newman:
	@echo "Running Newman API tests..."
	@which newman >/dev/null || (echo "Install Newman: npm install -g newman" && exit 1)
	@curl -sf http://localhost:3000/health >/dev/null || (echo "API not running. Start with: make run (or make run-test for no rate limit)" && exit 1)
	@newman run newman/api.postman_collection.json -e newman/local.postman_environment.json --delay-request 500 -r html --reporter-html-export newman/newman-run-report.html

run-test:
	@echo "Running API with rate limit disabled (for Newman/testing)..."
	@RATE_LIMIT_ENABLED=false $(GO) run ./cmd/api

## Database Migrations

migrate-up:
	@echo "Running migrations up..."
	@$(MIGRATE_CMD) -path migrations -database "$(DB_URL)" up

migrate-down:
	@echo "Running migrations down..."
	@$(MIGRATE_CMD) -path migrations -database "$(DB_URL)" down 1

migrate-down-all:
	@echo "Running all migrations down..."
	@$(MIGRATE_CMD) -path migrations -database "$(DB_URL)" down -all

migrate-create:
	@echo "Creating new migration..."
	@read -p "Enter migration name: " name; \
	$(MIGRATE_CMD) create -ext sql -dir migrations -seq $$name

migrate-force:
	@echo "Force migration version..."
	@read -p "Enter version: " version; \
	$(MIGRATE_CMD) -path migrations -database "$(DB_URL)" force $$version

migrate-version:
	@echo "Current migration version..."
	@$(MIGRATE_CMD) -path migrations -database "$(DB_URL)" version

## Utilities

clean:
	@echo "Cleaning..."
	@rm -rf bin/
	@rm -f coverage.out coverage.html

lint:
	@echo "Running linter..."
	@golangci-lint run ./...

# Formatter (install with: go install mvdan.cc/gofumpt@latest)
GOFUMPT ?= gofumpt

fmt:
	@echo "Formatting code with gofumpt..."
	@$(GOFUMPT) -w .

vet:
	@echo "Running go vet..."
	@$(GO) vet ./...

## Docker (for local development)

# Topic names live in internal/platform/kafka/topics.go (TopicsForBootstrap). Bootstrap runs only via the
# kafka-init Docker image (see Dockerfile.kafka-init + docker-compose kafka-init service)—same binary as compose up.
kafka-init:
	@echo "Creating Kafka topics (docker compose run kafka-init)..."
	@docker-compose run --rm kafka-init

docker-up:
	@echo "Starting Docker services..."
	@docker-compose up

# -v removes volumes (e.g. Kafka broker data) so the next up starts clean. If you add named DB volumes to this compose file later, down -v will wipe those too.
docker-down:
	@echo "Stopping Docker services (removing volumes)..."
	@docker-compose down -v

## Help

help:
	@echo "Available targets:"
	@echo "  build          - Build API and Worker binaries"
	@echo "  run            - Run API server"
	@echo "  worker         - Run background worker"
	@echo "  seed           - Seed database with root user, role, and permissions"
	@echo "  deps           - Download and tidy dependencies"
	@echo "  test           - Run unit tests"
	@echo "  test-int       - Run integration tests"
	@echo "  test-cover     - Run tests with coverage report"
	@echo "  newman         - Run Newman API collection (requires: make run, npm install -g newman)"
	@echo "  run-test       - Run API with rate limit disabled (for Newman tests)"
	@echo "  migrate-up     - Run all pending migrations"
	@echo "  migrate-down   - Rollback last migration"
	@echo "  migrate-create - Create a new migration file"
	@echo "  clean          - Remove build artifacts"
	@echo "  lint           - Run golangci-lint"
	@echo "  fmt            - Format Go code (gofumpt; install: go install mvdan.cc/gofumpt@latest)"
	@echo "  docker-up      - Start Docker services"
	@echo "  docker-down    - Stop Docker services and remove compose volumes (Kafka data reset)"
	@echo "  kafka-init     - Run topic bootstrap (kafka-init service; same as on docker-up)"

reset:
	@echo "Dropping database..."
	@dropdb --if-exists --force $(DB_NAME)
	@echo "Creating database..."
	@createdb $(DB_NAME)
	@echo "Running migrations up..."
	@$(MIGRATE_CMD) -path migrations -database "$(DB_URL)" up
	@echo "Seeding database..."
	@make seed
