.PHONY: help up down logs psql redis-cli tidy mocks build run test cover lint clean

SHELL := /bin/bash

## help: list targets
help:
	@grep -E '^##' Makefile | sed -e 's/## //'

## up: start postgres + redis
up:
	docker compose up -d
	@docker compose ps

## down: stop infra
down:
	docker compose down

## logs: tail infra logs
logs:
	docker compose logs -f

## psql: psql shell
psql:
	docker compose exec postgres psql -U kasir -d kasir

## redis-cli: redis-cli shell
redis-cli:
	docker compose exec redis redis-cli

## tidy: go mod tidy
tidy:
	go mod tidy

## mocks: regenerate gomock mocks
mocks:
	go generate ./...

## build: build server binary to bin/server
build:
	@mkdir -p bin
	go build -o bin/server ./cmd/server

## run: run server
run:
	go run ./cmd/server

## test: run all tests with race
test:
	go test -race ./...

## cover: tests with coverage
cover:
	go test -race -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out | tail -1

## lint: golangci-lint
lint:
	golangci-lint run ./...

## clean: remove build + coverage
clean:
	rm -rf bin/ coverage.out coverage.html
