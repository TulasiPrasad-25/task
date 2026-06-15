.PHONY: tidy sqlc test run migrate-up docker-up docker-down

tidy:
	go mod tidy

sqlc:
	sqlc generate

test:
	go test ./...

run:
	go run ./cmd/server

migrate-up:
	goose -dir db/migrations postgres "$$DATABASE_URL" up

docker-up:
	docker compose up --build

docker-down:
	docker compose down -v
