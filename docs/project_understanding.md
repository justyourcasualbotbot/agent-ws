# agent-ws — Project Understanding (Doc 2)

**Status:** Accepted (2026-12-18)
**Date:** 2026-12-18
**Project root:** `agent-ws` (all internal paths below are project-root-relative; shared machine caches/repos use `$WS_ROOT`)
**Governing spec set (Doc 1, staged in `docs/`):**
- `docs/base_tech_spec.md` (`1a`)
- `docs/go_tech_spec.md` (`1b`)
- `docs/typescript_tech_spec.md` (`1b`)
- `docs/system_architecture_spec.md` (`1c`)
- `docs/web_ui_tech_spec.md` (`1c` companion)
- Auxiliary records: `docs/spec_selection.md`, `docs/services.md`

---

## 1. Project Idea, Vision & Scope

`agent-ws` delivers two compiled, zero-runtime-dependency Go developer tools built to work alongside coding agents (including parallel threads and sub-agents running in T3 Code across Git worktrees) across all providers via standard shell commands:

1. **`ws` (`cmd/ws/`):** A lightweight, universal, local web-based dashboard, live debugger, pre-wiring design studio, and 3-tier (`native` / `dev` / `bake`) live variable/config host.
   - **Token-minimal by design:** Compiled CLI with terse plain-text stdout (no ANSI when non-TTY; optional `--json`), scoped reads, and delta-only syncs — no always-on MCP tool-schema overhead and no prompt-cache-busting state injections.
   - **Pre-wiring alignment & interactive UI builder:** Visual and architectural sandbox (flows, visual reference/prompt boards, zero-build UI kits, isolated sandboxed prototypes, an **Interactive Pre-Wiring UI Builder** where agents lay out components and the lead drags/drops, resizes, removes, swaps, edits component parts, adds components, and hits Reset or Commit to inform the agent, plus locked decisions/contracts) so UX and design lock *before* wiring production code.
   - **Chat-link workflow:** Agents post clickable deep links (`/p/<slug>/#/...`) in chat whenever human review, prompt-pack handoff, parameter tuning, or sub-agent sign-off is needed.
   - **Zero production footprint:** Workspace state lives in `<target-project>/.agent-ws/` (overridable via `--dir` / `WS_DIR`), excluded from production builds and `.gitignore`.
   - **Division of labor with T3 Code:** Does not rebuild threads, permissions, Git diffs, or PR workflows.
   - **Strict phased delivery:** Schemas are forward-compatible from Phase 1, but Phase 2–4 routes, stubs, or UI panels are **never** scaffolded during Phase 1.

2. **`ws-libcheck` (`cmd/ws-libcheck/`):** A standalone compiled Go pre-task universal-repo checker invoked at the start of build/library tasks to verify whether another project created a matching repository in `$WS_ROOT` or live GitHub orgs (`ws-base-libs`, `ws-workspaces`, `ws-sandboxes`) between planning and build. When a match exists, it directs the agent to review and extend upstream via an additive, backward-compatible PR (never deleting existing APIs unless explicitly instructed; flagging major issues) rather than rebuilding a duplicate.

---

## 2. Accepted Stack & Architecture Review Record

*(Ratified from `docs/spec_selection.md` per `base_tech_spec.md` §2 and `system_architecture_spec.md` §0.1; options considered and review notes are retained here as the single permitted `why` record.)*

| Layer | Accepted Choice | Options Considered | Review Notes / Overrides Recorded |
|---|---|---|---|
| **Backend & CLIs** | Active Go-supported release (latest two minors, pinned via `go` + `toolchain` in `go.mod`), `CGO_ENABLED=0` pure-Go release default, stdlib `net/http` `ServeMux` + SSE + `//go:embed`, `cobra`, `fsnotify`, `flock`; host-native Go toolchain (`GOMODCACHE=$WS_ROOT/ws-cache/go/mod`) | Go + `cobra` vs. Go + `kong` vs. Rust/Node; host Go vs. containerized Go | Zero external runtime services; host Go requires Phase 0 installation of active Go + `golangci-lint` v2 (`CGO_ENABLED=1` used explicitly for `go test -race`). |
| **Public Contract & Binaries** | Two binaries (`cmd/ws/`, `cmd/ws-libcheck/`) over closed `internal/userapi/` with nested `internal/userapi/internal/` + hand-maintained `internal/userapi/types.go` | Single binary (`ws libcheck`) vs. dual binary; `pkg/userapi/` + `go generate` vs. `internal/userapi/` | Dual binary keeps `ws-libcheck` usable in repos without `.agent-ws/`; nested `internal/userapi/internal/` gives full Go compiler isolation from `cmd/`; manual `types.go` is a non-deviation in Go (`go_tech_spec.md` §8.5). |
| **Dashboard UI (build-time only)** | Strict-ESM TypeScript 5.x + React + Vite + Tailwind CSS + Zustand (`lucide-react` + Markdown renderer in Phase 1; locally bundled `mermaid` in Phase 2), reusing `ws-error-typescript`; built inside Dockerized frontend container (`PNPM_STORE_DIR=$WS_ROOT/ws-cache/pnpm`) and embedded into `ws` via `//go:embed` | Host Node vs. Docker frontend container; React+Zustand vs. Svelte/Solid; TanStack vs. lean fetch+SSE | Docker keeps frontend/Playwright dependencies off the host while compiled `ui/dist/` runs 100% offline inside the single Go binary. |
| **UI Transport & Routing** | **SSE (`GET ./events`) + HTTP POST/GET (`./api/...`)** and **hash/tab routing (`#/feed`, `#/plan`, …) under `/p/<slug>/` with Vite `base: './'`** | `web_ui_tech_spec.md` defaults: WebSocket (D7) & path-based routing (D12) | **Explicit justified overrides of `web_ui_tech_spec.md` D7 & D12:** SSE stays zero-dep in Go stdlib; hash routing + relative `./` URLs survive reverse proxies, Tailscale, and T3 Code preview tunnels without rewrite rules. |
| **Bus & Offline CLI** | Lightweight in-process Go channel bus (`system_architecture_spec.md` §5) when running as daemon, plus one-shot in-process CLI execution (`<50 ms` direct flat-file fallback via `flock`) when `ws-daemon` is offline | Always-require daemon vs. offline direct flat-file mode | Core systems (`workspace`, `plan`, `sync`) run identically in daemon mode and one-shot offline CLI mode without spinning up `transport`. |
| **Server Hosting & Ports** | Host native `ws-daemon` binary (`systemd --user` + CLI auto-start, `127.0.0.1:20000`) + optional minimal server-hosting `Dockerfile`; `ws-dev-ui` Docker container (`127.0.0.1:20001:20001`, matching `portmap` port with `--strictPort`); `portmap --port auto` persistent reservations + mandatory `scripts/portmap.sh`; `WS_AUTH_TOKEN` mandatory for any non-loopback `--host` | Fixed port `7777` vs. `portmap --port auto`; always-Docker daemon vs. host binary + optional Dockerfile | Aligns with host `portmap` conventions (`20000..29999`) and loopback-first security. |
| **Go Base Error Lib** | Create and promote `github.com/ws-base-libs/ws-error-go` (`v0.1.0`, stdlib-only) in a standalone out-of-tree workshop during Stage 1.1 *(promoted `v0.1.0` @ `c790881`)* | Internal-only error package vs. promoted `ws-error-go` | Reused across future Go projects; verified absent from `ws-base-libs` (legacy `ws-error` is C++23). |

---

## 3. System Architecture & Decomposition

### 3.1 Understanding Funnel — Systems, Responsibilities & Data Contracts

All systems live under `internal/userapi/internal/systems/<name>/`, implement `system.System` (`Initialize`, `Start`, `Stop`, `Name`, `Version`, `Health`), and communicate exclusively through the in-process bus (events = lowercase dot-case past-tense; commands = imperative `PascalCase`). After startup, `internal/userapi/internal/app` orchestrates solely through the bus and aggregates `App.Status()` from bus-observed system health events (`go_tech_spec.md` §8.2).

| System | Phase Active | Owns | Commands Handled | Events Published | External / Shared Dependencies Wrapped |
|---|---|---|---|---|---|
| **`workspace`** | Phase 1 | Global `$XDG_CONFIG_HOME/ws/registry.json`, canonical Git worktree root resolution (`git rev-parse --path-format=absolute --git-common-dir`, fallback `$PWD`), `agent_id` resolution (`--agent` → `WS_AGENT_ID` → `T3CODE_THREAD_ID` → worktree/branch → `"main"`), `.agent-ws/` flat-file I/O with `flock` + atomic write-temp-rename, `fsnotify` watcher | `InitWorkspace`, `ResolveProject`, `LinkWorktree` | `workspace.initialized`, `workspace.disk_changed`, `workspace.error` | `fsnotify`, `flock` (POSIX/Go `syscall`/`golang.org/x/sys/unix`), Git CLI subprocess (read-only) |
| **`plan`** | Phase 1 (check/read), Phase 3 (inline comments) | `plan.md` parser/serializer, stable heading slugs & task IDs (`[T1.1]` / `<!-- id: ... -->`), section-scoped reads, checkbox mutations, inline comment anchors (Phase 3) | `ReadPlan`, `CheckPlanTask`, `AddPlanComment` *(P3)* | `plan.updated`, `plan.task_checked`, `plan.error` | None (stdlib only) |
| **`sync`** | Phase 1 (`status` + event feed), Phase 2–4 (brief/review/cursors/inbox/diagnostics) | Append-only `.agent-ws/events.jsonl` & `.agent-ws/feedback.jsonl` with monotonic `seq` IDs, per-`agent_id` cursors (`.agent-ws/cursors.json`), status updates; later phases add `ws sync` delta pull, decisions/non-goals/gates, reviews, briefs, file-collision & thrash detectors, steer queue, passive `ws hook` intake | `PostStatus`, `PullSync` *(P3)*, `AddReview` *(P4)*, `AddBrief` *(P2)*, `AddDecision` *(P3)*, `CheckGate` *(P3)*, `IngestHook` *(P4)* | `status.updated`, `feedback.appended`, `sync.cursor_advanced` *(P3)*, `review.requested` *(P4)*, `diagnostic.alert` *(P4)* | None (stdlib JSONL + `workspace` file primitives via shared types/storage seam) |
| **`transport`** | Phase 1 | Loopback-first stdlib `net/http` `ServeMux`, `/health` (with build version/hash for stale-daemon detection), `/p/<slug>/api/...`, `/p/<slug>/events` SSE hub (`Last-Event-ID` resume), embedded `ui/dist/` static serving, `WS_AUTH_TOKEN` non-loopback guard, `portmap` lifecycle integration | `StartServer`, `BroadcastSSE` | `transport.started`, `transport.client_connected`, `transport.error` | Go stdlib `net/http`, `embed` (`ui/dist/`), `scripts/portmap.sh` |
| **`studio`** | **Phase 2** *(documented only; zero Phase 1 code/routes)* | Visual ref board (`.agent-ws/refs/`), Mermaid flows (`.agent-ws/flows/*.mmd`), zero-build UI kit (`.agent-ws/studio/`), **Interactive Pre-Wiring UI Builder** (`.agent-ws/studio/layouts/<screen>.json` + `components.json` palette — agent-authored layouts editable live by the lead with Reset & Commit-to-agent), sandboxed prototype static serving (`.agent-ws/prototypes/<name>/` with strict CSP & iframe `sandbox` isolation) | `AddArtifact` *(P2)*, `LockDirection` *(P2)*, `SaveLayoutDraft` *(P2)*, `ResetLayout` *(P2)*, `CommitLayout` *(P2)* | `artifact.added` *(P2)*, `artifact.locked` *(P2)*, `layout.updated` *(P2)*, `layout.reset` *(P2)*, `layout.committed` *(P2)* | None (stdlib static `http.FS` with sandbox headers) |
| **`vars`** | **Phase 3** *(documented only; zero Phase 1 code/routes)* | 3-tier variable boundary (`native` via `ws config link` path-jailed inside project root; `dev` & `bake` in `.agent-ws/vars.json`), dirty/unbaked tracking, live `tokens.json` bridge, bake-to-source clearing | `DefineVar` *(P3)*, `UpdateVar` *(P3)*, `BakeVar` *(P3)*, `LinkConfig` *(P3)* | `var.defined` *(P3)*, `var.updated` *(P3)*, `var.baked` *(P3)* | None (stdlib only) |

*Companion standalone package for `cmd/ws-libcheck/` (`libcheck` domain package under `internal/userapi/internal/libcheck/`):* Runs in one-shot CLI mode (no daemon, no bus required — pure Go scanning `$WS_ROOT/{ws-libs,ws-workspaces,ws-sandboxes}` + `gh repo list` subprocesses).

### 3.2 Per-System Deployment Stage, Concurrency, Serialization & Bus Specifics

| System | Target Deployment Stage (`system_architecture_spec.md` §2.5) | Payload Serialization (`§5.8`) | Inbound Queue Depth (`§5.7`) | Overflow Policy | Priority | Concurrency Model |
|---|---|---|---|---|---|---|
| `workspace` | Stage 1 (in-process) | Stage 3+ JSON-safe (`snake_case`, RFC 3339 UTC) — persisted to disk & broadcast over SSE | 64 | Block with timeout (5s) → emit `workspace.error` (`degraded`) | High | Single-writer serialized mutations in daemon; `flock` + atomic temp-rename offline; debounced `fsnotify` goroutine (100ms coalesce) |
| `plan` | Stage 1 (in-process) | Stage 3+ JSON-safe | 64 | Block with timeout (5s) → emit `plan.error` | Normal | Serial inbound dispatch loop; atomic rewrite of `plan.md` under lock |
| `sync` | Stage 1 (in-process) | Stage 3+ JSON-safe (append-only `.jsonl`) | 256 | Drop-oldest non-critical telemetry if full (`Degraded` health); never drop human feedback/reviews (block with timeout) | Normal | Serial inbound dispatch loop assigning monotonic `seq` IDs |
| `transport` | Stage 1 (in-process host of Stage 4 HTTP/SSE boundary) | Stage 3+ JSON-safe across HTTP/SSE seam | 256 per SSE client | Drop-oldest slow SSE client + force client resync via snapshot (`Last-Event-ID` gap) | Normal | One goroutine per HTTP/SSE connection bounded by `r.Context()` + daemon shutdown `ctx` |
| `studio` *(P2)* | Stage 1 (in-process) | Stage 3+ JSON-safe | 64 | Block with timeout (5s) | Low | Read-only sandboxed file serving + lock-state metadata |
| `vars` *(P3)* | Stage 1 (in-process) | Stage 3+ JSON-safe | 64 | Block with timeout (5s) | Normal | Serial mutations under lock; path-jailed native config edits |

---

## 4. Data Contracts & Forward-Compatible Flat-File Schemas

Aligned with `go_tech_spec.md` §9, `typescript_tech_spec.md` §9, `system_architecture_spec.md` §5 & §11, and `web_ui_tech_spec.md` §5 & §11:
- **JSON field casing:** `snake_case` everywhere across flat files, HTTP APIs, and SSE envelopes.
- **Timestamps:** RFC 3339 / ISO-8601 UTC strings (`"2026-12-18T05:00:00Z"`).
- **Event names:** lowercase dot-case past-tense (`"status.updated"`, `"plan.task_checked"`).
- **Command names:** imperative `PascalCase` (`"PostStatus"`, `"CheckPlanTask"`).
- **Error codes & wire error payloads:** `PascalCase` error codes with 3-level `severity` (`"recoverable" | "degraded" | "fatal"`): `{ "code": "...", "severity": "...", "message": "...", "source": "..." }`.

### 4.1 Global Project Registry (`$XDG_CONFIG_HOME/ws/registry.json`)
```json
{
  "schema_version": 1,
  "projects": [
    {
      "slug": "agent-ws",
      "project_id": "agent-ws",
      "canonical_root": "<canonical-project-root>",
      "ws_dir": ".agent-ws",
      "created_at": "2026-12-18T05:00:00Z",
      "last_seen_at": "2026-12-18T05:10:00Z"
    }
  ]
}
```
*Slug collisions resolve deterministically (`<basename>`, `<basename>-2`, …).*

### 4.2 Per-Project Workspace Directory (`.agent-ws/`, overridable via `--dir` / `WS_DIR`)
- **Active in Phase 1:**
  - `plan.md` — Markdown plan with stable anchors: headings normalize to GitHub-style slugs (`#phase-1-core-spine`); checkable tasks carry explicit inline stable IDs (`- [ ] [T1.1] Build daemon` or `<!-- id: t1-1 -->`, falling back to normalized task-text slug when omitted). Line numbers are never used as anchors.
  - `events.jsonl` — Append-only status/activity/telemetry log.
  - `feedback.jsonl` — Append-only human review/comment/steer/decision log (schema established in Phase 1; populated from Phase 3 onward).
  - `cursors.json` — Per-`agent_id` monotonic read cursors: `{ "schema_version": 1, "cursors": { "<agent_id>": { "feedback_seq": 0, "event_seq": 0, "updated_at": "..." } } }`.
- **Reserved for Phases 2–4 (not created in Phase 1):** `refs/`, `flows/`, `studio/` (including `studio/components.json` component palette and `studio/layouts/<screen>.json` baseline + working layout files for the Interactive UI Builder), `prototypes/` (Phase 2); `decisions.json`, `vars.json`, `contracts/` (Phase 3).

### 4.3 Shared Append-Only JSONL Envelope (`events.jsonl` & `feedback.jsonl`)
```json
{
  "seq": 42,
  "ts": "2026-12-18T05:12:00Z",
  "project_id": "agent-ws",
  "agent_id": "30ede050-0f69-4e10-b2e9-2a09d5f7f904",
  "parent_agent": "",
  "task_id": "1.2.1",
  "target_agent": "*",
  "kind": "status.updated",
  "payload": { "message": "Scaffold complete", "state": "running" }
}
```
*Monotonic `seq` starts at 1 per file; `target_agent` defaults to `"*"` (broadcast) or names a specific `agent_id`; `ws sync` (Phase 3) reads only records with `seq > cursor[agent_id]` matching `"*"` or `agent_id`.*

### 4.4 Daemon Health & Stale-Daemon Detection (`GET /health`)
Returns `{ "status": "ok", "version": "<semver>", "build_hash": "<git-sha-or-content-hash>", "pid": 1234, "started_at": "<rfc3339>" }`. The `ws` CLI compares its own embedded `build_hash` against `/health` and warns (or cleanly restarts via `ws daemon restart`) when running against a stale daemon after rebuilds.

---

## 5. CLI Behavior Contracts

### 5.1 `ws` Global Flags & Output Contract
- **Global flags:** `--dir <path>` (overrides `WS_DIR` / `.agent-ws`), `--agent <id>` (overrides `WS_AGENT_ID` → `T3CODE_THREAD_ID` → worktree/branch → `"main"`), `--parent <id>`, `--task <id>`, `--json` (structured JSON output), `--host` / `--port` (daemon address override).
- **Stdout discipline:** Terse plain text by default (1–3 lines, zero ANSI escape codes when stdout is non-TTY); errors write one concise line with error code to stderr and exit non-zero (`1` general/runtime error, `2` usage/flag error).
- **Online vs. Offline (`<50 ms` fallback):** Mutating commands talk to `ws-daemon` over loopback HTTP when reachable (checking `/health` build hash); if offline, `ws init` / `ws status` / `ws plan` fall back directly to `.agent-ws/` flat files under `flock` + atomic write-temp-rename in `<50 ms`, unless auto-start is triggered (e.g. `ws url` or explicit `ws daemon start`).

### 5.2 Phase 1 `ws` Commands (Behavior Contracts)
| Command | Behavior Contract | Output / Side Effects |
|---|---|---|
| `ws daemon [start\|stop\|status\|restart]` | Claims `agent-ws-daemon` via `scripts/portmap.sh` (or `--port`), binds `127.0.0.1:20000` (refuses non-loopback unless `WS_AUTH_TOKEN` is set), starts `workspace`/`plan`/`sync`/`transport`, watches registered `.agent-ws/` dirs, releases `portmap` claim on clean/error exit. | Prints bound URL + PID (`ok: http://127.0.0.1:20000 (pid ...)`). |
| `ws init [--slug <name>]` | Resolves canonical Git worktree root, registers project in `$XDG_CONFIG_HOME/ws/registry.json`, creates `.agent-ws/` (`plan.md`, `events.jsonl`, `feedback.jsonl`, `cursors.json`) if missing, ensures `.agent-ws/` is noted for `.gitignore` (non-destructive warning if untracked ignore missing). | Prints `ok: <slug> <deep-link>` (e.g. `http://127.0.0.1:20000/p/agent-ws/`). |
| `ws url [target]` | Resolves project slug + `WS_BASE_URL` (default `http://127.0.0.1:20000`) and formats a clickable deep link (e.g. `feed`, `plan`, `plan#T1.1`). | Prints exact URL on one line. |
| `ws status "<msg>" [--state running\|blocked\|idle\|done\|failed]` | Appends a `status.updated` record to `.agent-ws/events.jsonl` with resolved `project_id`, `agent_id`, optional `parent_agent`/`task_id`, RFC 3339 UTC timestamp, and monotonic `seq`; broadcasts over SSE if daemon is online. | Prints `ok: seq=<N> agent=<id>`. |
| `ws plan read [--section <slug-or-heading>]` | Reads `.agent-ws/plan.md` (entire file or only the matched heading subtree) with stable task IDs preserved; zero extraneous prose. | Prints terse Markdown section to stdout (or structured task JSON with `--json`). |
| `ws plan check <id> [note]` | Toggles/marks task `<id>` checked in `.agent-ws/plan.md` (matching explicit `[id]` / `<!-- id: ... -->` / slug), optionally appends inline note, emits `plan.task_checked` event to `events.jsonl` + SSE. Fails loud with `PlanAnchorNotFound` if `<id>` is absent or ambiguous. | Prints `ok: checked <id> <deep-link-to-plan#id>`. |

*Phase 2–4 `ws` commands (reserved in architecture, not implemented in Phase 1):* `ws link`, `ws brief add`, `ws artifact add`, `ws layout add/read` (Phase 2); `ws sync`, `ws feedback pull`, `ws decision add`, `ws gate status`, `ws var define/get`, `ws config link`, `ws state set` (Phase 3); `ws review add`, `ws hook <event>` (Phase 4).

### 5.3 Phase 1 `ws-libcheck` Behavior Contract (`cmd/ws-libcheck/`)
- **Command:** `ws-libcheck --capability <keywords> --lang <token> [--orgs ws-base-libs,ws-workspaces,ws-sandboxes] [--ws-root <path>] [--offline] [--json]`
- **Behavior:**
  1. Enumerates local `$WS_ROOT/{ws-libs,ws-workspaces,ws-sandboxes}` (default `$WS_ROOT` or `~/ws`).
  2. Unless `--offline`, queries live GitHub orgs via `gh repo list <org> --limit 200 --json name,description,url,repositoryTopics`. If `gh` is unavailable/unauthenticated without `--offline`, exits `1` with `LibCheckRemoteUnavailable` (never silently pretends no remote repo exists).
  3. Matches repos by language token (`go`, `typescript`, `cpp23`, `embedded-c`, `embedded-cpp20`, `python` — flagging legacy un-suffixed C++23 repos like `ws-error`, `ws-eventbus`, `ws-config` accurately by description/language!) and capability keywords across repo name, description, and topics.
- **Verdicts & exit codes:**
  - **No match (`exit 0`):** prints `VERDICT: build_new` + scanned org/local counts.
  - **Match found (`exit 10`):** prints `VERDICT: review_and_extend`, lists each matching repo (`<org>/<name>`, URL, local cache status, matched reason), and emits the standing guardrail line: `RULE: review and extend via additive backward-compatible PR; do not delete existing APIs unless explicitly instructed; flag major issues`.
  - **Usage/tool failure (`exit 1` / `2`):** concise stderr error with `LibCheckErrorCode`.

---

## 6. UI (Browser) — `web_ui_tech_spec.md` §16.3 Contract

- **Scope & users:** Local developer / agent-operator web hub for the lead (and T3 Code browser/preview tabs), accessed on `127.0.0.1:20000/p/<slug>/` (or via SSH tunnel, reverse proxy, or Tailscale when `WS_AUTH_TOKEN` is configured).
- **Stack (D1–D6, inheriting `typescript_tech_spec.md` defaults):**
  - **D1 (UI language):** Strict-ESM TypeScript 5.x (`tsconfig.base.json` baseline, no `any`, `verbatimModuleSyntax`, `exactOptionalPropertyTypes`).
  - **D2 (Framework):** React (functional components, named exports only, `.tsx` for JSX components, `.ts` everywhere else).
  - **D3 (State):** Zustand store organized as a dedicated server-state projection layer (hydrated from `GET ./api/snapshot`, updated by SSE projection handlers) separated from component-local/view state.
  - **D4 (Build tooling):** Vite (`base: './'`, `strictPort: true`, content-hashed static output into `ui/dist/assets/[name]-[hash].*`, dev server on container port `20001` matching `portmap`, dev proxy `/p` and `/health` → `http://host.docker.internal:20000` with `changeOrigin: false`).
  - **D5 (Package manager):** `pnpm` (`packageManager` pinned in `ui/package.json`) with committed `ui/pnpm-lock.yaml`, `--frozen-lockfile` in CI, shared store mounted at `$WS_ROOT/ws-cache/pnpm` (`PNPM_STORE_DIR`).
  - **D6 (Quality tooling):** Biome 2.x (`css.parser.tailwindDirectives: true` for Tailwind v4 + `noRestrictedImports` layer overrides) + `tsc --noEmit`, wrapped in `scripts/lint_ui.sh` / `scripts/format_ui.sh`.
- **Contract binding (D7–D11):**
  - **D7 (Event channel — explicit override):** **SSE (`GET ./events`, `Last-Event-ID` resume)** + HTTP `GET`/`POST` (`./api/...`) for commands.
  - **D8 (Sync pattern):** **Snapshot-then-stream** (`GET ./api/snapshot` on mount and reconnect, then apply SSE deltas deduplicated by monotonic `seq`; gaps trigger snapshot refresh).
  - **D9 (Auth):** None on `127.0.0.1`; when `WS_AUTH_TOKEN` is active on non-loopback binds, browser exchanges token into an `HttpOnly` `SameSite=Strict` session cookie (never `localStorage`).
  - **D10 (API projection):** Hand-maintained **`docs/api_projection.md`** (`web_ui_tech_spec.md` §0 D10(b) named exception) + `schemas/*.schema.json`, kept synchronized under the same-change rule.
  - **D11 (Client & types):** Hand-written TypeScript & Go wire structs guarded by **golden JSON round-trip contract tests** in CI (same-change rule; reuses `ws-error-typescript` `Result<T, E>` + exhaustive `ErrorDisplayMap` with mandatory fallback arm).
- **UI Layer Structure (`ui/src/`, per `web_ui_tech_spec.md` §4):**
  - `shell/` (composition root, hash router, connection/health banner, error boundary, always-on not-found & fatal views)
  - `views/` (Phase 1: Project Index `/`, Live Feed `#/feed`, Markdown Plan `#/plan`; never imports `client/`)
  - `state/` (Zustand projection store, pending-command correlation & idempotency guard, four-state `loading`/`empty`/`error`/`content` model)
  - `client/` (sole wrapper over `fetch` + `EventSource`, relative `./api/...` and `./events` URLs, `AbortSignal` timeouts)
  - `types/` (pure data definitions & error codes; imports nothing except `ws-error-typescript`)
  - `ui-kit/` (presentational Tailwind components; imports `types/` only)
- **Views & Routes (D12 — explicit hash-routing override) + Phase 1 Behavior Contracts:**
  - **`/` (Project Switcher):** Fetches `GET ./api/projects` on load; renders four-state contract (`loading`/`empty`/`error`/`content`); clicking a project navigates to `./p/<slug>/#/feed`.
  - **`/p/<slug>/#/feed` (Live Feed):** Hydrates via `GET ./api/snapshot` then subscribes to `./events`; renders chronological `events.jsonl` stream with `agent_id` badge, RFC 3339 timestamp, state pill, and message; provides agent filter toggle (local view state); reconnect banner shows `degraded` state if SSE disconnects and auto-resyncs on reconnect.
  - **`/p/<slug>/#/plan` (Markdown Plan):** Renders `plan.md` from snapshot/SSE with stable heading anchors and interactive checkboxes; clicking a task checkbox sends `POST ./api/plan/check` (`CheckPlanTask`, carrying `correlation_id` and idempotent target `checked: boolean`); pessimistic update waits for HTTP ack / `plan.task_checked` SSE event; failure renders inline error via `ErrorDisplayMap` with retry affordance.
  - **`/p/<slug>/#/studio/builder/<screen>` *(Phase 2 — Interactive Pre-Wiring UI Builder, not built in Phase 1)*:** Loads an agent-proposed screen layout (`.agent-ws/studio/layouts/<screen>.json`) and component palette (`.agent-ws/studio/components.json`) into an interactive canvas where the lead can drag and drop, resize, remove, swap component variants, edit individual component parts/props, and add new components to explore UX options; **Reset** sends `ResetLayout` reverting the working canvas to the last committed (or agent-proposed) baseline (`layout.reset`); **Commit** sends `CommitLayout` persisting the locked layout + structured diff into `studio/layouts/<screen>.json` and appending a `layout.committed` record to `feedback.jsonl`/`events.jsonl` so the agent receives the exact layout decision via `ws sync` and a one-click sync nudge.
- **State & performance (D13–D14):** Pessimistic mutation updates by default (D13); Relaxed performance tier (D14 — coalesce rapid SSE feed appends to animation frames, cap client-side feed ring buffer to 1,000 events).
- **UX systems (D15–D18):** Tailwind CSS token-first utility styling (D15); Light + Dark theme defaulting to `prefers-color-scheme` with manual toggle (D16); WCAG 2.2 AA on core flows — keyboard navigation, focus rings, semantic headings/checkboxes (D17); i18n out of scope — English only (D18).
- **Display classes & transitions (D22 — ratified `web_ui_tech_spec.md` §10.6):**
  - **Class `2` (Standard Desktop Landscape, `1280–1599px` & `W >= H`):** `Primary`.
  - **Class `1` (Ultrawide / Large Desktop, `>=1600px`):** `Supported` (workspace `max-width` cap + `45–75ch` reading measure; ultrawide cap `2560×1080`).
  - **Class `3a` (Split-Screen / Tablet Landscape, `900–1279px` & `W >= H`):** `Supported` (collapse secondary chrome; persistent side panels convert to overlay drawers).
  - **Class `3b` (Tight Split / Portrait Tablet / Vertical Monitor, `640–899px` any or `900–1440px` `H > W`):** `Supported` (vertical-first stack for 50% splits, T3 Code preview panes, vertical monitors; zero horizontal scroll).
  - **Class `4` (Mobile Web Portrait, `360–639px`):** `Supported` (single-column, touch-safe bottom sheets/drawers, `>=44×44px` tap targets, `>=16px` inputs; Phase 2 Interactive UI Builder provides inspect/triage/narrow-safe parity on Class `4`, with full drag/resize authoring primary on Classes `1–3a`).
  - **Class `5` (Short-Height Landscape, `max-height: 500px`):** `Supported` (unstick secondary toolbars/filter bars/footers).
  - **Reflow & visual references:** `shell/` owns viewport-class macro layout & cross-class structural transitions; `views/` and `ui-kit/` adapt via `@container` and design tokens (never scattered viewport media queries or UA sniffing); each UI screen's `/ui-design-blueprint` visual reference lives under `docs/ui-blueprints/<screen-slug>/`.
- **Testing (D19):** Vitest (`jsdom` environment for L2 React component tests, container-extreme checks, viewport-safe Tier-2 clamping, explicit `testTimeout`/`hookTimeout`) + Playwright (L3 e2e smoke + full D22 Viewport Min/Max & Transition Matrix per `docs/testing_spec.md` §4.2.1 inside the frontend Docker container), evergreen Chrome/Firefox.
- **Serving & source maps (D20–D21):** Go `transport` system serves embedded `ui/dist/` (`//go:embed`, D20); source maps enabled in `ws-dev-ui`, disabled in embedded production binary to minimize binary size (D21).
- **Config home (`web_ui_tech_spec.md` §14.1):** Phase 1 uses compiled defaults + browser theme preference only (no `config/ui.json` file yet); when `config/ui.json` is introduced in later phases, `transport` serves it at `GET ./api/ui-config` with visible degraded-config banner on Tier 1 fallback (`§14.2`).
- **Assumed defaults:** None (all D1–D22 explicitly confirmed).

---

## 7. Error-Code Catalog

All error codes use `PascalCase` (`system_architecture_spec.md` §6.3, §11.3; `web_ui_tech_spec.md` §11.2) and map to 3-level wire severity (`recoverable` / `degraded` / `fatal`).

| Domain / Code Set | Code | Severity | Meaning | Typical Recovery |
|---|---|---|---|---|
| `SystemErrorCode` | `InitFailed` | `fatal` | System config/resource init failed | Fix config/permissions; abort startup |
| `SystemErrorCode` | `StartFailed` | `fatal` | System failed to start loops/watchers | Surface cause; abort startup |
| `SystemErrorCode` | `StopFailed` | `degraded` | Graceful stop exceeded `ctx` deadline | Log unjoined component; exit non-zero |
| `SystemErrorCode` | `InvalidState` | `fatal` | Lifecycle transition out of order | Programmer bug; fix caller |
| `AppErrorCode` | `ConfigNotFound` | `fatal` | Explicit config path missing | Verify path or omit for defaults |
| `AppErrorCode` | `ConfigInvalid` | `fatal` | Invalid/non-whitelisted config field | Fix named field in config |
| `AppErrorCode` | `SystemInitFailed` | `fatal` | One or more systems failed `Initialize` | Inspect wrapped `SystemErrorCode` |
| `AppErrorCode` | `AlreadyRunning` | `recoverable` | `Start` called while active | No-op / ignore duplicate start |
| `AppErrorCode` | `NotRunning` | `recoverable` | `Stop` called while stopped | No-op |
| `WorkspaceErrorCode` | `NotInitialized` | `recoverable` | `.agent-ws/` absent for target project | Run `ws init` |
| `WorkspaceErrorCode` | `SlugNotFound` | `recoverable` | Requested `/p/<slug>/` not in registry | Show 404 / project switcher |
| `WorkspaceErrorCode` | `LockTimeout` | `recoverable` | `flock` acquisition timed out | Retry command with backoff |
| `WorkspaceErrorCode` | `IOFailed` | `degraded` | Atomic read/write or `fsnotify` failure | Check disk permissions / space |
| `WorkspaceErrorCode` | `PathEscape` | `fatal` | Path escapes canonical project root | Reject request; never follow |
| `PlanErrorCode` | `PlanNotFound` | `recoverable` | `.agent-ws/plan.md` missing | Run `ws init` or create `plan.md` |
| `PlanErrorCode` | `PlanAnchorNotFound` | `recoverable` | Task ID or heading section not found | Check ID via `ws plan read` |
| `PlanErrorCode` | `PlanAnchorAmbiguous` | `recoverable` | Multiple tasks match given ID/slug | Disambiguate with explicit `[id]` |
| `SyncErrorCode` | `InvalidEnvelope` | `recoverable` | Malformed JSONL line or command payload | Skip corrupt line with warning / reject bad input |
| `SyncErrorCode` | `CursorFailed` | `degraded` | Failed reading/updating `cursors.json` | Re-read under lock; retry |
| `TransportErrorCode` | `PortCollision` | `fatal` | `portmap` reported port already claimed/bound | Free conflicting process or pick another port |
| `TransportErrorCode` | `AuthRequired` | `fatal` | Non-loopback bind without `WS_AUTH_TOKEN` (startup) or missing/invalid bearer/cookie (HTTP 401) | Set `WS_AUTH_TOKEN` / authenticate |
| `TransportErrorCode` | `StaleDaemon` | `degraded` | Daemon `/health` `build_hash` differs from CLI binary | Warn user or run `ws daemon restart` |
| `TransportErrorCode` | `StreamResyncRequired` | `recoverable` | SSE client `Last-Event-ID` fell behind buffer | UI fetches fresh `GET ./api/snapshot` |
| `StudioErrorCode` *(P2)* | `LayoutNotFound` | `recoverable` | Requested screen layout JSON missing | Run `ws layout add` or select an existing screen |
| `StudioErrorCode` *(P2)* | `InvalidLayoutSchema` | `recoverable` | Malformed layout or component-palette JSON | Fix named field; offer Reset to baseline |
| `StudioErrorCode` *(P2)* | `ComponentNotFound` | `recoverable` | Component variant/part missing from `components.json` | Pick a registered component from palette |
| `LibCheckErrorCode` | `RemoteUnavailable` | `degraded` | `gh` CLI missing/offline/unauthenticated without `--offline` | Authenticate `gh` or pass `--offline` explicitly |
| `LibCheckErrorCode` | `InvalidQuery` | `recoverable` | Missing `--capability` or unsupported `--lang` | Fix CLI flags |

---

## 8. Library Strategy, Manifests & Catalogs

### 8.1 Authoritative Manifest Map (`base_tech_spec.md` §3 & §8)
Strict **one-authoritative-manifest-per-dependency** — zero duplicate pins:

| Scope | Authoritative Manifest | Shared Machine Cache | Notes |
|---|---|---|---|
| Go modules (third-party + `ws-*-go`) | `go.mod` + `go.sum` | `$WS_ROOT/ws-cache/go/mod` (`GOMODCACHE`) | CI runs `-mod=readonly`; never committed local `replace` |
| TypeScript / UI packages (third-party + `ws-error-typescript`) | `ui/package.json` + `ui/pnpm-lock.yaml` | `$WS_ROOT/ws-cache/pnpm` (`PNPM_STORE_DIR`) | CI runs `pnpm install --frozen-lockfile`; never generated from `deps.json` |
| Multi-language project index | Root `deps.json` (`"native_manifests": { "go": "go.mod", "ui": "ui/package.json" }`) | `$WS_ROOT/ws-libs/` *(empty unless unmanaged assets added)* | Single hydration entry point for `$WS_ROOT/ws-tools/sync` & phase-gate lifecycle reviews |

### 8.2 Ratified Shared-Repo Inventory (from `docs/spec_selection.md`)
- **Reuse:** `ws-base-libs/ws-error-typescript` (package `ws-error-typescript` `v0.1.0`) in `ui/package.json` for `Result<T, E>` and `ErrorDisplayMap`.
- **Create (standalone out-of-tree workshop → `ws-base-libs`):** `github.com/ws-base-libs/ws-error-go` (`v0.1.0`, stdlib-only) in Stage 1.1 *(promoted `v0.1.0` @ `c790881`, required via `go.mod`)*.
- **Not applicable:** Legacy C++23 repos (`ws-error`, `ws-eventbus`, `ws-config`), C++23/Embedded C libs, `ws-workspaces/cpp23-web`, `ws-workspaces/stm32` (never mistake legacy un-suffixed C++23 repos for Go modules).
- **Mid-project rule:** Before creating any additional base lib, run `ws-libcheck` (or live `$WS_ROOT` + `gh repo list ws-base-libs`) and obtain explicit lead sign-off.

### 8.3 Base Library Catalog & Repository-Creation Block (`ws-error-go`)
| Base Lib | Language | Source / Package | Status | Purpose |
|---|---|---|---|---|
| `ws-error-go` | Go | `github.com/ws-base-libs/ws-error-go` (`package wserror`, `v0.1.0`) | **Promoted — Stage 1.1 (`v0.1.0` @ `c790881`)** | `CodedError`, generic `Error[Code ~string]`, `New`, `Wrap` |
| `ws-error-typescript` | TypeScript | `github.com/ws-base-libs/ws-error-typescript` (`ws-error-typescript`, `v0.1.0`) | **Existing — Reuse** | Strict-ESM `Result<T, Code>`, `ErrorValue`, exhaustive error-display map |

**GitHub Repository Creation Block (`git-workflow` — completed prior to Stage 1.1 promotion):**
```text
Repo:        ws-base-libs/ws-error-go
Visibility:  public
Description: Domain-free Go structured error-value primitives (CodedError, generic Error[Code], New, Wrap) using standard library only.
Setup recommendation:
  - Default branch: main
  - Do NOT pre-initialize with README/license/.gitignore — the first push
    carries the standalone Go module root directly
  - Topics: go, base-lib, error-handling, ws-base-libs
  - Features: issues on; discussions, wiki, projects off; squash or merge commits
Why now:     First reusable Go base library in `ws-base-libs`, required by `agent-ws` Stage 1.1 and reusable across all future Go projects.
```

*(Note: `justyourcasualbotbot/agent-ws` repository creation block is recorded in `docs/spec_selection.md` §6.)*

### 8.4 Third-Party Library Catalog (Minimal, Pinned at Scaffold)
| Ecosystem | Library | Purpose | Phase |
|---|---|---|---|
| Go | `github.com/spf13/cobra` | Subcommand CLI parsing (`ws`, `ws-libcheck`) | Phase 1 |
| Go | `github.com/fsnotify/fsnotify` | Watching external disk edits in `.agent-ws/` | Phase 1 |
| Go | `golang.org/x/sys` *(or minimal pure-Go `flock` helper)* | Cross-process POSIX `flock` locking | Phase 1 |
| TypeScript (`ui/`) | `react`, `react-dom` | UI component rendering | Phase 1 |
| TypeScript (`ui/`) | `zustand` | Projection & view state store | Phase 1 |
| TypeScript (`ui/`) | `lucide-react` | Lightweight icons | Phase 1 |
| TypeScript (`ui/`) | `react-markdown` + `remark-gfm` | Safe Markdown + GFM task-list rendering (no raw `dangerouslySetInnerHTML`) | Phase 1 |
| TypeScript (`ui/`) | `tailwindcss` + `@tailwindcss/vite` | Token-first utility styling | Phase 1 |
| TypeScript (`ui/`) | `mermaid` *(locally bundled)* | Offline Mermaid UX/system flow rendering | Phase 2 |
| TypeScript (`ui/` dev) | `vite`, `@vitejs/plugin-react`, `typescript`, `@types/node`, `@types/react`, `@types/react-dom`, `vitest`, `jsdom`, `@testing-library/react`, `@testing-library/jest-dom`, `@playwright/test`, `@biomejs/biome` | Build, React JSX/HMR, strict typecheck, lint/format (Tailwind v4 + `noRestrictedImports`), L1–L3 tests inside frontend Docker container | Phase 1 |

### 8.5 Library Constraints Register & Branch-Ref Register
- **Constraints:** Zero runtime dependencies outside the compiled Go binary (`CGO_ENABLED=0`, no Node/Python/SQLite/Redis/Docker required to run `ws` or `ws-libcheck`); no heavy UI meta-frameworks (Next/Remix), no TanStack Query/Router, no Monaco Editor; embedded UI must run 100% offline (zero external CDN scripts/fonts).
- **Branch-ref register:** *(Empty — all consumed libs use tagged releases.)*

---

## 9. Toolchain, Build & Canonical Command Set

Consolidates `go_tech_spec.md` §14 (D1–D12), `typescript_tech_spec.md` §14 (D1–D12), and `docs/services.md`:

| Area | Decision (D-items) | Canonical Choice |
|---|---|---|
| **Go module & binaries** | Go D1 | `github.com/justyourcasualbotbot/agent-ws`; `cmd/ws/` and `cmd/ws-libcheck/` |
| **Go toolchain & host** | Go D3, D4, D11 | Active Go minor pinned via `go` + `toolchain` in `go.mod`; installed natively on host (`GOMODCACHE=$WS_ROOT/ws-cache/go/mod`); `CGO_ENABLED=0` for release builds (`build/ws`, `build/ws-libcheck`), `CGO_ENABLED=1` for `go test -race` |
| **Go lint & test** | Go D5, D6, D9, D10 | Pinned `golangci-lint` v2 (`.golangci.yml` with `depguard` rules: `userapi-isolation`, `system-isolation`, `system-types-leaf`, per-system sibling denies) + `test -z "$(gofmt -l .)"` + `go vet`; `CGO_ENABLED=1 go test -race -timeout 60s ./...` (details finalized in Doc 3 `docs/testing_spec.md`); stdlib `log/slog` + `net/http` `ServeMux` + `cobra` |
| **Go contract root & wire** | Go D7, D8 | `internal/userapi/` + nested `internal/userapi/internal/` + hand-maintained `internal/userapi/types.go`; hand-written tagged `snake_case` structs + golden JSON round-trip tests |
| **TypeScript / UI toolchain** | TS D1–D6, D8–D12 | `pnpm` + `ui/pnpm-lock.yaml` (`PNPM_STORE_DIR=$WS_ROOT/ws-cache/pnpm`), TypeScript 5.9+ strict ESM (`ES2023`, `noUnusedLocals`, `noUnusedParameters`, `noPropertyAccessFromIndexSignature`, TS D11) + Node 24 LTS pinned inside `docker/ui.Dockerfile` (`ui/dist/` built inside container), `ws-error-typescript` pinned by Git tag/SHA in `ui/package.json`, Biome 2.x (`tailwindDirectives: true` + `noRestrictedImports`) + `tsc --noEmit` + Vitest (`jsdom`) + Playwright (desktop + mobile Chromium, finite timeouts) |
| **Docker hosting** | Host + Docker split | `docker/ui.Dockerfile` for frontend build/dev/test (`127.0.0.1:20001:20001`, `--host 0.0.0.0 --port 20001 --strictPort`, proxying `/p` + `/health` → `host.docker.internal:20000`); optional `docker/server.Dockerfile` (minimal `scratch`/`distroless`) for containerized server hosting of `ws-daemon` |
| **Portmap contract** | `docs/services.md` | Thin wrapper `scripts/portmap.sh` installed via `~/.ops-toolkit/portmap/install.sh --into-project` (never vendored); static reservations `agent-ws-daemon` (`127.0.0.1:20000`) & `agent-ws-dev-ui` (`127.0.0.1:20001`); claim-before-bind, refuse collisions, release-on-exit, `$PORTMAP_HOME` test isolation |

**Canonical Command Set (`scripts/`, Go D2 / TS D2 / Web UI D6 — used verbatim in README, briefs, checklists, and CI):**
- `scripts/build_ui.sh` — build static `ui/dist/` inside frontend Docker container (`pnpm install --frozen-lockfile && pnpm build`)
- `scripts/build_go.sh` — build static `CGO_ENABLED=0` binaries (`build/ws` embedding `ui/dist/`, `build/ws-libcheck`)
- `scripts/build.sh` — runs `scripts/build_ui.sh` then `scripts/build_go.sh`
- `scripts/lint_go.sh` — `test -z "$(gofmt -l .)"`, `go vet ./...`, `golangci-lint run`, `go mod tidy -diff`
- `scripts/lint_ui.sh` — Biome check + `tsc --noEmit` inside frontend Docker container
- `scripts/lint.sh` — runs `scripts/lint_go.sh` then `scripts/lint_ui.sh`
- `scripts/format_go.sh` / `scripts/format_ui.sh` — local formatters (`gofmt -w`, Biome write)
- `scripts/test_go.sh` — `CGO_ENABLED=1 go test -race -timeout 60s ./...` (isolated `$PORTMAP_HOME` temp dir)
- `scripts/test_ui.sh` — Vitest unit/contract/view suites (+ Playwright e2e target) with finite timeouts inside frontend Docker container
- `scripts/test.sh` — runs `scripts/test_go.sh` then `scripts/test_ui.sh`
- `scripts/dev_go.sh` / `scripts/dev_ui.sh` — local dev loop claiming `portmap` ports `20000` / `20001` and releasing on exit
- `scripts/portmap.sh` — installed thin `portmap` wrapper

---

## 10. Sandbox Decision (`base_tech_spec.md` §12 / `system_architecture_spec.md` §18)

**Not adopted.** No separate `ws-sandboxes` repository will be created. `ws` itself is a visual/prototype sandbox, and Phase 1 delivers a lean live web UI directly so Phases 2–4 dogfood `ws` on itself.

---

## 11. Workflow, Offloaded Review & Future Skills Notes

- **Phase-gate criteria (`base_tech_spec.md` §9):** Tasks close Gates 1–2; stages close Gate 3 (and Gate 4 where stage-scoped); each phase closes with a library lifecycle review (`base_tech_spec.md` §8), Gate 4 user demo/sign-off, and closing commit tag.
- **Offloaded external code review (carried into Docs 3 & 6):** Adopt the `external-code-review` pattern (optional **Gate 3.5** AI Studio review with stage-scoped lenses, dedicated read-only Review-Triage Sub-Agent verification, and `fallback` / `skip` overrides).
- **Shared provider-neutral skills (out of scope for Doc 2; authored via `create-skill` once CLI contracts stabilize):** `ws-core`, `ws-studio` (incorporating the Interactive UI Builder workflow and extending `ui-design-blueprint` where appropriate), thin trigger skill for `ws-libcheck`, plus proposed future `new-project-planning` Phase 6–7 `ws init` hook.

---

## 12. Phased Plan Table Rows (Input to Doc 5 `docs/project_plan.md`)

| Phase | Milestone | Delivers (User-Testable Outcome) |
|---|---|---|
| **Phase 0 — Bootstrap & Toolchain** | Host Go + repo scaffold | Host Go + `golangci-lint` v2 verified, `justyourcasualbotbot/agent-ws` initialized with `.gitignore` + `scripts/portmap.sh` + `deps.json` (`native_manifests`) + `go.mod` + `ui/package.json` + `docker/ui.Dockerfile` + `.golangci.yml` + canonical `scripts/*` green |
| **Phase 1 — Core Spine MVP + `ws-libcheck`** | Live multi-project hub, CLI, and pre-task repo checker | Promoted `ws-base-libs/ws-error-go` `v0.1.0`; working `ws-libcheck` CLI (`$WS_ROOT` + live `gh` orgs); working `ws` single binary (`daemon`, `init`, `url`, `status`, `plan read/check`, `<50 ms` offline `flock` fallback, `fsnotify`, `/health` build-hash check, `WS_AUTH_TOKEN` non-loopback guard, embedded React/TS/Tailwind/Zustand UI with `/` switcher, `#/feed` SSE live stream, `#/plan` interactive checkboxes) + `docs/api_projection.md` + golden contract & CLI tests |
| **Phase 2 — Studio Lite & Interactive UI Builder** | Pre-wiring visual, layout & prototype studio | `studio` system; locally bundled offline Mermaid flow viewer (`.agent-ws/flows/*.mmd`); sandboxed iframe hosting for `.agent-ws/studio/` and `.agent-ws/prototypes/`; Prompt Handoff & image drop-zone board (`.agent-ws/refs/`); **Interactive Pre-Wiring UI Builder** (drag/drop, resize, remove, swap, part-level edits, add components from palette, Reset & Commit-to-agent layout diff); `ws brief add` / `ws artifact add` / `ws layout add/read` deep links |
| **Phase 3 — Interactive Steering & 3-Tier Vars** | Cursor-based delta sync & live dev/bake variables | `vars` system; inline comments on plans/diagrams/images; per-`agent_id` cursor `ws sync` + "Copy Sync Nudge" UI; Decisions / Non-Goals / Contracts / Unhappy-Path Matrix + `ws gate status`; 3-tier `native`/`dev`/`bake` variable panel + live `tokens.json` bridge + dirty/bake workflow + path-jailed `ws config link` |
| **Phase 4 — Multi-Agent & Diagnostics** | Multi-worker monitoring & Linux service packaging | Per-agent worker strip + click-to-filter timeline; decoupled "Needs You" Review Inbox (`ws review add`); file-collision & thrash/loop detectors; soft-interrupt steer queue; optional zero-token `ws hook <event>` stdin intake; `systemd --user` service unit + optional `docker/server.Dockerfile` |
