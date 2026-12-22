<p align="center">
  <a href="https://gin-gonic.com" target="_blank">
    <img src="https://raw.githubusercontent.com/gin-gonic/logo/master/color.png" width="160" alt="Gin Logo">
  </a>
</p>

# Sandbox Runner API
Backend that runs small code snippets with time and resource limits.

What it does

Receives a code snippet, runs it with time and memory limits, and returns
the output, exit code, duration, and resource usage. An API key protects the
API, and every response includes an X-Request-ID header.

Stack

Go 1.27 - Gin - MySQL 8.4 - Docker

Setup

    cp .env.example .env
    docker compose up -d mysql

Run

    go run ./cmd/api

The server listens on port 8080 by default. Set HTTP_PORT to change it.

Docker Compose

    cp .env.example .env
    docker compose up --build

This starts MySQL and the API. The API container uses the local runner with
Go, Python 3 and Bash installed. For isolated Docker containers, run the API
on the host with RUNNER=docker and run make pull-images first.

Test

    make test
    make test-race

Integration tests (MySQL running):

    go test -tags=integration ./internal/infrastructure/persistence/mysql/ -v
    go test -tags=integration ./internal/infrastructure/runner/docker/ -v

Endpoints

GET /health
Returns 200 with:

    {"status":"ok"}

GET /ready
Returns 200 when MySQL is ready:

    {"status":"ok","checks":{"database":"ok"}}

GET /languages (requires X-API-Key)
Lists supported languages and their limits.

POST /api/v1/executions (requires X-API-Key)
Runs a code snippet. Accepts language, code, timeout_ms and memory_mb.

GET /api/v1/executions/:id (requires X-API-Key)
Returns execution metadata saved in MySQL.

Swagger UI

    http://localhost:8080/swagger/index.html

Project structure

    cmd/api                              application entry point and HTTP server
    internal/application                 use cases and ports
    internal/domain                      entities, limits and errors
    internal/infrastructure/config       environment settings
    internal/infrastructure/http         router, handlers and middleware
    internal/infrastructure/persistence  MySQL connection pool and repository
    internal/infrastructure/runner       local and Docker runners
    internal/platform                    logger and request ID helpers
    migrations                           database schema
    Dockerfile                           multi-stage API image
    docker-compose.yml                   API and MySQL services

Checks

    make fmt-check
    make vet
    make test
    make build
    make lint

CI runs format, vet, tests, build, lint, MySQL integration tests and Docker
integration tests on every pull request.

Security

The local runner applies timeout, CPU, memory, file size and open file limits
and truncates output. It is not a sandbox for untrusted users. Use RUNNER=docker
for isolated containers with no network, read-only root filesystem, dropped
capabilities and no-new-privileges.

Limitations

Rate limiting and concurrency limits are per instance and in memory.
Execution history stores metadata only, never code or output.
Prometheus /metrics is not implemented, execution metrics are in structured logs.

Status

Stable release v1.0.0.
