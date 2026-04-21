.PHONY:init
init:
	cp --update=none .env.example .env

.PHONY:up
up:
	docker compose up -d --wait psql localstack
	docker compose run --rm migrate up
	docker compose up -d products prometheus consumer

.PHONY:down
down:
	docker compose down

.PHONY:migrations-up
migrations-up:
	docker compose run --rm migrate up

.PHONY:migrations-down
migrations-down:
	docker compose run --rm migrate down 1