.PHONY: build run stop restart clean logs migrate-up migrate-down seed mock

mock:
	cd backend && go generate ./...

# Environment settings
ifneq (,$(wildcard backend/.env))
    include backend/.env
    export
endif

run:
	cd backend && go run cmd/api/main.go

build:
	docker compose build

up:
	docker compose up -d

down:
	docker compose down

restart: down up

clean:
	docker compose down -v

logs:
	docker compose logs -f api

# Database migrations
migrate-up:
	cd backend && goose -dir database/migrations postgres "host=127.0.0.1 user=${DB_USER} password=${DB_PASSWORD} dbname=${DB_NAME} sslmode=disable" up

migrate-down:
	cd backend && goose -dir database/migrations postgres "host=127.0.0.1 user=${DB_USER} password=${DB_PASSWORD} dbname=${DB_NAME} sslmode=disable" down

seed:
	cat backend/database/seeders/20260410000004_seed_data.sql | docker compose exec -T db psql -U ${DB_USER} -d ${DB_NAME}
