## Sandbox Runner

Backend that runs small code snippets with time and resource limits.

Stack

-Go 1.27
-Gin
-MySQL 8.4
-Docker

Run

    go run ./cmd/api

The server listens on port 8080 by default. Set HTTP_PORT to change it.

Test

    go test ./...

Endpoints

GET /health

Returns 200 with:

    {"status":"ok"}

Status

Work in progress.
