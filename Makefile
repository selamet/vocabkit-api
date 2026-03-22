BINARY_NAME=vocabkit-api
MIGRATE=migrate -path migrations -database "$(DB_URL)"

.PHONY: run build migrate-up migrate-down test

run:
	go run ./cmd/api

build:
	go build -o bin/$(BINARY_NAME) ./cmd/api

migrate-up:
	$(MIGRATE) up

migrate-down:
	$(MIGRATE) down

test:
	go test ./...
