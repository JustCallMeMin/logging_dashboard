.PHONY: help run-backend run-frontend install-frontend build-frontend test test-coverage clean build-backend setup-db run-backend-db

# Load .env file if it exists
ifneq (,$(wildcard ./.env))
    include .env
    export
endif

help:
	@echo "Available targets:"
	@echo "  make test              - Run Go tests"
	@echo "  make test-coverage    - Run tests with coverage report"
	@echo "  make build-backend     - Build Go backend binary"
	@echo "  make run-backend       - Run Go backend server (in-memory)"
	@echo "  make run-backend-db    - Run Go backend server with PostgreSQL"
	@echo "  make setup-db          - Setup PostgreSQL database (creates DB if not exists)"
	@echo "  make install-frontend  - Install frontend dependencies"
	@echo "  make build-frontend    - Build frontend for production"
	@echo "  make run-frontend      - Run frontend dev server"
	@echo "  make clean             - Clean build artifacts"
	@echo ""
	@echo "Environment variables (use .env file or export):"
	@echo "  PORT                   - Server port (default: 8080)"
	@echo "  DATABASE_URL           - PostgreSQL connection string"

test:
	go test ./...

test-coverage:
	go test ./... -coverprofile=coverage.out
	go tool cover -func=coverage.out
	@echo ""
	@echo "Coverage report generated: coverage.out"
	@echo "View HTML report: go tool cover -html=coverage.out"

build-backend:
	go build -o bin/server ./cmd/server

run-backend:
	@echo "Starting backend server (in-memory mode)..."
	@echo "To use PostgreSQL, run: make run-backend-db"
	go run cmd/server/main.go

run-backend-db:
	@if [ -z "$$DATABASE_URL" ]; then \
		echo "Error: DATABASE_URL not set. Please:"; \
		echo "  1. Copy .env.example to .env"; \
		echo "  2. Update DATABASE_URL in .env file"; \
		echo "  3. Run: make run-backend-db"; \
		exit 1; \
	fi
	@echo "Starting backend server with PostgreSQL..."
	go run cmd/server/main.go

setup-db:
	@if [ -z "$$DATABASE_URL" ]; then \
		echo "Error: DATABASE_URL not set in environment"; \
		echo "Please set DATABASE_URL before running setup-db"; \
		exit 1; \
	fi
	@echo "Setting up PostgreSQL database..."
	@psql "$$DATABASE_URL" -c "SELECT 1" > /dev/null 2>&1 || \
		psql "$$(echo $$DATABASE_URL | sed 's|/logging_dashboard|/postgres|')" \
		-c "CREATE DATABASE logging_dashboard;" 2>/dev/null || \
		echo "Note: Database may already exist or connection failed"
	@echo "Database setup complete. Schema will be created automatically on first run."

run-frontend:
	cd frontend && npm run dev

install-frontend:
	cd frontend && npm install

build-frontend:
	cd frontend && npm run build

clean:
	rm -rf frontend/node_modules
	rm -rf frontend/dist
	rm -rf bin
	rm -f coverage.out
	go clean

