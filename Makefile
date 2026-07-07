# =============================================================================
# Enterprise Autopilot Agent — Makefile
# =============================================================================

.PHONY: help build run test lint migrate docker-up docker-down clean

# Default target
help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

# ---------------------------------------------------------------------------
# Backend
# ---------------------------------------------------------------------------

build: ## Build backend binaries
	cd backend && go build -o bin/api ./cmd/api
	cd backend && go build -o bin/worker ./cmd/worker
	cd backend && go build -o bin/migrate ./cmd/migrate

run-api: ## Run the API server
	cd backend && go run ./cmd/api

run-worker: ## Run the Temporal worker
	cd backend && go run ./cmd/worker

test: ## Run all backend tests
	cd backend && go test ./internal/... ./pkg/... -v -cover -race

test-short: ## Run tests without integration tests
	cd backend && go test ./internal/... ./pkg/... -short -v

lint: ## Run linters
	cd backend && golangci-lint run ./...

migrate-up: ## Run database migrations
	cd backend && go run ./cmd/migrate up

migrate-down: ## Rollback last migration
	cd backend && go run ./cmd/migrate down

migrate-create: ## Create a new migration (usage: make migrate-create NAME=create_users)
	cd backend && go run ./cmd/migrate create $(NAME)

# ---------------------------------------------------------------------------
# Frontend
# ---------------------------------------------------------------------------

frontend-install: ## Install frontend dependencies
	cd frontend && npm install

frontend-dev: ## Run frontend dev server
	cd frontend && npm run dev

frontend-build: ## Build frontend for production
	cd frontend && npm run build

frontend-lint: ## Lint frontend code
	cd frontend && npm run lint

# ---------------------------------------------------------------------------
# Docker
# ---------------------------------------------------------------------------

docker-infra: ## Start infrastructure services (PG, Redis, NATS, Temporal)
	docker-compose -f docker-compose.infra.yml up -d

docker-infra-down: ## Stop infrastructure services
	docker-compose -f docker-compose.infra.yml down

docker-up: ## Start full stack
	docker-compose up -d --build

docker-down: ## Stop full stack
	docker-compose down

docker-logs: ## View docker logs
	docker-compose logs -f

# ---------------------------------------------------------------------------
# Development
# ---------------------------------------------------------------------------

dev: docker-infra ## Start development environment
	@echo "Infrastructure started. Run 'make run-api' and 'make run-worker' in separate terminals."
	@echo "Then run 'make frontend-dev' for the frontend."

seed: ## Seed database with demo data
	cd backend && go run ./cmd/migrate seed

clean: ## Clean build artifacts
	cd backend && rm -rf bin/ tmp/
	cd frontend && rm -rf .next/ node_modules/

generate: ## Generate code (OpenAPI, protobuf)
	cd backend && go generate ./...

# ---------------------------------------------------------------------------
# Production
# ---------------------------------------------------------------------------

docker-build-api: ## Build API Docker image
	docker build -f deploy/docker/Dockerfile.api -t autopilot-api:latest .

docker-build-worker: ## Build Worker Docker image
	docker build -f deploy/docker/Dockerfile.worker -t autopilot-worker:latest .

docker-build-frontend: ## Build Frontend Docker image
	docker build -f deploy/docker/Dockerfile.frontend -t autopilot-frontend:latest .

helm-install: ## Install Helm chart
	helm install autopilot deploy/helm/autopilot -f deploy/helm/autopilot/values.yaml

helm-upgrade: ## Upgrade Helm chart
	helm upgrade autopilot deploy/helm/autopilot -f deploy/helm/autopilot/values.yaml
