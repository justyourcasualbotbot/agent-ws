# Developer Setup Guide

This guide walks through setting up a local workstation to build, lint, test, and run `agent-ws` from a fresh clone.

> **Current Status (Phase 0 Scaffold):** `ws` currently ships as a buildable CLI stub (`--help` / `--version`). `ui.DistFS` embeds `ui/dist/` (verified by tests), but nothing serves it yet. The live HTTP/SSE daemon, a listener behind the Vite proxy target on port `20000`, and the mounted embedded dashboard land in Phase 1 (Stages 1.3 and 1.5).

## 1. Prerequisites

Install and verify these tools on your host machine:

1. **Go `1.27.5`**
   ```bash
   go version
   # Expected: go version go1.27.5 ...
   ```
   Ensure `$HOME/.local/bin` (or your Go installation's `bin/` directory) is on your `PATH`.

2. **`golangci-lint` `v2.16.0`**
   ```bash
   golangci-lint --version
   # Expected: golangci-lint has version 2.16.0 ...
   ```

3. **Docker Engine** (accessible without `sudo`)
   ```bash
   docker version
   ```
   You do **not** need Node.js, pnpm, or Playwright installed on the host. All UI tasks execute inside the `agent-ws-ui:dev` Docker container built from `docker/ui.Dockerfile`.

4. **`portmap` (optional)**
   `scripts/portmap.sh` integrates with a host-installed `portmap` registry to prevent port collisions across local projects. If `portmap` is not installed, `scripts/portmap.sh` prints a warning to stderr and exits `3`; local dev scripts still start normally.

## 2. Shared Dependency Caches

All canonical scripts reuse per-user dependency caches so rebuilds stay fast across checkouts:

| Cache | Default Host Location | Override Variable |
|---|---|---|
| Go module cache | `${WS_ROOT:-$HOME/ws}/ws-cache/go/mod` | `GOMODCACHE` or `WS_ROOT` |
| pnpm content-addressable store | `${WS_ROOT:-$HOME/ws}/ws-cache/pnpm` | `PNPM_STORE_DIR` or `WS_ROOT` |

The scripts create these directories automatically on first run before starting Docker, so files in both your checkout and cache directories remain owned by your host user (`--user "$(id -u):$(id -g)"`).

## 3. First Build, Lint, and Test

Run all commands from the repository root:

```bash
# 1. Build UI assets (ui/dist/) and Go binaries (build/ws, build/ws-libcheck).
#    First run builds the agent-ws-ui:dev Docker image and installs ui/node_modules.
./scripts/build.sh

# 2. Run all linters and type checks (Biome, tsc, gofmt, go vet, golangci-lint).
./scripts/lint.sh

# 3. Run Go race-enabled tests and UI Vitest unit tests.
./scripts/test.sh

# 4. Run end-to-end smoke verification (binaries, embedded UI assets, Playwright Chromium).
./scripts/test_e2e.sh
```

To auto-format source files before committing:

```bash
./scripts/format_go.sh
./scripts/format_ui.sh
```

Note: Go commands (`./scripts/build_go.sh`, `./scripts/lint_go.sh`, `./scripts/test_go.sh`) depend on `ui/dist/` because `ui/embed.go` embeds `ui/dist/` via `//go:embed all:dist`. If `ui/dist/index.html` is missing (for example on a fresh clone), those scripts automatically run `./scripts/build_ui.sh` first.

## 4. Running Local Dev Services

`agent-ws` uses two dedicated loopback ports:

| Portmap App | Address | Purpose |
|---|---|---|
| `agent-ws-daemon` | `127.0.0.1:20000` | Go daemon HTTP API, SSE stream, and embedded web UI |
| `agent-ws-dev-ui` | `127.0.0.1:20001` | Vite TypeScript dev server (proxies `/p` and `/health` to port `20000`) |

Today only the UI dev server is long-running. `./scripts/dev_go.sh` builds and runs the `ws` CLI stub (into `build/ws-dev`), which prints its output and exits, releasing the `20000` claim. Once the Phase 1 daemon lands, the same command will keep serving on `127.0.0.1:20000`.

```bash
# Terminal 1 — CLI dev runner (claims 127.0.0.1:20000 while running; exits today)
./scripts/dev_go.sh

# Terminal 2 — Vite UI dev server in Docker (claims 127.0.0.1:20001)
./scripts/dev_ui.sh
```

Open `http://127.0.0.1:20001` in your browser while `./scripts/dev_ui.sh` is running. Pressing `Ctrl-C` stops the server and releases the `portmap` claim cleanly.

How the dev container reaches the daemon depends on the host:

- **Linux:** the container runs with `--network host`. Vite binds `127.0.0.1:20001` and proxies to `http://127.0.0.1:20000`, so the daemon never needs to listen off loopback.
- **macOS / Docker Desktop:** the port is published on `127.0.0.1:20001` and the proxy targets `http://host.docker.internal:20000`.

Set `AGENT_WS_DAEMON_URL` to point the proxy elsewhere. Until the Phase 1 daemon exists, `/p` and `/health` requests return a proxy error.

### Checking Port Reservations

```bash
./scripts/portmap.sh list
./scripts/portmap.sh check --port 20000
./scripts/portmap.sh check --port 20001
```

You can override default ports if needed with `AGENT_WS_DAEMON_PORT` and `AGENT_WS_UI_PORT`.

## 5. Troubleshooting

- **Docker image out of date after `docker/ui.Dockerfile` changes**
  Rebuild the image explicitly:
  ```bash
  docker build -f docker/ui.Dockerfile -t agent-ws-ui:dev .
  ```

- **Port collision on startup (`portmap` exits `1`)**
  Inspect active claims and reap stale PIDs:
  ```bash
  ./scripts/portmap.sh list
  ./scripts/portmap.sh doctor
  ```

- **`go` or `golangci-lint` not found in a non-login shell**
  Add `$HOME/.local/bin` to your shell profile (`export PATH="$HOME/.local/bin:$PATH"`). The Go scripts also check `$HOME/.local/bin` automatically when present.

- **Rehydrating `ui/node_modules`**
  Every UI script (`./scripts/build_ui.sh`, `./scripts/lint_ui.sh`, `./scripts/test_ui.sh`, `./scripts/format_ui.sh`, `./scripts/dev_ui.sh`) runs `pnpm install --frozen-lockfile` inside `agent-ws-ui:dev` using the shared pnpm store before its task, so lockfile changes and a removed `ui/node_modules` are synced automatically.
