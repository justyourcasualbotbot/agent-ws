# Developer Setup Guide

This guide walks through setting up a local workstation to build, lint, test, and run `agent-ws` from a fresh clone.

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
| `agent-ws-dev-ui` | `127.0.0.1:20001` | Vite TypeScript dev server (proxies `/p` and `/health` to `http://host.docker.internal:20000`) |

Start the backend and UI dev servers in separate terminals:

```bash
# Terminal 1 — Go daemon/CLI dev runner (claims 127.0.0.1:20000)
./scripts/dev_go.sh

# Terminal 2 — Vite UI dev server in Docker (claims 127.0.0.1:20001)
./scripts/dev_ui.sh
```

Open `http://127.0.0.1:20001` in your browser while `./scripts/dev_ui.sh` is running. Pressing `Ctrl-C` stops the server and releases the `portmap` claim cleanly.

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
  If you remove `ui/node_modules`, any UI script (`./scripts/build_ui.sh`, `./scripts/lint_ui.sh`, `./scripts/test_ui.sh`, `./scripts/dev_ui.sh`) automatically runs `pnpm install --frozen-lockfile` inside `agent-ws-ui:dev` using the shared pnpm store.
