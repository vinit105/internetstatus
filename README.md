# InternetStatus

InternetStatus is a stateless Internet reachability service written in Go 1.24. It exposes a small HTTP API, health checks, Prometheus metrics, and a WebSocket ping/pong endpoint.

## What It Does

The service is designed to answer one question quickly: is the network path up?

It provides:

- a fast HTTP ping endpoint
- live and ready health checks
- Prometheus metrics
- a WebSocket `PING`/`PONG` check
- graceful shutdown on signal

## Run Locally

Start the service from the real entrypoint:

```bash
go run ./cmd/server
```

Or use the provided Makefile target:

```bash
make run
```

By default the server listens on `http://127.0.0.1:8080`.

## Test

Run the full test suite:

```bash
go test ./...
```

Or:

```bash
make test
```

## Endpoints

- `GET /` returns `200 OK` with `InternetStatus API`
- `GET /v1/ping` returns `204 No Content`
- `GET /health/live` returns JSON live status
- `GET /health/ready` returns JSON ready status
- `GET /version` returns the configured version as JSON
- `GET /metrics` exposes Prometheus metrics when enabled
- `GET /ws` accepts `PING` and responds with `PONG`

## Quick Checks

Use these commands after starting the server:

```bash
curl http://127.0.0.1:8080/
curl -i http://127.0.0.1:8080/v1/ping
curl http://127.0.0.1:8080/health/live
curl http://127.0.0.1:8080/health/ready
curl http://127.0.0.1:8080/version
```

Expected results:

- `/` returns `200` and `InternetStatus API`
- `/v1/ping` returns `204`
- `/health/live` and `/health/ready` return `200` with JSON
- `/version` returns JSON like `{"version":"dev"}`

## Configuration

The service reads configuration from environment variables.

Important defaults:

- `PORT=8080`
- `REGION=local`
- `LOG_LEVEL=info`
- `APP_VERSION=dev`
- `ENABLE_METRICS=true`
- `ENABLE_WS=true`

Other tunables include timeouts, rate limits, connection limits, and request size limits. See [internal/config/config.go](internal/config/config.go) for the full list.

Example:

```bash
PORT=8080 REGION=local APP_VERSION=dev go run ./cmd/server
```

## Docker

Build the image:

```bash
docker build -t internetstatus .
```

Run it:

```bash
docker run --rm -p 8080:8080 internetstatus
```

Or use Compose:

```bash
docker compose up --build
```

## WebSocket Check

Connect to `ws://127.0.0.1:8080/ws` and send the text message `PING`.

The server responds with `PONG`.

## Notes

- The executable entrypoint is [cmd/server/main.go](cmd/server/main.go).
- `internal/app/app.go` is a library package, so `go run internal/app/app.go` is not the correct way to launch the service.
