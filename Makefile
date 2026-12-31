GO ?= go
GOLANGCI ?= golangci-lint
COMPOSE ?= docker compose
TEST_DATABASE_URL ?= postgres://orders:orders@localhost:5432/orders?sslmode=disable

.PHONY: help tidy fmt lint test test-unit test-integration test-race build run compose-up compose-down migrate

help:
	@echo "Targets: tidy fmt lint test test-unit test-integration build run compose-up compose-down"

tidy:
	$(GO) mod tidy

fmt:
	$(GO) fmt ./...

lint:
	$(GOLANGCI) run ./...

test-unit:
	$(GO) test -race -count=1 ./internal/...

test-integration:
	TEST_DATABASE_URL=$(TEST_DATABASE_URL) $(GO) test -race -tags=integration -count=1 ./tests/integration/...

test: test-unit test-integration

test-race: test

build:
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags="-s -w" -o bin/orders-api ./cmd/api

run:
	$(GO) run ./cmd/api

compose-up:
	$(COMPOSE) up --build -d

compose-down:
	$(COMPOSE) down -v

migrate:
	$(GO) run ./cmd/api
