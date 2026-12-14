.PHONY: help infra-up infra-down backend-run backend-test web-install web-dev web-build

help:
	@echo "ProcuraOS development commands"
	@echo "  make infra-up      Start PostgreSQL and Redis"
	@echo "  make infra-down    Stop local infrastructure"
	@echo "  make backend-run   Run the Go API"
	@echo "  make backend-test  Run Go tests"
	@echo "  make web-install   Install frontend dependencies"
	@echo "  make web-dev       Run the frontend development server"
	@echo "  make web-build     Build the frontend"

infra-up:
	docker compose up -d

infra-down:
	docker compose down

backend-run:
	cd backend && go run ./cmd/api

backend-test:
	cd backend && go test ./...

web-install:
	cd apps/web && npm install

web-dev:
	cd apps/web && npm run dev

web-build:
	cd apps/web && npm run build
