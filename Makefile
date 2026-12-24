CONFIG_PATH ?= ./config/local.yaml
DATABASE_URL ?= postgres://oipatent:oipatent@localhost:5432/oipatent?sslmode=disable
MOCKGEN ?= go run go.uber.org/mock/mockgen@v0.6.0
GOLANGCI_LINT ?= golangci-lint

.PHONY: build run test test-integration cover lint mocks migrate-up migrate-down docker-up docker-down docker-logs

build:
	go build -o bin/server ./cmd

run:
	CONFIG_PATH=$(CONFIG_PATH) go run ./cmd

test:
	go test -race ./...

test-integration:
	go test -race -tags=integration ./...

cover:
	go test -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

lint:
	$(GOLANGCI_LINT) run ./...

mocks:
	$(MOCKGEN) -source=internal/modules/repository/repository.go -destination=internal/modules/repository/mocks/repository_mock.go -package=mocks

migrate-up:
	migrate -path ./schema -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path ./schema -database "$(DATABASE_URL)" down 1

docker-up:
	docker compose up --build -d

docker-down:
	docker compose down

docker-logs:
	docker compose logs -f app
