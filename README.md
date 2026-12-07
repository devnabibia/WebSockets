# Realtime WebSocket Chat

A small real-time broadcast chat built with Go, Gorilla WebSocket and a responsive browser client. The project is intentionally kept lightweight: one Go service, no database, no frontend build step.

## Features

- Concurrent WebSocket clients with a single hub managing registration and broadcasts.
- One reader and one writer per connection, avoiding concurrent WebSocket writes.
- Bounded message and client queues to limit memory use under load.
- Ping/pong heartbeats, read/write deadlines and slow-client handling.
- Same-origin checks by default; explicit trusted origins via `ALLOWED_ORIGINS`.
- Health endpoint at `/health`.
- Graceful shutdown on SIGINT/SIGTERM.
- Responsive UI, reconnect with backoff, safe text rendering (no HTML injection).

## Requirements

- Go 1.23 or newer.

## Run locally

```bash
go mod tidy
go test ./...
go run .
```

Open http://localhost:8080. The WebSocket endpoint is `/ws`; health check is `/health`.

## Configuration

| Variable | Default | Description |
| --- | --- | --- |
| `PORT` | `8080` | HTTP listening port (platforms commonly inject this). |
| `ALLOWED_ORIGINS` | empty | Comma-separated exact origins allowed to connect cross-origin, e.g. `https://chat.example.com,https://www.example.com`. Same-origin browser requests are allowed automatically. |

Do not use a wildcard origin in production. When serving the UI and API from separate domains, set `ALLOWED_ORIGINS` to the exact frontend origin(s).

## Deploy

Deploy the repository as a Go web service on a platform such as Render or Railway. Use the repository root as the service root, build command `go build -o app .`, start command `./app`, and health check path `/health`. Ensure the platform exposes the injected `PORT` variable. Configure `ALLOWED_ORIGINS` only when the browser client is hosted on a different origin.

## Project layout

- `main.go` — HTTP server, WebSocket hub, connection pumps and lifecycle.
- `web/` — static browser client.
- `main_test.go` — basic HTTP and origin-policy tests.

## Scope

Messages are broadcast to all currently connected clients and are not persisted. This is a learning/demo chat service, not a private messaging system. Add authentication, authorization, persistence, rate limiting and operational monitoring before using it for sensitive or high-traffic production workloads.
