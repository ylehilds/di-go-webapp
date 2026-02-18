# Webserver template

This is a minimal, framework-free starter for a Go HTTP service.

> [!IMPORTANT]
> This template is built on an [experimental package](https://github.com/byu-oit/golib/tree/main/runtime/experimental/appkit) and should *not* be used as-is in production. It’s meant to help you explore the approach and provide feedback as we shape the package into a stable release. If you like it, please give it a star!

## How to use
1. Click **Use this template** on GitHub to create your new repo.
1. Update `go.mod` with your module path.
1. Copy the `.env.example` to `.env` and fill in your environment variables.
1. Modify the wire.go to set up your dependencies.
1. Update the title and description on this readme. Then, remove this "How to use" section.

## Run locally

```bash
envault -dotenv .env.example -- go run ./cmd/server
```

If you are not using `envault`, load your env vars and run:

```bash
go run ./cmd/server
```

To restart on file changes with Task:

```bash
task dev
```

The server listens on `localhost:8080` by default. You can override the address with:

```bash
export APPKIT_HOST=0.0.0.0
export PORT=8080
```

Graceful shutdown timeout defaults to 10s. Override it with:

```bash
export APPKIT_SHUTDOWN_TIMEOUT=15s
```

Health endpoints:
- `/livez` (liveness) on the probe server
- `/readyz` (readiness) on the probe server

Probe server defaults to `localhost:8081` and is configured with:

```bash
export APPKIT_INTERNAL_HOST=127.0.0.1
export APPKIT_INTERNAL_PORT=8081
export APPKIT_INTERNAL_SHUTDOWN_TIMEOUT=10s
```

Logging uses `runtime/slogx`. Set `SLOGX_PROFILE=DEBUG` for developer-friendly output.

## Notes
- `internal/app/wire.go` is the composition root. Keep all construction there.
- `cmd/server/main.go` stays tiny and just calls `app.Build`.
