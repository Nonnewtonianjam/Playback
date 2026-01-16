.PHONY: up down logs ps clean shell-clickhouse shell-postgres shell-redis help

help:
	@echo "Incident Time Machine - Development Commands"
	@echo ""
	@echo "make up              - Start all services"
	@echo "make down            - Stop all services"
	@echo "make logs            - Tail logs from all services"
	@echo "make ps              - Show running services"
	@echo "make clean           - Remove all volumes (requires confirmation)"
	@echo "make shell-clickhouse - Open ClickHouse client"
	@echo "make shell-postgres   - Open PostgreSQL client"
	@echo "make shell-redis      - Open Redis client"

up:
	docker-compose up -d --build
	@echo "Waiting for services to be healthy..."
	@sleep 10
	@echo "Services are ready!"
	@make ps

down:
	docker-compose down

logs:
	docker-compose logs -f

ps:
	docker-compose ps

clean:
	@echo "WARNING: This will delete all data volumes!"
	@echo "Are you sure? [y/N] " && read ans && [ $${ans:-N} = y ]
	docker-compose down -v
	rm -rf data/
	@echo "All volumes removed"

shell-clickhouse:
	docker-compose exec clickhouse clickhouse-client

shell-postgres:
	docker-compose exec postgres psql -U itm -d itm_metadata

shell-redis:
	docker-compose exec redis redis-cli
