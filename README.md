# agent-ws

`agent-ws` is a multi-project workspace orchestrator with a Go CLI and daemon (`ws`), a pre-task universal-repo library checker ([`ws-libcheck`](docs/agent/ws-libcheck.md)), and an embedded React/TypeScript web dashboard.

> **Current Status (Phase 0 Scaffold):** `ws` currently ships as a buildable CLI stub (`--help` / `--version`). `ui.DistFS` embeds `ui/dist/` (verified by tests), but nothing serves it yet. The live HTTP/SSE daemon, a listener behind the Vite proxy target on port `20000`, and the mounted embedded dashboard land in Phase 1 (Stages 1.3 and 1.5).

## Prerequisites

- **Go `1.27.5`** (`go version`)
- **`golangci-lint` `v2.16.0`** (`golangci-lint --version`)
- **Docker** (`docker version`) — required for all web UI builds, linting, formatting, and tests

You do **not** need Node.js, pnpm, or Playwright installed on your host machine. All UI commands run inside the `agent-ws-ui:dev` Docker image built automatically from `docker/ui.Dockerfile` under your host user UID/GID.

For detailed first-time workstation setup, shared cache configuration, and troubleshooting, see [`docs/dev/setup.md`](docs/dev/setup.md).

## Quick Start

Run all commands from the repository root:

```bash
# Build the web dashboard and both pure-Go binaries (build/ws, build/ws-libcheck)
./scripts/build.sh

# Run all linters and type checks (UI + Go)
./scripts/lint.sh

# Run all unit and integration tests (Go race-enabled + UI Vitest)
./scripts/test.sh

# Run end-to-end smoke checks (CLI binaries, embedded UI bundle, Playwright Chromium)
./scripts/test_e2e.sh
```

Verify the compiled binaries:

```bash
./build/ws --version
./build/ws --help
./build/ws-libcheck --version
./build/ws-libcheck --help
```

## Local Development Servers & Ports

`agent-ws` uses two loopback ports reserved via `scripts/portmap.sh`:

| Service | Portmap App | Bind Address | Command |
|---|---|---|---|
| Go daemon / CLI dev entrypoint | `agent-ws-daemon` | `127.0.0.1:20000` | `./scripts/dev_go.sh` |
| Vite web dashboard dev server | `agent-ws-dev-ui` | `127.0.0.1:20001` | `./scripts/dev_ui.sh` |

The Vite dev server (`http://127.0.0.1:20001`) proxies `/p` (including WebSockets) and `/health` to the daemon on port `20000`. On Linux the dev container uses host networking and targets `http://127.0.0.1:20000`, so the daemon stays loopback-only; elsewhere (Docker Desktop) it targets `http://host.docker.internal:20000`. Until the Phase 1 daemon exists, proxied requests fail because nothing listens on `20000`, and `./scripts/dev_go.sh` runs the CLI stub, exits, and releases its claim. Both dev scripts claim their port on startup and release it automatically on exit (`Ctrl-C` / `SIGTERM`).

## Canonical Commands

| Command | Purpose |
|---|---|
| `./scripts/build.sh` | Build UI (`ui/dist/`) and Go binaries (`build/ws`, `build/ws-libcheck`) |
| `./scripts/build_ui.sh` | Build production UI assets inside `agent-ws-ui:dev` |
| `./scripts/build_go.sh` | Build static pure-Go (`CGO_ENABLED=0`) binaries into `build/` |
| `./scripts/lint.sh` | Run UI and Go linters |
| `./scripts/lint_ui.sh` | Run Biome and `tsc --noEmit` inside `agent-ws-ui:dev` |
| `./scripts/lint_go.sh` | Run `gofmt` check, `go vet ./...`, and `golangci-lint run ./...` |
| `./scripts/format_go.sh` | Format Go source files with `gofmt -w` |
| `./scripts/format_ui.sh` | Format UI files with Biome inside `agent-ws-ui:dev` |
| `./scripts/test.sh` | Run Go and UI test suites |
| `./scripts/test_go.sh` | Run `CGO_ENABLED=1 go test -race -timeout 60s ./...` |
| `./scripts/test_ui.sh` | Run Vitest unit tests inside `agent-ws-ui:dev` |
| `./scripts/test_e2e.sh` | Run end-to-end smoke checks (binaries, `ui.DistFS`, Playwright Chromium) |
| `./scripts/dev_go.sh` | Claim port `20000` and run `./cmd/ws` locally |
| `./scripts/dev_ui.sh` | Claim port `20001` and start Vite dev server in Docker |
| `./scripts/portmap.sh` | Inspect, check, claim, or release local development ports |

## Repository Layout

- `cmd/ws/` — `ws` CLI and daemon entrypoint
- `cmd/ws-libcheck/` — `ws-libcheck` pre-task universal-repo library checker ([guide](docs/agent/ws-libcheck.md))
- `internal/userapi/` — public Go application facade and internal implementation packages
- `ui/` — React + TypeScript + Tailwind CSS web dashboard and Go `embed.FS` package (`ui/embed.go`)
- `docker/ui.Dockerfile` — reproducible Node 24 + pnpm 12 + Playwright Chromium dev image
- `scripts/` — canonical build, lint, format, test, dev, and portmap wrappers
- `tests/` — Go integration tests and verification checklists
- `docs/` — developer setup and project documentation
