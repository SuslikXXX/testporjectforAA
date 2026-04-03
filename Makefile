.PHONY: build test lint run docker-build docker-up docker-down proto

VERSION := $(shell git describe --tags --always 2>/dev/null || echo "dev")

build:
	go build -ldflags="-X main.version=$(VERSION)" -o app ./cmd/ratesd

test:
	go test -race -count=1 ./...

lint:
	golangci-lint run ./...

proto:
	buf generate

run: build
	./app

docker-build:
	docker build -t ratesd:$(VERSION) .

docker-up:
	docker compose up --build -d

docker-down:
	docker compose down -v
