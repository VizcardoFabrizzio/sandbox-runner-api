<p align="center">
  <a href="https://gin-gonic.com" target="_blank">
    <img src="https://raw.githubusercontent.com/gin-gonic/logo/master/color.png" width="160" alt="Gin Logo">
  </a>
</p>

# Sandbox Runner API
Backend that runs small code snippets with time and resource limits.


What it does

Receives a code snippet, runs it with time and memory limits, and returns
the output, exit code, duration, and resource usage.

Stack

Go 1.27 -
Gin -
MySQL 8.4 -
Docker

Setup

    cp .env.example .env
    docker compose up -d mysql

Run

    go run ./cmd/api

The server listens on port 8080 by default. Set HTTP_PORT to change it.

Test

    go test ./...

Endpoints

GET /health

Returns 200 with:

    {"status":"ok"}

GET /ready

Returns 200 when MySQL is ready:

    {"status":"ok","checks":{"database":"ok"}}
    
Project structure

    cmd/api                              application entry point
    internal/infrastructure/config       environment settings
    internal/infrastructure/http         router and handlers
    internal/infrastructure/persistence  MySQL connection pool
    internal/platform/logger             structured logger
    migrations                           database schema

Checks

    make fmt-check
    make vet
    make test
    make build
    make lint

CI runs format, vet, tests, build and lint on every pull request.    
Status

Work in progress.
