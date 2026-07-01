ifneq (,$(wildcard .env))
include .env
export
endif

APP_NAME ?= go-backend-template
DATABASE_URL ?= postgres://postgres:postgres@localhost:5432/go_backend_template?sslmode=disable
MIGRATIONS_DIR := migrations

.PHONY: run test fmt tidy docker-up docker-down migrate-up migrate-down migrate-create

run:
	go run ./cmd/api

test:
	go test ./...

fmt:
	gofmt -w cmd internal

tidy:
	go mod tidy

docker-up:
	docker compose up --build

docker-down:
	docker compose down

migrate-up:
	migrate -path $(MIGRATIONS_DIR) -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path $(MIGRATIONS_DIR) -database "$(DATABASE_URL)" down

migrate-create:
	migrate create -ext sql -dir $(MIGRATIONS_DIR) -seq $(name)
