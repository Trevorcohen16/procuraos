.PHONY: help infra-up infra-down db-migrate-up db-migrate-down db-create-runtime-role db-generate backend-run backend-test web-install web-dev web-build

help:
	@echo "ProcuraOS development commands"
	@echo "  make infra-up      Start PostgreSQL and Redis"
	@echo "  make infra-down    Stop local infrastructure"
	@echo "  make db-migrate-up Apply database migrations"
	@echo "  make db-migrate-down Roll back the latest migration"
	@echo "  make db-create-runtime-role Create the restricted API database role"
	@echo "  make db-generate    Generate typed Go database code"
	@echo "  make backend-run   Run the Go API"
	@echo "  make backend-test  Run Go tests"
	@echo "  make web-install   Install frontend dependencies"
	@echo "  make web-dev       Run the frontend development server"
	@echo "  make web-build     Build the frontend"

infra-up:
	docker compose up -d

infra-down:
	docker compose down

db-migrate-up:
	docker compose run --rm migrate up

db-migrate-down:
	docker compose run --rm migrate down 1

db-generate:
	cd backend && go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.29.0 generate -f sqlc.yaml

db-create-runtime-role:
	docker compose exec -T postgres sh -c 'psql -v ON_ERROR_STOP=1 --username "$$POSTGRES_USER" --dbname "$$POSTGRES_DB" --set=app_password="$$POSTGRES_APP_PASSWORD" --set=database_name="$$POSTGRES_DB" -f /scripts/grant_runtime_role.sql'

backend-run:
	cd backend && set -a && . ../.env && set +a && go run ./cmd/api

backend-test:
	cd backend && go test ./...

web-install:
	cd apps/web && npm install

web-dev:
	cd apps/web && npm run dev

web-build:
	cd apps/web && npm run build
