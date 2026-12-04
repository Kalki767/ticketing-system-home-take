.PHONY: up down logs test seed admin

NAME ?= Administrator

up:
	docker compose up --build -d

down:
	docker compose down

logs:
	docker compose logs -f

test:
	docker compose run --rm backend-tests
	docker compose run --rm frontend-tests

seed:
	docker compose exec backend seed

admin:
	docker compose exec backend createadmin -email "$(EMAIL)" -password "$(PASSWORD)" -name "$(NAME)"
