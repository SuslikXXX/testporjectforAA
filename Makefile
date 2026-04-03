.PHONY: build test lint run docker-build docker-up docker-down proto

BIN := ratesd
VERSION := $(shell git describe --tags --always 2>/dev/null || echo "dev")

build:
	go build -ldflags="-X main.version=$(VERSION)" -o bin/$(BIN) ./cmd/ratesd

test:
	go test -race -count=1 ./...

lint:
	golangci-lint run ./...

proto:
	buf generate

run: build
	./bin/$(BIN)

docker-build:
	docker build -t $(BIN):$(VERSION) .

docker-up:
	docker compose up --build -d

docker-down:
	docker compose down -v
