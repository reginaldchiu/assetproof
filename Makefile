.PHONY: build test test-race run fmt vet clean \
				env dev-up dev-down dev-logs dev-ps dev-shell dev-clean \
				migrate-create migrate-up migrate-down migrate-version migrate-force

COMPOSE = docker compose --project-directory . -f deployments/docker/compose.yaml
MIGRATIONS_DIR = migrations

build:
	mkdir -p bin
	go build -o bin/assetproof-api ./cmd/api

run:
	@set -a; \
	if [ -f .env ]; then . ./.env; fi; \
	set +a; \
	go run ./cmd/api

test:
	go test -count=1 ./...

test-race:
	go test -race -count=1 ./...

fmt:
	gofmt -w $$(find . -type f -name '*.go' -not -path './vendor/*')

vet:
	go vet ./...

clean:
	rm -rf bin dist

env:
	@test -f .env || cp .env.example .env
	@echo "Environment file ready."

# Docker PostgreSql

dev-up: env
	$(COMPOSE) up -d

dev-down:
	$(COMPOSE) down

dev-logs:
	$(COMPOSE) logs -f postgres

dev-ps:
	$(COMPOSE) ps

dev-shell:
	$(COMPOSE) exec postgres sh -c 'psql -U "$$POSTGRES_USER" -d "$$POSTGRES_DB"'

dev-clean:
	$(COMPOSE) down -v

# Database migrations

migrate-create:
	@test -n "$(name)" || (echo "Usage: make migrate-create name=create_example_table" >&2; exit 1)
	migrate create -ext sql -dir $(MIGRATIONS_DIR) -seq "$(name)"

migrate-up:
	@test -n "$$DATABASE_URL" || (echo "Error: DATABASE_URL is not set" >&2; exit 1)
	migrate -path $(MIGRATIONS_DIR) -database "$$DATABASE_URL" up

migrate-down:
	@test -n "$$DATABASE_URL" || (echo "Error: DATABASE_URL is not set" >&2; exit 1)
	migrate -path $(MIGRATIONS_DIR) -database "$$DATABASE_URL" down 1

migrate-version:
	@test -n "$$DATABASE_URL" || (echo "Error: DATABASE_URL is not set" >&2; exit 1)
	migrate -path $(MIGRATIONS_DIR) -database "$$DATABASE_URL" version

migrate-force:
	@test -n "$$DATABASE_URL" || (echo "Error: DATABASE_URL is not set" >&2; exit 1)
	@test -n "$(version)" || (echo "Usage: make migrate-force version=1" >&2; exit 1)
	@case "$(version)" in \
		''|*[!0-9]*|0) echo "Error: version must be a positive integer" >&2; exit 1;; \
	esac
	migrate -path $(MIGRATIONS_DIR) -database "$$DATABASE_URL" force "$(version)"
