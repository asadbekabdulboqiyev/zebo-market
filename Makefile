.PHONY: test build run api bot web docker-up docker-down fmt vet

fmt:
	gofmt -w $$(find . -name '*.go')

vet:
	go vet ./...

test:
	go test ./internal/parser/... ./internal/auth/... -count=1 -v

build:
	go build -o bin/zebo-api ./cmd/api
	go build -o bin/zebo-bot ./cmd/bot

run:
	go run ./cmd/api

api:
	BOT_POLLING=true go run ./cmd/api

bot:
	go run ./cmd/bot

web:
	cd web && npm install && npm run dev

docker-up:
	docker compose up --build

docker-down:
	docker compose down

docker-prod:
	docker compose --profile prod up --build -d
