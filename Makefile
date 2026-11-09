.PHONY: tidy test run migrate seed build

tidy:
	go mod tidy

test:
	go test ./...

build:
	go build -o bin/lap-api ./cmd/api

run:
	go run ./cmd/api

migrate:
	go run ./cmd/migrate

seed:
	go run ./cmd/seed
