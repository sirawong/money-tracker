DB_URL=postgresql://postgres:password@localhost:5432/money_tracker?sslmode=disable

.PHONY: run build migrate-up migrate-down sqlc createdb dropdb \
        docker-build docker-up docker-down docker-db \
        wire generate

run:
	go run cmd/api/main.go

build:
	go build -o bin/api cmd/api/main.go

createdb:
	createdb --username=postgres --owner=postgres money_tracker

dropdb:
	dropdb --username=postgres money_tracker

migrate-up:
	migrate -path db/migration -database "$(DB_URL)" -verbose up

migrate-down:
	migrate -path db/migration -database "$(DB_URL)" -verbose down

migrate-up-1:
	migrate -path db/migration -database "$(DB_URL)" -verbose up 1

migrate-down-1:
	migrate -path db/migration -database "$(DB_URL)" -verbose down 1

sqlc:
	sqlc generate

wire:
	go run -mod=mod github.com/google/wire/cmd/wire ./cmd/api/di/

generate: wire sqlc

tidy:
	go mod tidy

# Docker -----------------------------------------------------------------------
docker-build:
	docker compose build

docker-up:
	docker compose up -d

docker-down:
	docker compose down

# Start only the DB (useful for local `make run` against dockerised postgres)
docker-db:
	docker compose up -d db
