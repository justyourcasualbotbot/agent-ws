# agent-ws — Services & Resources Register

**Status:** seeded at spec selection — update as allocations are finalized.
**Scope:** single source of truth for services, network bindings, and local/host resource allocations for `agent-ws` (`ws` daemon/CLI/hub + companion compiled agent tools).
**Port manager:** `portmap` (`justyourcasualbotbot/ops-toolkit`) — mandatory for all host/Docker-published/tunnel TCP ports; wrapper at `scripts/portmap.sh` (never vendored).
**Secrets rule:** never record passwords, API keys, or tokens here — name the env var or secret key only (e.g., bearer token env var for optional non-loopback binds).

## 1. Services

| Service | Kind | Runtime / Host | Purpose | Depends on | Status |
|---|---|---|---|---|---|
| `ws-daemon` | HTTP + SSE daemon + embedded static web UI | Host native Go binary (`ws daemon`, `systemd --user` or CLI auto-start; optional Docker host wrapper for server-side hosting) | Multi-project agent dashboard hub (`/p/<slug>/`, `/p/<slug>/api/...`, `/p/<slug>/events`, `/p/<slug>/prototypes/...`, `/health`) | Local filesystem (`~/.config/ws/registry.json`, `.agent-ws/`) | planned |
| `ws-dev-ui` | Dev server (build/dev-time only) | Docker frontend container (`ui/`, Vite + React + TypeScript) | Hot-reload dashboard UI development proxying API/SSE to `ws-daemon` | `ws-daemon` | planned |

*Non-listening CLI tools in this repository:*
- `ws` (CLI subcommands communicating with `ws-daemon` over loopback HTTP, with `<50 ms` direct flat-file fallback via `flock` when offline)
- `ws-libcheck` *(or `ws` subcommand — exact CLI packaging finalized in `docs/project_understanding.md`)*: compiled Go pre-task universal-repo checker querying `$WS_ROOT` and live GitHub orgs (`ws-base-libs`, `ws-workspaces`, `ws-sandboxes`).

## 2. Network, IPs & Ports

| Service / Container | Portmap `--app` | Host / IP / Subnet | Host Port | Container / Bind Port | Protocol | Exposure | Notes |
|---|---|---|---|---|---|---|---|
| `ws-daemon` | `agent-ws-daemon` | `127.0.0.1` | `20000` | `20000` | TCP | localhost | Reserved via `portmap claim --persistent --port auto`; default bind `127.0.0.1` (non-loopback bind refuses startup unless `WS_AUTH_TOKEN` is set); `WS_BASE_URL` overrides generated chat deep links; SSH tunnel: `ssh -L 20000:127.0.0.1:20000 <user>@<host>` |
| `ws-dev-ui` | `agent-ws-dev-ui` | `127.0.0.1` | `20001` | `20001` | TCP | localhost | Reserved via `portmap claim --persistent --port auto`; Dockerized Vite dev server publishing `127.0.0.1:20001:20001` (`--host 0.0.0.0 --port 20001 --strictPort`) and proxying `/p` + `/health` to host `ws-daemon` via `host.docker.internal:20000` (`--add-host=host.docker.internal:host-gateway`); SSH tunnel: `ssh -L 20001:127.0.0.1:20001 <user>@<host>` |

### Portmap integration contract (required in `project_understanding.md` / `project_plan.md`)

- **Wrapper:** `scripts/portmap.sh` installed via `~/.ops-toolkit/portmap/install.sh --into-project` (never vendored).
- **Lifecycle:** static ports reserved at planning (`claim --persistent --port auto`) · runtime `./scripts/portmap.sh claim --app <app> --port <N> --pid $$ --no-prompt` before socket bind or container start promotes `reserved → active` preserving `persistent=true` · refuse on collision (exit `1`/`2`) · warn loudly on missing tool (exit `3`) · `./scripts/portmap.sh release --app <app>` on every clean/error exit path (reverts persistent ports to `reserved`; frees ephemeral ports) · `release --unreserve` only when permanently retiring/moving a port · isolate automated tests with `$PORTMAP_HOME` pointed at a temporary directory (`mktemp -d`).

## 3. MCU Peripherals & Pinout

MCU / hardware resources: none.

## 4. Storage, Filesystem & Host Resources

| Category | Resource / Path | Assigned To | Scope | Notes |
|---|---|---|---|---|
| Global project registry | `$XDG_CONFIG_HOME/ws/registry.json` (default `~/.config/ws/registry.json`) | `ws-daemon` & `ws` CLI | per-user host | Maps canonical Git/project roots to collision-free project slugs |
| Per-project workspace state | `<target-project>/.agent-ws/` *(overridable via `--dir` / `WS_DIR`)* | `ws` CLI & `ws-daemon` | per target repo | Diffable flat files (`plan.md`, `events.jsonl`, `feedback.jsonl`, `cursors.json`, `vars.json`, `decisions.json`, `refs/`, `flows/`, `studio/`, `prototypes/`, `contracts/`); excluded from production builds and `.gitignore` |
| Shared Go module cache | `$WS_ROOT/ws-cache/go/mod` (`GOMODCACHE`) | Go build/test toolchain | host + build containers | Shared machine cache per `base_tech_spec.md` §3, §8 and `go_tech_spec.md` §10 |
| Shared pnpm store cache | `$WS_ROOT/ws-cache/pnpm` (`PNPM_STORE_DIR`) | Frontend Docker container (`ui/`) | host cache mounted into container | Shared machine cache per `base_tech_spec.md` §3, §8 and `typescript_tech_spec.md` §10 |
| User service unit | `~/.config/systemd/user/ws.service` *(Phase 4 packaging)* | `ws-daemon` | Linux user session | Primary local runtime (`systemd --user` + CLI auto-start); optional minimal server-hosting `Dockerfile` for containerized server deployment |
| Env var inputs | `T3CODE_THREAD_ID`, `WS_AGENT_ID`, `WS_DIR`, `WS_BASE_URL`, `WS_AUTH_TOKEN` | `ws` CLI & `ws-daemon` | process env | Verified `T3CODE_THREAD_ID` present on host; `WS_AUTH_TOKEN` required when `--host` is non-loopback (never logged or stored on disk) |

## 5. Open Allocations (`TBD`)

| Item | What is undecided | Settled in |
|---|---|---|
| Optional LAN/Tailscale HTTPS reverse proxy | None reserved now (loopback `127.0.0.1:20000` + optional `WS_AUTH_TOKEN` suffices); add a `portmap` entry only if a dedicated TLS proxy is later introduced | Future phase if needed |

## Conflict Check (Seeded 2026-12-17)

- Verified against `portmap list`: `20000` (`agent-ws-daemon`) and `20001` (`agent-ws-dev-ui`) have zero collisions with existing claims (`20600`, `20610`, `20643`, `20700`, `20710`).
- Zero credentials, tokens, or private keys recorded.
