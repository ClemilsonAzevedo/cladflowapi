COMPOSE ?= docker compose

.PHONY: help build up dev dev-down down restart logs ps test clean db-logs api-logs worker-logs sh db-shell redis-shell migration seed

help:
	@printf "%s\n" \
	"Available targets:" \
	"  make build       Build the API image" \
	"  make up          Start API, Postgres and Redis in containers" \
	"  make dev         Start API and worker with Air live reload" \
	"  make dev-down    Stop the live-reload development stack" \
	"  make down        Stop and remove containers" \
	"  make restart     Restart the full stack" \
	"  make logs        Follow logs from all services" \
	"  make api-logs    Follow API logs" \
	"  make worker-logs Follow worker logs" \
	"  make db-logs     Follow Postgres logs" \
	"  make ps          Show service status" \
	"  make test        Run Go tests locally" \
	"  make migration name=create_users Create a new SQL migration pair" \
	"  make sh          Open a shell in the API container" \
	"  make db-shell    Open psql in the Postgres container" \
	"  make redis-shell Open redis-cli in the Redis container" \
	"  make clean       Remove containers, volumes and orphans" \
	"  make seed        Populate DB with demo data (1 academia, gerente, professor, atleta)"

build:
	$(COMPOSE) build api

up:
	$(COMPOSE) up --build -d

dev:
	$(COMPOSE) -f docker-compose.yml -f docker-compose.dev.yml up --build -d

dev-down:
	$(COMPOSE) -f docker-compose.yml -f docker-compose.dev.yml down

down:
	$(COMPOSE) down

restart: down up

logs:
	$(COMPOSE) logs -f

api-logs:
	$(COMPOSE) logs -f api

worker-logs:
	$(COMPOSE) logs -f worker

db-logs:
	$(COMPOSE) logs -f db

ps:
	$(COMPOSE) ps

test:
	go test ./...

migration:
	@if [ -z "$(name)" ]; then \
		echo "usage: make migration name=create_users"; \
		exit 1; \
	fi
	@sh scripts/create_migration.sh "$(name)"

sh:
	$(COMPOSE) exec api sh

db-shell:
	$(COMPOSE) exec db psql -U postgres -d cladflow

redis-shell:
	$(COMPOSE) exec redis redis-cli

seed:
	@go run scripts/seed_demo.go
	$(COMPOSE) exec -T db psql -U postgres -d cladflow -f /dev/stdin < scripts/seed_demo.sql

clean:
	$(COMPOSE) down --volumes --remove-orphans
