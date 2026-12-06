# sandbox-runner-api

Backend that runs small code snippets with time and resource limits.

## Stack

- Go 1.27
- Gin
- MySQL 8.4 (next step)
- Docker

## Run

```bash
go run ./cmd/api
```

The server listens on port `8080` by default. Set `HTTP_PORT` to change it.

## Endpoints

| Method | Path | Response |
|---|---|---|
| `GET` | `/health` | `{"status":"ok"}` |

## Status

Work in progress. The project is built day by day.
