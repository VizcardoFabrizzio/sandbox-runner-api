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

Architecture

```mermaid
flowchart LR
    Client[HTTP Client] --> API[API Go]
    API --> Runner[Local or Docker Runner]
    API --> MySQL[(MySQL)]
    Prometheus[Prometheus] -->|GET /metrics| API
    Grafana[Grafana] --> Prometheus
```

The API validates the request, runs the snippet with the configured runner,
stores execution metadata in MySQL and exposes Prometheus metrics. The local
and Docker runners share the same runner interface.

Stack

Go 1.27 - Gin - MySQL 8.4 - Prometheus - Grafana - Docker - Caddy -
Terraform - Ansible - GitHub Actions - Cloudflare Quick Tunnel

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

Deployment

The API can be deployed to a local VM with Terraform and Ansible. A self-hosted
GitHub Actions runner deploys the GHCR image when a v* tag is pushed or when the
Deploy workflow is started manually. The deployment applies pending database
migrations and checks that the API is ready through Caddy.

cloudflared exposes Caddy through a free Cloudflare Quick Tunnel. Only Caddy is
exposed to the internet. The tunnel URL is temporary, changes when the tunnel or
VM restarts and has no uptime guarantee.

See docs/deployment.md for the full setup, runner registration, migrations and
tunnel recovery. See docs/architecture.md for request flow and execution states
and docs/runbook.md for troubleshooting and recovery.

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

    .github/workflows                    CI, release and deploy workflows
    cmd/api                              application entry point and HTTP server
    internal/application                 use cases and ports
    internal/domain                      entities, limits and errors
    internal/infrastructure/config       environment settings
    internal/infrastructure/http         router, handlers and middleware
    internal/infrastructure/persistence  MySQL connection pool and repository
    internal/infrastructure/runner       local and Docker runners
    internal/platform                    logger, metrics and request ID helpers
    deploy                               deployment Compose, Caddy and migrations
    docs                                 deployment, architecture and runbook docs
    infra/terraform                      libvirt VM, network, storage and cloud-init
    infra/ansible                        VM configuration, runner and cloudflared
    migrations                           database schema
    prometheus                           Prometheus config and alert rules
    grafana                              Grafana datasource and dashboard
    Dockerfile                           multi-stage API image
    docker-compose.yml                   local API, MySQL, Prometheus and Grafana

Checks

    make fmt-check
    make vet
    make test
    make build
    make lint

CI runs format, vet, tests, build, lint, MySQL integration tests, Docker
integration tests, gosec, govulncheck and Trivy on every pull request. The
Release workflow publishes the API image to GHCR on v* tags. The Deploy workflow
deploys the image to the local VM on v* tags or manual runs.

Security

The local runner applies timeout, CPU, memory, file size and open file limits
and truncates output. It is not a sandbox for untrusted users. Use RUNNER=docker
for isolated containers with no network, read-only root filesystem, dropped
capabilities and no-new-privileges.

Limitations

Rate limiting, concurrency limits and metrics are per instance and in memory.
Execution history stores metadata only, never code or output.
Prometheus and Grafana are local only.
The Cloudflare Quick Tunnel is temporary. Its URL changes after a tunnel or VM
restart and it has no uptime guarantee.
The deployment is a local demo setup, not a production platform.

Status

Latest release v1.3.0.
