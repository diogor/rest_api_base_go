.PHONY: build run docker-up docker-down migrate sqlc-generate clean

include .env
export $(shell sed 's/=.*//' .env)

build:
	go build -o bin/api ./cmd/api

run: build
	./bin/api

migrate:
	migrate -path internal/migrations -database "${DATABASE_URL}" -verbose up

migrate-down:
	migrate -path internal/migrations -database "${DATABASE_URL}" -verbose down

sqlc-generate:
	sqlc generate

dev:
	air -c .air.toml

clean:
	rm -rf bin/
