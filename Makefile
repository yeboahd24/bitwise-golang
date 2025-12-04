.PHONY: run dev sqlc migrate test build docker-up docker-down

run:
	docker compose up --build

dev:
	air -c .air.toml

sqlc:
	sqlc generate

migrate:
	docker compose exec postgres psql -U user -d bitwise -f /docker-entrypoint-initdb.d/schema.sql

test:
	go test -v ./...

build:
	go build -o bin/api cmd/api/main.go

docker-up:
	docker compose up -d postgres

docker-down:
	docker compose down

run-local:
	go run cmd/api/main.go

install-deps:
	go mod tidy
	go mod download