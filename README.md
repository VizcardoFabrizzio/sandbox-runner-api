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

Go 1.27 - Gin - MySQL 8.4 - Prometheus - Grafana - Docker

Setup

    cp .env.example .env
    docker compose up -d mysql

Run

    go run ./cmd/api

The server listens on port 8080 by default. Set HTTP_PORT to change it.

Docker Compose

    cp .env.example .env
    docker compose up --build

This starts MySQL, the API, Prometheus and Grafana. The API container uses the
local runner with Go, Python 3 and Bash installed. For isolated Docker
containers, run the API on the host with RUNNER=docker and run make pull-images
first.

Prometheus listens on http://127.0.0.1:9090 and Grafana listens on
http://127.0.0.1:3000. Grafana uses admin / GRAFANA_ADMIN_PASSWORD from .env
(default admin). The Prometheus datasource and the SandboxRunner API dashboard
are created automatically.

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

GET /metrics (requires X-API-Key)
Exposes API and execution metrics in Prometheus format. It is outside the rate
limit and does not record its own requests.

    curl -H "X-API-Key: dev-key" http://localhost:8080/metrics

Monitoring

Prometheus collects metrics from the API and loads alert rules from prometheus/.
Alerts cover API downtime, high 5xx rate and high timeout rate.

Grafana loads the Prometheus datasource and the SandboxRunner API dashboard
from grafana/.

Metrics are kept in memory and reset when the API restarts. Prometheus and
Grafana are bound to localhost.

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
    internal/platform                    logger, metrics and request ID helpers
    migrations                           database schema
    prometheus                           Prometheus config and alert rules
    grafana                              Grafana datasource and dashboard
    Dockerfile                           multi-stage API image
    docker-compose.yml                   API, MySQL, Prometheus and Grafana services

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

Rate limiting, concurrency limits and metrics are per instance and in memory.
Execution history stores metadata only, never code or output.
Prometheus and Grafana are local only.

Status

Stable release v1.1.0.
