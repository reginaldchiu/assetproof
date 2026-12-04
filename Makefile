.PHONY: build test test-race run fmt vet clean \
				env dev-up dev-down dev-logs dev-ps dev-shell

COMPOSE = docker compose --project-directory . -f deployments/docker/compose.yaml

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
