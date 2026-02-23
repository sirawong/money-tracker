ifneq (,$(wildcard ./.env))
    include .env
    export
endif

# Replace localhost with db for docker-network access
DB_URL_DOCKER=$(subst localhost,db,$(DB_SOURCE))

.PHONY: run build migrate-up migrate-down sqlc createdb dropdb \
        docker-build docker-up docker-down docker-db \
        wire wire-install mock mock-install generate \
        test test-cover test-service

run:
	go run cmd/api/main.go

build:
	go build -o bin/api cmd/api/main.go

createdb:
	docker compose exec db createdb --username=postgres --owner=postgres money_tracker

dropdb:
	docker compose exec db dropdb --username=postgres money_tracker

migrate-up:
	docker compose run --rm migrate -path=/migration -database="$(DB_URL_DOCKER)" up

migrate-down:
	docker compose run --rm migrate -path=/migration -database="$(DB_URL_DOCKER)" down

migrate-up-1:
	docker compose run --rm migrate -path=/migration -database="$(DB_URL_DOCKER)" up 1

migrate-down-1:
	docker compose run --rm migrate -path=/migration -database="$(DB_URL_DOCKER)" down 1

sqlc:
	sqlc generate

wire-install:
	go install github.com/google/wire/cmd/wire@latest

wire:
	@test -f scripts/gen_wire.sh || (echo "Error: Script not found"; exit 1)
	bash scripts/gen_wire.sh

mock-install:
	go install go.uber.org/mock/mockgen@latest

mock:
	go generate ./internal/domain/... ./internal/service/...

generate: wire sqlc mock

tidy:
	go mod tidy

# Testing ---------------------------------------------------------------------
test:
	go test -race ./... -count=1

test-cover:
	go test -race ./... -count=1 -coverprofile=coverage.out && go tool cover -func=coverage.out

test-service:
	go test -race ./internal/service/... -count=1 -coverprofile=coverage.out && go tool cover -func=coverage.out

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
