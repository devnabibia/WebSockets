# Realtime WebSocket Chat

A lightweight real-time public chat room built with Go, Gorilla WebSocket and a responsive browser client.

## Live application

- **Open the chat:** https://websockets-chat-o900.onrender.com
- **Health check:** https://websockets-chat-o900.onrender.com/health
- **Source code:** https://github.com/devnabibia/WebSockets
- **Deployment:** Render · Frankfurt region · automatic deploys from `main`

## Features

- Guest display names with basic input cleanup and length limits.
- Live public room with connected-user count.
- Recent message history (up to 50 messages) for users who join while the service is running.
- Real-time message delivery with server timestamps and sender labels.
- Per-connection message rate limiting and maximum message size.
- Concurrent WebSocket clients managed by a single hub.
- One reader and one writer goroutine per connection.
- Bounded message and client queues, ping/pong heartbeats and read/write deadlines.
- Same-origin checks by default; cross-origin access must be explicitly listed in `ALLOWED_ORIGINS`.
- Health endpoint at `/health`, graceful shutdown and CI checks.
- Responsive browser UI, reconnect with backoff and safe text rendering.

## Run locally

Requirements: Go 1.23.5 or newer.

```bash
go mod tidy
go test -race ./...
go run .
```

Open http://localhost:8080. The WebSocket endpoint is `/ws`; the health endpoint is `/health`.

## Configuration

| Variable | Default | Description |
| --- | --- | --- |
| `PORT` | `8080` | HTTP listening port. Hosting platforms commonly inject this. |
| `ALLOWED_ORIGINS` | empty | Comma-separated exact origins allowed to connect cross-origin, e.g. `https://chat.example.com`. Same-origin browser requests are allowed automatically. |

Do not use a wildcard origin in production. When hosting the UI and API on separate domains, list only the exact trusted frontend origins.

## Deploy on Render

The production service is connected to this repository's `main` branch with automatic deployments enabled.

For a new Render service, use:
- Runtime: Go
- Root directory: repository root
- Build command: `go build -o app .`
- Start command: `./app`
- Health check path: `/health`
- Region: Frankfurt (or the region closest to your users)

## Project layout

- `main.go` — HTTP server, WebSocket hub, connection pumps, message history and lifecycle.
- `web/` — static browser client and styles.
- `main_test.go` — health, origin-policy and display-name tests.
- `.github/workflows/go.yml` — formatting, race tests and build checks.

## Important product limitations

This is a **public community room**, not private messaging. Anyone who opens the live URL can join and post under a display name; names are not verified accounts. The latest 50 messages are held in server memory only and are lost when the service restarts or redeploys. The free Render service may also sleep when idle.

Do not share passwords, financial details, personal records or other sensitive information here. Before using this for private or business-critical communication, add verified authentication, moderation/reporting, durable database storage, abuse monitoring and a privacy policy.
