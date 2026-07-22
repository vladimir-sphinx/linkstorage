.PHONY: up down ps build restart

COMPOSE_FILE = docker-compose.yaml
COMPOSE = docker compose -f $(COMPOSE_FILE)

up:
	$(COMPOSE) down -v
	$(COMPOSE) up -d postgres redis
	$(COMPOSE) build --no-cache links-service
	$(COMPOSE) up -d links-service
	$(COMPOSE) ps

down:
	$(COMPOSE) down -v

restart:
	$(COMPOSE) restart
	$(COMPOSE) ps

build:
	$(COMPOSE) build

build-links:
	$(COMPOSE) build --no-cache links-service

migrate-up: ## Выполнить миграции вверх
	#docker exec -t postgres psql -U postgres -c "CREATE DATABASE linkdb;" && \
    docker exec -t postgres psql -U postgres -d postgres -f /docker-entrypoint-initdb.d/001_create_links_table.sql
