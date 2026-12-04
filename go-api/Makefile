PORT         ?= 8080
DATABASE_URL ?= postgres://localhost:5432/royal_listing?sslmode=disable
DB_NAME      ?= royal_listing

export PORT DATABASE_URL

.DEFAULT_GOAL := help

.PHONY: help run build seed seed-reset db-create db-up db-down tidy vet

help: ## Show available commands
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}'

run: ## Run the API server
	go run ./cmd/api

build: ## Build the API and seeder binaries into bin/
	go build -o bin/api ./cmd/api
	go build -o bin/seed ./cmd/seed

seed: ## Create tables and seed products and bids (skips if data exists)
	go run ./cmd/seed

seed-reset: ## Create tables, wipe products and bids, then seed again
	go run ./cmd/seed -reset

db-create: ## Create the database on a local PostgreSQL
	createdb $(DB_NAME)

db-up: ## Start PostgreSQL with Docker (creates tables on first start)
	docker compose up -d

db-down: ## Stop the Docker PostgreSQL
	docker compose down

tidy: ## Tidy Go modules
	go mod tidy

vet: ## Run go vet
	go vet ./...
