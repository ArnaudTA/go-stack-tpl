SHELL := /bin/bash

.PHONY: up down restart logs ps backend-shell frontend-shell openapi-client go-tidy frontend-build

up:
	docker compose up --build

down:
	docker compose down -v

restart:
	docker compose down
	docker compose up --build

logs:
	docker compose logs -f --tail=200

ps:
	docker compose ps

backend-shell:
	docker compose exec backend sh

frontend-shell:
	docker compose exec frontend sh

openapi-client:
	docker compose run --rm frontend npm run generate:client

go-tidy:
	docker compose run --rm backend go mod tidy

frontend-build:
	docker compose run --rm frontend npm run build
