# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.3.0] - 2026-12-26

### Added
- Terraform libvirt configuration for local VM with network, storage pool, Debian cloud image, 30 GB disk, cloud-init, SSH and static IP
- Ansible playbook to install Docker and Compose, create deploy user, stage app files and configure UFW
- Deployment Docker Compose stack with Caddy reverse proxy and loopback-only ports
- Self-hosted GitHub Actions runner setup for the VM
- Deploy workflow for manual runs and v* tags, restricted to main
- GHCR login, Docker Compose pull, stack restart and readiness check in the deploy workflow
- Idempotent MySQL migration runner tracked in schema_migrations
- Cloudflare Quick Tunnel systemd service pointing to Caddy
- Deployment guide with public URL and Quick Tunnel limitations

### Changed
- Deployment Compose uses the latest image by default and waits for API healthchecks
- Ansible playbook requires an explicit API key before deployment

## [1.2.0] - 2026-12-23

### Added
- Release workflow that publishes the API image to GHCR on v* tags with SemVer tags and digest
- Dependabot updates for Go modules, GitHub Actions and Dockerfiles
- CI security job with gosec and govulncheck
- CI Docker image build and Trivy scan
- CI Docker Compose smoke test for health, ready, metrics and execution endpoints
- CI coverage summary and coverage artifact

### Changed
- Go version updated to 1.27.5
- golang.org/x/net, golang.org/x/crypto and quic-go updated to patched versions
- Docker image upgrades base OS packages during build

### Security
- Renamed API key header constant to avoid gosec G101 false positive
- Added targeted nosec directives for intentional subprocess execution and container-readable permissions
- Cleared govulncheck findings for the Go toolchain and dependencies

## [1.1.0] - 2026-12-22

### Added
- Prometheus metrics endpoint at GET /metrics protected with X-API-Key
- HTTP, execution, timeout, truncation, runner error, persistence error, rate limit and concurrency metrics
- Prometheus service with scrape config and alert rules for API down, 5xx rate and timeout rate
- Grafana service with provisioned Prometheus datasource and SandboxRunner API dashboard
- GRAFANA_ADMIN_PASSWORD in .env.example

### Changed
- Docker Compose now starts MySQL, API, Prometheus and Grafana
- Swagger version updated to 1.1.0

## [1.0.0] - 2026-12-20

### Added
- Multi-stage Dockerfile with a non-root user and a warm Go build cache
- API service in docker-compose.yml connected to MySQL readiness
- CHANGELOG.md and release documentation

### Changed
- HTTP server now sets read, write, idle and header timeouts
- API key validation uses constant-time comparison
- Swagger version updated to 1.0.0

### Fixed
- LocalRunner now passes the configured GOCACHE to Go snippets

### Security
- Request header size limited to 64 KB
- Documented the Docker Compose runner choice and its limitations

## [0.3.0] - 2026-12-19

### Added
- DockerRunner with network, memory, CPU and PID limits
- Go warm cache image for sandboxed Go snippets
- API key authentication with X-API-Key
- Per-key rate limit and execution concurrency limit
- Execution metadata persistence in MySQL
- GET /api/v1/executions/:id history endpoint
- Runner security tests for timeout, orphan cleanup, fork bomb, memory bomb and output flood

### Changed
- Default timeout raised to 5000 ms
- LocalRunner runs snippets with a minimal environment

### Fixed
- LocalRunner cleans leftover processes and handles orphan children holding pipes open

### Security
- Docker containers run as nobody with read-only rootfs, tmpfs, dropped capabilities and no-new-privileges

## [0.2.0] - 2026-12-15

### Added
- Domain entities for languages, limits, requests, results and executions
- ExecuteSnippet use case with validation, timeout/memory clamping and output truncation
- LocalRunner with timeout, process-group kill and resource limits
- CPU time and max RSS metrics
- POST /api/v1/executions and GET /api/v1/languages endpoints
- Swagger documentation

## [0.1.0] - 2026-12-08

### Added
- Go project skeleton with configuration and structured logging
- Gin router with GET /health
- MySQL connection pool, execution migration and GET /ready
- Docker Compose for MySQL
- Makefile, golangci-lint and GitHub Actions CI

[Unreleased]: https://github.com/VizcardoFabrizzio/sandbox-runner-api/compare/v1.3.0...HEAD
[1.3.0]: https://github.com/VizcardoFabrizzio/sandbox-runner-api/compare/v1.2.0...v1.3.0
[1.2.0]: https://github.com/VizcardoFabrizzio/sandbox-runner-api/compare/v1.1.0...v1.2.0
[1.1.0]: https://github.com/VizcardoFabrizzio/sandbox-runner-api/compare/v1.0.0...v1.1.0
[1.0.0]: https://github.com/VizcardoFabrizzio/sandbox-runner-api/compare/v0.3.0...v1.0.0
[0.3.0]: https://github.com/VizcardoFabrizzio/sandbox-runner-api/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/VizcardoFabrizzio/sandbox-runner-api/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/VizcardoFabrizzio/sandbox-runner-api/releases/tag/v0.1.0
