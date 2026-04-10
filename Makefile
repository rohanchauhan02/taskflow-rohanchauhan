.PHONY: build run stop restart clean logs migrate-up migrate-down seed

# Load .env file from backend directory
ifneq (,$(wildcard backend/.env))
    include backend/.env
    export
endif

build:
	docker compose build

run:
	docker compose up -d

stop:
	docker compose down

restart: stop run

clean:
	docker compose down -v

logs:
	docker compose logs -f api

# Note: The API automatically runs migrations and seeders on startup.
# Use these only if you have 'goose' installed or want to run via go.
migrate-up:
	cd backend && goose -dir database/migrations postgres "host=127.0.0.1 user=${DB_USER} password=${DB_PASSWORD} dbname=${DB_NAME} sslmode=disable" up

migrate-down:
	cd backend && goose -dir database/migrations postgres "host=127.0.0.1 user=${DB_USER} password=${DB_PASSWORD} dbname=${DB_NAME} sslmode=disable" down

seed:
	cat backend/database/seeders/20260410000004_seed_data.sql | docker compose exec -T db psql -U ${DB_USER} -d ${DB_NAME}
