-include .env
UPLOAD_DIR ?= $(CURDIR)/data/uploads
VISION_PROVIDER ?= local
export

# Pinned tools, built from source; checksums are verified against sum.golang.org.
GOOSE := go run github.com/pressly/goose/v3/cmd/goose@v3.30.2
SQLC  := CGO_ENABLED=0 go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1
LINT  := go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
VULN  := go run golang.org/x/vuln/cmd/govulncheck@v1.11.0

.PHONY: help setup db-up db-down migrate migrate-status generate api web fmt lint test test-integration measure rebuild-lineups verify-data benchmark backup restore test-backup publish import-published sync e2e vuln check

help: ## List commands
	@grep -hE '^[a-z-]+:.*##' Makefile | awk -F ':.*## ' '{printf "%-16s %s\n", $$1, $$2}'

setup: ## Install dependencies and create .env if missing
	test -f .env || cp .env.example .env
	cd backend && go mod download
	cd frontend && npm ci --ignore-scripts

db-up: ## Start PostgreSQL and wait until healthy
	docker compose up -d --wait

db-down: ## Stop PostgreSQL (data is kept)
	docker compose down

migrate: ## Apply all migrations
	cd backend && $(GOOSE) -dir migrations postgres "$(DATABASE_URL)" up

migrate-status: ## Show migration status
	cd backend && $(GOOSE) -dir migrations postgres "$(DATABASE_URL)" status

generate: ## Regenerate SQLC code
	cd backend && $(SQLC) generate

api: ## Run the API
	cd backend && go run ./cmd/server

web: ## Run the frontend dev server
	cd frontend && npm run dev

fmt: ## Format all code
	cd backend && gofmt -w .
	cd frontend && npm run fmt

lint: ## Lint and type-check
	cd backend && test -z "$$(gofmt -l .)" && go vet ./... && $(LINT) run
	cd frontend && npm run lint

test: ## Run unit tests
	cd backend && go test -short ./...
	cd frontend && npm test

test-integration: ## Run every Go test against the PostgreSQL server in TEST_DATABASE_URL
	cd backend && go test ./...

measure: ## Measure the screenshot reader on your own screenshots in data/
	cd backend && SCREENSHOTS=../../../data go test ./internal/vision -run Real -count=1 -v | grep -v '^    saw'

rebuild-lineups: ## Work out the lineups of every game again
	cd backend && go run ./cmd/maintain rebuild-lineups

verify-data: ## Compare derived data and screenshots with their sources; REPAIR=1 rebuilds derived data
	cd backend && go run ./cmd/maintain verify $(if $(REPAIR),--repair)

benchmark: ## Measure reads with 5,000 invented games in a throwaway database
	cd backend && go run ./cmd/benchmark

backup: ## Save the database and every screenshot to one file in data/backups/
	scripts/backup.sh

restore: ## Restore FILE=data/backups/... into an empty database and upload folder
	scripts/restore.sh "$(FILE)"

test-backup: ## Test backup and restore in throwaway databases
	scripts/backup_test.sh

publish: ## Update the read-only copy on GitHub Pages
	scripts/publish.sh

import-published: ## Load the copy on GitHub Pages into an empty database, to start on another computer
	scripts/import-published.sh

sync: ## Combine the data of two computers through the private repository in SYNC_REPO
	scripts/sync.sh

e2e: ## Run browser tests on their own ports and database
	cd frontend && npx playwright install --only-shell chromium && npx playwright test

vuln: ## Check the backend for known vulnerabilities; needs a network
	cd backend && $(VULN) ./...

check: lint test ## Everything that must pass before a commit
	cd frontend && npm run build
