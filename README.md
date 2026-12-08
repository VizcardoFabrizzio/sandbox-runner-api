<p align="center">
  <a href="https://gin-gonic.com" target="_blank">
    <img src="https://raw.githubusercontent.com/gin-gonic/logo/master/color.png" width="160" alt="Gin Logo">
  </a>
</p>

# Sandbox Runner

Backend that runs small code snippets with time and resource limits. *(Work in progress)*

**Stack:** Go 1.27, Gin, MySQL 8.4, Docker

## Run

```bash
go run ./cmd/api
```

The server listens on port `8080` by default. Set `HTTP_PORT` to change it.

## Test

```bash
go test ./...
```

## Endpoints

### `GET /health`
Returns `200` with:

```json
{"status":"ok"}
```

### `GET /ready`
Returns `200` when MySQL is ready:

```json
{"status":"ok","checks":{"database":"ok"}}
```
