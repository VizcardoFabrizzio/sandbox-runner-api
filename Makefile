.PHONY: run test test-race build fmt fmt-check vet lint tidy db-up db-down swagger pull-images

run:
	go run ./cmd/api

test:
	go test ./...

test-race:
	CGO_ENABLED=1 go test -race ./...

build:
	go build ./...

fmt:
	gofmt -w .

fmt-check:
	@test -z "$$(gofmt -l .)" || (echo "unformatted files:" && gofmt -l . && exit 1)

vet:
	go vet ./...

lint:
	golangci-lint run

tidy:
	go mod tidy

db-up:
	docker compose up -d mysql

db-down:
	docker compose down

swagger:
	swag init -g cmd/api/main.go -o docs --parseInternal

pull-images:
	docker pull python:3.12-slim
	docker pull bash:5.2.15
	docker pull golang:1.27
	docker build -t sandbox-go:1.27 images/go
