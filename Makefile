SHELL := /bin/bash

.DEFAULT_GOAL := help

DATABASE_URL ?= postgres://postgres:postgres@localhost:5432/library?sslmode=disable
TEST_DATABASE_URL ?= postgres://postgres:postgres@localhost:5432/library_test?sslmode=disable

.PHONY: help install db-up db-down migrate seed api web test test-integration fmt vet check generate compose-up compose-down

help: ## Show available commands
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-18s\033[0m %s\n", $$1, $$2}'

install: ## Install frontend dependencies
	cd frontend && npm install

db-up: ## Start only PostgreSQL with Docker Compose
	docker compose up -d db

db-down: ## Stop the Docker Compose stack
	docker compose down

migrate: ## Apply embedded migrations
	cd backend && DATABASE_URL="$(DATABASE_URL)" go run ./cmd/migrate

seed: ## Insert idempotent sample data
	cd backend && DATABASE_URL="$(DATABASE_URL)" go run ./cmd/seed

api: ## Run the Go API
	cd backend && DATABASE_URL="$(DATABASE_URL)" go run ./cmd/api

web: ## Run the Next.js dev server
	cd frontend && npm run dev

test: ## Run backend unit tests
	cd backend && go test -count=1 ./...

test-integration: ## Run backend tests including PostgreSQL integration tests
	cd backend && TEST_DATABASE_URL="$(TEST_DATABASE_URL)" go test -count=1 ./...

fmt: ## Format Go code
	cd backend && gofmt -w .

vet: ## Run Go static checks
	cd backend && go vet ./...

check: ## Run backend and frontend checks
	cd backend && test -z "$$(gofmt -l .)" && go vet ./... && go test -count=1 ./...
	cd frontend && npm run typecheck && npm run lint

generate: ## Regenerate TypeScript types from the OpenAPI spec
	cd frontend && npm run generate:api-types

compose-up: ## Start PostgreSQL, API and frontend with Docker Compose
	docker compose up --build

compose-down: ## Stop and remove the Docker Compose stack
	docker compose down
