# agent-ws — Spec Selection Record

**Date:** 2026-12-17
**Project name:** `agent-ws`
**Project root:** `~/Projects/agent-tools/agent-ws` (`/srv/ai/projects/agent-tools/agent-ws`)
**Deliverables in scope:**
1. **`ws`** — lightweight, universal, local web-based dashboard, live debugger, pre-wiring design studio, and 3-tier (`native` / `dev` / `bake`) live variable/config host for coding agents (including parallel T3 Code threads and sub-agents across Git worktrees), built for minimal LLM token overhead and zero runtime dependencies.
2. **Pre-task universal-repo checker** (compiled Go CLI tool inside `agent-ws` — sibling binary `ws-libcheck` or `ws` subcommand, finalized in `docs/project_understanding.md`) paired with a thin shared skill (authored via `create-skill` after CLI stabilization) that checks `$WS_ROOT` and live GitHub orgs (`ws-base-libs`, `ws-workspaces`, `ws-sandboxes`) at task start so if another project built a library between plan and build, the agent reviews and extends it via an additive, backward-compatible PR (preserving existing APIs unless explicitly told otherwise, flagging major issues) instead of rebuilding it.

**Services & resources register:** [docs/services.md](services.md)

---

## 1. Selected Spec Set (Doc 1 — By Layer)

| Layer | Spec | Strength | Spec summary says | Prompt / project evidence | Role in set | Status |
|---|---|---|---|---|---|---|
| **base** | `base_tech_spec.md` | mandated | *"holds the shared ideas — the rules, processes, and principles every tech spec in this family carries regardless of language, toolchain, or stack"* | *(mandated in every set)* | Shared process, principles, contracts, planning, workflow, multi-language manifest authority | existing *(§3, §8, §14 refined with lead approval)* |
| **language** | `go_tech_spec.md` | language | *"It applies to every project written in Go — CLIs, local daemons, background services, and networked backends alike."* | Pure-Go single compiled binary (`ws`, `CGO_ENABLED=0` default, stdlib `net/http` `ServeMux`, SSE, `//go:embed`) + compiled Go pre-task repo checker | Go realization of the base (active-release pinning, `cmd/` / public surface / nested `internal/` + `depguard`, `(T, error)` + `CodedError`, `go.mod` sole Go authority, `go test -race`) | **new this session** |
| **language** | `typescript_tech_spec.md` | language | *"It applies to every project written in TypeScript — browser-side and Node-side code alike."* | Embedded dashboard UI in React + TypeScript + Vite + Tailwind CSS + Zustand compiled into static assets (`ui/dist/` or `web/dist/`) | Strict-ESM TypeScript realization of the base for the embedded browser UI | existing |
| **architecture** | `system_architecture_spec.md` | direct | *"It applies to process-based software — host-side services, desktop tools, CLIs, and networked backends."* | Compiled CLI, local background daemon (`systemd --user` + offline flat-file fallback), HTTP/SSE multi-project web hub *(also required by companion closure)* | Governs CLI, daemon, storage, concurrency, and everything behind the HTTP/SSE surface | existing |
| **companion** | `web_ui_tech_spec.md` | direct | *"it applies only when a project includes a browser-based UI, and it is designed to be read alongside the architecture spec, never instead of it."* | Local multi-project web dashboard hub (`/p/<slug>/`, relative URLs, hash/tab routing, SSE live feed, pre-wiring studio views) | Governs browser UI layers, SSE/HTTP transport binding, and API projection seam | existing |

**Upward closure verified:** `web_ui_tech_spec.md` → `system_architecture_spec.md` → `go_tech_spec.md` + `typescript_tech_spec.md` → `base_tech_spec.md`.

### Staged files (`docs/`)
All 5 specs were copied from `~/Projects/tech-specs/` and refreshed on 2026-12-18 (commit `ae30130`, *Align tech specs*; canonical library copies left intact):
- `docs/base_tech_spec.md`
- `docs/go_tech_spec.md`
- `docs/typescript_tech_spec.md`
- `docs/system_architecture_spec.md`
- `docs/web_ui_tech_spec.md`

---

## 2. Accepted Stack, Toolchain & Containerization Decisions

*(Ratified rather than re-opened in Doc 2's first round per `base_tech_spec.md` §2.)*

- **Backend / CLI (`Go`):** Active Go-supported release line pinned via `go` + `toolchain` in `go.mod`; `CGO_ENABLED=0` pure-Go build default; Go stdlib `net/http` `ServeMux` + SSE + plain HTTP `POST` + `//go:embed` for static compiled dashboard assets; minimal pure-Go helpers (`cobra` or `kong` for CLI, `fsnotify` for disk watching, `flock` for cross-process file locking); **zero external runtime dependencies** (no Node, Python, Docker, Redis, Postgres, or SQLite required to run `ws`).
- **Dashboard Frontend (`TypeScript`, build-time only):** React + TypeScript (strict ESM) + Vite + Tailwind CSS + Zustand (+ `lucide-react` and Markdown rendering in Phase 1; locally bundled `mermaid` in Phase 2). Compiled to static assets and embedded in the Go binary (`base: './'`, relative URLs `./api/...`, `./events`, `./prototypes/...`, hash/tab routing) so the embedded UI runs 100% offline.
- **Target-Repo Studio Artifacts:** Per-project `.agent-ws/studio/` and `.agent-ws/prototypes/` stay zero-build plain HTML/CSS/JS served in sandboxed iframes.
- **Host Go + Docker Split (lead-approved):**
  - **Go toolchain:** Install active Go release natively on the host (reused across future Go projects) for fast inner-loop `go test -race` and `CGO_ENABLED=0` builds, with `GOMODCACHE` under `$WS_ROOT/ws-cache/go/mod`.
  - **Docker:** Retain Docker for server hosting profiles and frontend framework build/dev/test toolchains (keeping frontend/browser test frameworks isolated and reproducible off the host).
- **Port Allocation (`portmap`):** Default convention is `portmap --port auto` (`20000..29999`) with persistent reservations unless a specific static port is required. Reserved `127.0.0.1:20000` (`agent-ws-daemon`) and `127.0.0.1:20001` (`agent-ws-dev-ui`) in `docs/services.md`; runtime integration via `scripts/portmap.sh` is mandatory.
- **Host Environment Verification:** Confirmed `T3CODE_THREAD_ID` is live in the host environment (resolving the worker-identity env var verification requirement).
- **Namespace Note:** `ws` is not on `PATH` (no binary collision). `/home/botnet/ws` exists as `$WS_ROOT` (`ws-docs`, `ws-libs`, `ws-sandboxes`, `ws-tools`, `ws-workspaces`); `ws` CLI env vars (`WS_DIR`, `WS_BASE_URL`, `WS_AGENT_ID`) remain disjoint from `$WS_ROOT`.
- **Objections / Trade-offs Recorded:** None blocking; Go is not yet installed on the host and must be provisioned during Phase 0 / scaffold setup.

---

## 3. Existing Shared Repos Inventory (`$WS_ROOT` + Live GitHub Orgs)

Enumerated both local `$WS_ROOT/{ws-libs,ws-workspaces,ws-sandboxes}` and live GitHub orgs (`ws-base-libs`, `ws-workspaces`, `ws-sandboxes`) on 2026-12-17:

| Source | Repo | Language / Scope | Verdict |
|---|---|---|---|
| `ws-base-libs` *(cached at `$WS_ROOT/ws-libs/`)* | `ws-error-typescript` | Strict-ESM TypeScript `Result<T, Code>`, `ErrorValue`, exhaustive error-display map | **Reuse** in the TypeScript dashboard UI (aligned with `typescript_tech_spec.md` §6) |
| `ws-base-libs` | `ws-error`, `ws-error-cpp23`, `ws-config`, `ws-config-cpp23`, `ws-eventbus`, `ws-bus-cpp23`, `ws-error-embedded-c`, `ws-bus-embedded-c`, `ws-hal-stm32f7-embedded-c` | C++23 / Embedded C17 | **Not applicable** (different languages); no Go base libs exist yet — follow `go_tech_spec.md` §11 stdlib-first rule and re-check live orgs + obtain lead sign-off before creating any `ws-*-go` base lib |
| `ws-workspaces` *(cached at `$WS_ROOT/ws-workspaces/`)* | `cpp23-web`, `stm32` | C++23+Web / STM32 containers | **Not applicable** (neither targets Go; frontend/server Dockerfiles stay project-local unless promoted later) |
| `ws-sandboxes` | *(0 repos locally and on GitHub)* | — | None |

---

## 4. Rejected Near-Misses

| Spec | Why not | Would apply if |
|---|---|---|
| `cpp23_tech_spec.md` | No C++23 code in `agent-ws` (Go + TypeScript only) | A C++23 component joins the project |
| `embedded_c_tech_spec.md` | No Embedded C firmware | Project adds C firmware |
| `embedded_system_spec.md` | No MCU/SoC embedded target | Project ships embedded firmware |
| `hardware_tech_spec.md` | Software-only; no custom electrical/electronic hardware | Custom circuit/PCB hardware is designed |

---

## 5. Gaps, Project-Specific Concerns & Workflow Adoptions

- **Closed Language Gap:** Authored `/srv/ai/projects/tech-specs/go_tech_spec.md` (new this session) and staged to `docs/go_tech_spec.md`.
- **Project-Specific Concerns (carried into `docs/project_understanding.md` — no universal spec created):**
  - Phased delivery discipline (Phase 1 Core Spine MVP → Phase 2 Studio Lite → Phase 3 Interactive Steering & 3-Tier Vars → Phase 4 Multi-Agent & Diagnostics; schemas forward-compatible from Phase 1 without scaffolding stubs/routes/panels for later phases).
  - Daemon/CLI dual-mode operation (`systemd --user`, auto-start fallback, `<50 ms` offline flat-file mode with `flock` + atomic temp-rename, `fsnotify` broadcast, `/health` build version/hash stale-daemon detection).
  - Canonical Git worktree root resolution (`git rev-parse --path-format=absolute --git-common-dir`), automatic `agent_id` resolution (`--agent` → `WS_AGENT_ID` → `T3CODE_THREAD_ID` → worktree/branch → `"main"`), append-only `.jsonl` with monotonic seq IDs and per-`agent_id` read cursors.
  - Terse token-minimal plain-text CLI stdout (no ANSI when non-TTY, optional `--json`, clickable deep links), stable anchors in `plan.md`, loopback-first security (bearer token required on non-loopback bind, path traversal guard on `ws config link`, sandboxed prototype iframes).
  - Pre-task universal-repo checker compiled Go tool (`ws-libcheck` or `ws` subcommand) enforcing check-before-build and additive backward-compatible PR extension rules.
- **Offloaded Code Review Adoption (carried into `docs/testing_spec.md` & `docs/agent_workflow.md`):**
  - Adopt the `external-code-review` skill pattern (originating in `scope-lab` `.agents/skills/external-code-review/SKILL.md`): optional Gate 3.5 AI Studio external review with stage-scoped lenses, dedicated read-only Review-Triage Sub-Agent verification, and `fallback` / `skip` overrides.
- **Shared Skills & Future Proposals (proposals only — authored via `create-skill` after CLI stabilizes; not applied yet):**
  - Shared skills repo verified at `~/skills` (`git@github.com:justyourcasualbotbot/skills.git`), symlinked across `~/.agents/skills`, `~/.claude/skills`, `~/.codex/skills`, `~/.dsh/skills`, `~/.gemini/config/skills`; drafts at `~/Projects/draft-skills/`.
  - Planned new shared skills via `create-skill`: `ws-core`, `ws-studio`, and the thin pre-task universal-repo checker trigger skill.
  - Proposed future extension to `new-project-planning`: optional Phase 6–7 `ws init` bootstrap + dashboard URL handoff once `ws` is live.
  - Proposed future amendment to `base_tech_spec.md` §1–§2: optional pre-wiring visual gate (`ws gate status`) alignment once `ws` is live (proposal only — never applied unilaterally).

---

## 6. Repository Setup Block (`git-workflow`)

Remote check (`gh repo view justyourcasualbotbot/agent-ws`) confirmed the repository does not yet exist on GitHub. When ready to initialize git/GitHub (during Doc 4 `git_workflow.md` / Phase 0 scaffold), create:

```text
Repo:        justyourcasualbotbot/agent-ws
Visibility:  private
Description: Lightweight pure-Go local agent workspace dashboard, live debugger, pre-wiring design studio, 3-tier var host (`ws`), and companion compiled agent tools.
Setup recommendation:
  - Default branch: main
  - Do NOT pre-initialize with README/license/.gitignore — the first push
    carries the project root; a pre-seeded README forces a merge before the
    tree can land
  - Topics: go, typescript, react, agent-tools, developer-tools
  - Features: issues on; discussions, wiki, projects off; squash or merge commits per docs/git_workflow.md
Why now:     Holds the `agent-ws` source tree (`ws` daemon/CLI/embedded UI and pre-task repo checker) and planning doc set from Phase 0 scaffold onward.
```

---

## 7. Handoff

Spec selection (Doc 1) is complete. The next step is the doc-creation loop in `docs/base_tech_spec.md` §1–§2 — starting in a **fresh doc cycle** with **Doc 2 (`docs/project_understanding.md`)**, whose first round ratifies the accepted stack above, resolves the Go (`go_tech_spec.md` §14), TypeScript (`typescript_tech_spec.md` §14), and Web UI (`web_ui_tech_spec.md` §16) planning-time questions, wires the mandatory `scripts/portmap.sh` runtime contract, and fills any `TBD` entries in `docs/services.md`.
