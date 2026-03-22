BINARY_NAME=vocabkit-api
MIGRATE=migrate -path migrations -database "$(DB_URL)"

.PHONY: run build test migrate-up migrate-down docker-up docker-down docker-logs

run:
	go run ./cmd/api

build:
	go build -o bin/$(BINARY_NAME) ./cmd/api

test:
	go test ./...

migrate-up:
	$(MIGRATE) up

migrate-down:
	$(MIGRATE) down 1

docker-up:
	docker compose up -d

docker-down:
	docker compose down

docker-logs:
	docker compose logs -f api
