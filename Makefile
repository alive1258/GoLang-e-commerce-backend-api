.PHONY: run build test migrate-up migrate-down swagger docker-up docker-down seed

run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

test:
	go test ./... -v -race -coverprofile=coverage.out

migrate-up:
	migrate -path migrations -database "postgres://commerce:${DB_PASSWORD}@localhost:5432/commercecore?sslmode=disable" up

migrate-down:
	migrate -path migrations -database "postgres://commerce:${DB_PASSWORD}@localhost:5432/commercecore?sslmode=disable" down 1

swagger:
	swag init -g cmd/api/main.go -o docs

docker-up:
	docker compose up -d --build

docker-down:
	docker compose down

seed:
	go run ./scripts/seed.go