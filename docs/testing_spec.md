# agent-ws — Testing Specification (Doc 3)

**Status:** Accepted (2026-12-19) · **Amended:** 2026-12-19 (aligned with `web_ui_tech_spec.md` §10.6 `D22` Multi-Display Contract, `D19` Viewport Min/Max & Transition Matrix, and §12 visual/transition verification)
**Date:** 2026-12-18
**Project root:** `agent-ws` (all internal paths below are project-root-relative; shared machine caches/repos use `$WS_ROOT`)
**Governing inputs:** `docs/base_tech_spec.md` §9 & §13, `docs/go_tech_spec.md` §3, §7, §14 D5, `docs/typescript_tech_spec.md` §3, §7, §14 D5, `docs/system_architecture_spec.md` §6.4 & §16.8, `docs/web_ui_tech_spec.md` §4, §7.3, §10.6, §11.3, §12, §14, `docs/project_understanding.md` (Accepted 2026-12-18), `docs/services.md`.

---

## 1. Testing Philosophy & Scope

`agent-ws` verifies two compiled pure-Go binaries (`ws`, `ws-libcheck`), one promoted Go base library (`ws-base-libs/ws-error-go`), an embedded React/TypeScript/Tailwind/Zustand dashboard UI (`ui/`), and four deliverable documentation surfaces (`README.md`, user guides, developer guides, and agent guides) through a uniform **Four-Gate Verification Model** augmented by an optional **Gate 3.5 External Review** and a two-stage **Gate 4A → 4B User-Testing Handshake**.

Core testing rules:
- **Behavioral invariants over coverage vanity:** There is no hard global line-coverage percentage gate in CI (on-demand `go test -cover` and Vitest `--coverage` remain available for review). Quality is gated by the **Always-Tested Invariants** (§4), cross-language golden contract tests (§8), and explicit per-task minimum tests in `docs/project_plan.md`.
- **Zero-flake rule:** Any flaky test is a blocking defect fixed before stage close (`retries: 0` locally for all runners; max `retries: 1` in hosted CI for Playwright browser launch only). Never paper over timing bugs with blind sleeps or blanket timeout bumps (§6.1).
- **Documentation is a verified deliverable:** Root `README.md`, user guides (`docs/user/`), developer/contributor guides (`docs/dev/`), and agent guides (`docs/agent/` / `AGENTS.md` / CLI `--help`) are verified as executable, jargon-free deliverables at Gate 3.5 (`cold-reader-docs`) and Gate 4A/4B (§4.3, §9.2).
- **Hardware scope:** Pure software (zero physical hardware / HIL stages).

---

## 2. The Four-Gate + Gate 3.5 + Gate 4A/4B Verification Model

| Gate | Go (`ws`, `ws-libcheck`, `ws-error-go`) | Browser UI (`ui/`) | Deliverable Docs (`README`, User, Dev, Agent) | Owner |
|---|---|---|---|---|
| **Gate 1 — Build, Format, Lint & Boundaries** | `scripts/lint_go.sh` (`test -z "$(gofmt -l .)"`, `go vet ./...`, `golangci-lint run` with `depguard` rules, `go mod tidy -diff`) + `scripts/build_go.sh` (`CGO_ENABLED=0`, `-mod=readonly`, embedding `ui/dist/`). | `scripts/lint_ui.sh` (Biome format/lint + `noRestrictedImports` layer overrides + `tsc --noEmit`) + `scripts/build_ui.sh` (clean static `ui/dist/` inside `docker/ui.Dockerfile` with `pnpm install --frozen-lockfile`). | Canonical command alignment verified (README/guides reference only `scripts/*` and real CLI flags). | Task Sub-Agent *(self-verify)* |
| **Gate 2 — Hermetic Unit, Contract & View Tests** | `scripts/test_go.sh` (`CGO_ENABLED=1 go test -race -timeout 60s ./...`): standalone system tests against in-process bus, `flock`/worktree/identity/cursor tests, golden terse CLI stdout tests, `ws-libcheck` stubbed-`gh` tests, golden JSON wire contract tests, `$PORTMAP_HOME`-isolated `portmap` wrapper tests. | `scripts/test_ui.sh` (Vitest inside `docker/ui.Dockerfile`, `jsdom` for L2, finite `5s` timeouts, fake timers): L1 client/projection contract tests against golden fixtures + L2 four-state view, `ErrorDisplayMap` fallback, keyboard/a11y, container-extreme (`@container`) layout checks, and viewport-safe Tier-2 pref clamping tests. | CLI `--help` / error-message clarity golden assertions where applicable. | Task Sub-Agent *(self-verify)* |
| **Gate 3 — Integration, Live Wire & E2E Smoke** | `scripts/test_e2e.sh` (Go integration leg): real `ws-daemon` (ephemeral port + isolated `$PORTMAP_HOME`) + real `ws` CLI round-trips, `fsnotify` disk-edit broadcast, `/health` stale-daemon detection, `WS_AUTH_TOKEN` non-loopback rejection, multi-process `flock` contention, offline `<50 ms` CLI budget check. | `scripts/test_e2e.sh` (Playwright leg inside `docker/ui.Dockerfile`): L3 smoke + **D22 Viewport Min/Max & Transition Matrix (§4.2.1)** against real `ws-daemon` across every screen/route in scope — happy path, disconnect/stale/reconnect resync, auth rejection, Light/Dark visual-reference alignment (`docs/ui-blueprints/`), min/max edge overflow/clipping checks, and dynamic cross-class resize/orientation transitions. | Cross-check `docs/api_projection.md` + `schemas/*.schema.json` against live endpoints. | Main Agent *(or designated Verifier Sub-Agent)* |
| **Gate 3.5 — External Review *(Optional, Pre-4A)*** | Governed by shared skill `external-code-review` (`~/skills/external-code-review/`). Stage-aware lenses (`code-concurrency`, `security-threat-model`, `test-gap-spec-drift`, `cold-reader-docs`, `phase-gate-holistic`); 3-way override: `ai-studio` (pushed `dev` + copy-paste prompt → dedicated read-only **Review-Triage Sub-Agent**), `fallback` (read-only **Local Review Sub-Agent**), or `skip` (logged in `docs/worklog.md`). | Same Gate 3.5 flow for UI stages (contract drift, `WS_AUTH_TOKEN` cookie/no-`localStorage`, Light/Dark & a11y gaps, D22 multi-display & `shell/` vs. `@container` boundary drift, Phase 2 iframe sandbox & UI Builder Reset/Commit fidelity). | **`cold-reader-docs` lens:** audits root `README.md`, user, dev, and agent docs for clarity, completeness, zero stale flags/ports, and cold-reader understandability. | **Lead (mode/override) + Review-Triage / Local-Review Sub-Agent** |
| **Gate 4A — UX, Functionality & Docs First Pass** | Dedicated **Gate-4 Testing Sub-Agent** executes `tests/stage_<phase>_<stage>_user_test.md` **without re-running Gate 1–3 suites** (§9.2): exercises real CLI workflows, multi-worktree/multi-terminal interaction, terse stdout ergonomics, error readability, and cold-reader execution of `README.md`, dev, and agent docs. Writes `tmp/handoff/gate4_stage_<phase>_<stage>.md`. | Same sub-agent exercises live Browser UI UX across all approved D22 display classes (explicitly spot-checking each screen's **min and max** bounds against `docs/ui-blueprints/` design references and sweeping live **continuous resize & orientation-flip transitions**), Light/Dark feel, live SSE reactivity, Phase 2 Studio / Interactive UI Builder UX, and follows user docs verbatim. | Cold-consumer execution of `README.md`, `docs/user/`, `docs/dev/`, and `docs/agent/` verbatim — logs any ambiguity, jargon, or doc friction as a fixable finding. | **Gate-4 Testing Sub-Agent** *(after Lead Pre-4A go-ahead)* |
| **Gate 4B — Lead Verification & Sign-Off** | Lead reviews Gate 4A handoff report, runs/confirms hands-on `[Human / Gate 4B]` UX checks in `tests/stage_<phase>_<stage>_user_test.md`, and signs off stage closure. On the final stage of a phase, also runs the **phase library lifecycle review** (`base_tech_spec.md` §8) and tags `phase/<N>`. | Lead confirms live browser UX across approved D22 classes (min/max visual fidelity against design references + natural, dynamic resize/orientation-flip feel) and (in Phase 2+) hands-on Interactive UI Builder / Studio feel before signing off. | Lead confirms docs read clearly for real human + agent use. | **Lead** *(blocking sign-off)* |

---

## 3. Test Suites & Directory Organization

```text
<project-root>/
├── internal/userapi/internal/
│   ├── systems/<name>/*_test.go       # Gate 2: standalone system unit tests (in-process bus, simulated peers)
│   ├── libcheck/*_test.go             # Gate 2: ws-libcheck matching & stubbed-gh unit tests
│   └── .../*_test.go                  # Gate 2: package-local unit tests (white-box & _test black-box)
├── tests/
│   ├── fixtures/                      # Committed golden JSON wire payloads, schemas & CLI stdout snapshots
│   ├── cli_golden_test.go             # Gate 2: terse plain-text (non-TTY, zero ANSI) & --json CLI golden tests
│   ├── contract_wire_test.go          # Gate 2: Go side of cross-language golden JSON round-trip tests
│   ├── portmap_wrapper_test.go        # Gate 2: scripts/portmap.sh claim/collision/release under $PORTMAP_HOME
│   ├── integration/                   # Gate 3 (build tag `-tags=integration`): live ws-daemon + CLI + flock + fsnotify
│   └── stage_<phase>_<stage>_user_test.md  # Gate 4A/4B self-contained user-experience checklists
└── ui/
    └── tests/
        ├── contract/                  # Gate 2 (Vitest L1): client, SSE projection, golden wire fixtures, correlation lifecycle
        ├── views/                     # Gate 2 (Vitest L2, jsdom): four-state views, ErrorDisplayMap fallback, keyboard/a11y, container-extreme layout & Tier-2 clamping
        └── e2e/                       # Gate 3 (Playwright L3): real ws-daemon smoke + full D22 Viewport Min/Max & Transition Matrix (§4.2.1) across every route
```

*Promoted base library (`ws-base-libs/ws-error-go`):* Tested standalone outside `<project-root>/` (`CGO_ENABLED=1 go test -race -timeout 60s ./...`, `golangci-lint run`, `test -z "$(gofmt -l .)"`) before promotion, plus an app consumer test in `tests/` verifying `errors.As` (both concrete `*wserror.Error[Code]` and non-generic `wserror.CodedError`) and `errors.Is`.

---

## 4. Mandatory Always-Tested Invariants

### 4.1 Go Core, Systems, Concurrency, Security & `ws-libcheck`
Every Gate 2/3 run pins these invariants as each phase lands:
1. **Git worktree & canonical root resolution (Phase 1):** Main checkout, linked Git worktree, bare-repo worktree layout, and non-Git directory fallback (`$PWD`) all resolve deterministically to the expected canonical root and collision-free slug.
2. **Automatic `agent_id` precedence (Phase 1):** `--agent` > `WS_AGENT_ID` > `T3CODE_THREAD_ID` > current worktree/branch > `"main"`, with optional `--parent` and `--task` propagated into JSONL envelopes.
3. **Concurrency, locking & disk watching (Phase 1):** Multi-process `flock` serialization + atomic write-temp-rename prevents torn writes on `registry.json`, `plan.md`, `events.jsonl`, `feedback.jsonl`, and `cursors.json`; `fsnotify` detects external disk edits and broadcasts SSE updates cleanly.
4. **Monotonic `seq` & per-`agent_id` cursors (Phase 1 schema / Phase 3 `ws sync`):** Sequence IDs are strictly monotonic; worker A advancing its cursor never swallows events/feedback targeted to `"*"` or worker B.
5. **Stable `plan.md` anchors (Phase 1):** Inserting lines above a task never breaks `ws plan check <id>`; missing ID returns `PlanAnchorNotFound`, ambiguous slug returns `PlanAnchorAmbiguous`.
6. **Terse CLI stdout & golden output (Phase 1):** Non-TTY stdout contains zero ANSI escape codes, stays compact (1–3 lines on mutations), returns exact clickable deep links, and emits valid `snake_case` JSON under `--json`.
7. **Security & operational guards:**
   - Non-loopback `--host` without `WS_AUTH_TOKEN` fails startup with `AuthRequired` (Phase 1).
   - Non-loopback HTTP/SSE requests without valid bearer token or `HttpOnly` session cookie return HTTP `401` (Phase 1).
   - Stale daemon detection via `/health` `build_hash` mismatch warns cleanly (Phase 1).
   - `scripts/portmap.sh` claim/collision refusal/release-on-exit verified under isolated `$PORTMAP_HOME` (Phase 1).
   - Sandboxed iframe headers (`sandbox` + CSP, zero dashboard API access) on `.agent-ws/prototypes/` (Phase 2).
   - `ws config link` rejects path traversal (`../`, symlinks escaping canonical project root) with `PathEscape` (Phase 3).
8. **Layer boundaries (Phase 1+):** Go compiler rejects `cmd/` → `internal/userapi/internal/...` and sibling `.../internal/...`; `golangci-lint` `depguard` rejects `userapi/*.go` → `internal/systems/...` and cross-system behavior imports.
9. **`ws-libcheck` verdicts (Phase 1):** Local `$WS_ROOT` + stubbed `gh` JSON tests verify `VERDICT: build_new` (`exit 0`), `VERDICT: review_and_extend` (`exit 10`, including additive-PR guardrail output and accurate distinction between legacy C++23 un-suffixed repos like `ws-error` vs Go modules), and `RemoteUnavailable` (`exit 1`) when `gh` fails without `--offline`.

### 4.2 Browser UI Always-Tested List (`web_ui_tech_spec.md` §12.3)
Pinned in Vitest (L1–L2) and Playwright (L3):
- **Unknown error code → fallback presentation:** `ErrorDisplayMap` resolves every known `PascalCase` code and renders the fallback arm with copyable `correlation_id` and detail disclosure for unknown codes; degraded banners wrap cleanly on narrow (`360px`) and short-height (`<=500px`) viewports without pushing workspace content off-screen or clipping the copyable `correlation_id` (`web_ui_tech_spec.md` §11.3).
- **Disconnect → stale indicator → reconnect → re-snapshot:** SSE disconnect surfaces a visible `degraded` stale banner; reconnect triggers `GET ./api/snapshot` + monotonic `seq` deduplication with zero duplicate rows.
- **Every view's four states:** Project Index (`/`), Live Feed (`#/feed`), Markdown Plan (`#/plan`), and Phase 2+ Studio / Interactive UI Builder views render `loading`, `empty`, `error`, and `content` states from contract fixtures.
- **Command timeout → terminal state → retry affordance:** Verified deterministically with `vi.useFakeTimers()` (no real waiting).
- **Config fail-loud & viewport-safe Tier-2 clamping (`§14`):** When `config/ui.json` is introduced, invalid Tier 1 keys surface a visible degraded-config banner; Tier-2 geometry/density preferences clamp safely per display class so saved desktop widths/density never break narrow splits or drop tap targets below `44×44px`.
- **Layer & visual invariants:** Biome `noRestrictedImports` enforces `views/` ↛ `client/`, `ui-kit/` → `types/` only, `client/` ↛ `state/`/`views/`; `shell/` owns viewport-class macro layout & cross-class structural transitions while `views/` and `ui-kit/` adapt via `@container` and design tokens (never scattered viewport media queries or UA sniffing; `§4` rule 8); Light + Dark themes meet WCAG 2.2 AA keyboard navigation and focus rings; zero tokens stored in `localStorage`.
- **Min & max edge fidelity per screen and display class (`§10.6`, `§12.3`):** Every route/screen in scope (`/`, `#/feed`, `#/plan`, and Phase 2+ `#/studio/...`) renders with zero unintended horizontal overflow (`scrollWidth <= clientWidth`), no clipped or occluded primary controls, and visual-reference alignment (`docs/ui-blueprints/<screen-slug>/`) at **both** the minimum and maximum bounds of every approved D22 class (§4.2.1), plus container-extreme L2 layout checks on reusable views and `ui-kit/` components.
- **Dynamic cross-class transitions (`§7.3`, `§10.6`, `§12.3`):** Programmatically resizing and rotating across adjacent approved D22 boundaries (`1 ↔ 2 ↔ 3a ↔ 3b ↔ 4` and landscape ↔ portrait) while a view is active (including with an open overlay, active agent filter, or unsaved input/layout draft) preserves route context, scroll anchor, unsaved drafts, open overlay content, and keyboard focus with zero boundary dead-zone errors or layout flicker.
- **Narrow-viewport overlay & touch reachability (`§10.6`, `§12.3`):** Drawers, bottom sheets, and modals remain reachable, focus-trapped, scrollable (`overscroll-behavior: contain`), and dismissible at `360px` width; coarse-pointer views enforce `100dvh`, `env(safe-area-inset-*)`, `scrollbar-gutter: stable`, `scroll-padding`, `>=44×44px` tap targets (`>=8px` spacing), `>=16px` form inputs, zero hover-only actions/tooltips, single-pointer + keyboard alternatives for drag/resize (WCAG 2.5.7), and reflow to `320px` CSS width (WCAG 1.4.10).
- **Phase 2 Interactive UI Builder invariants:** Drag/drop (plus keyboard/single-pointer alternatives), resize, remove, swap variant, edit component part/prop, add component from palette, **Reset** (restores exact baseline with zero stale edits), and **Commit** (persists updated layout JSON + emits `layout.committed` event/feedback diff to agent).

#### 4.2.1 Viewport Min/Max & Transition Matrix (`web_ui_tech_spec.md` D22 & D19)
*(Derived from the ratified D22 profile in `docs/project_understanding.md` §6; `docs/project_plan.md` links each screen's `docs/ui-blueprints/<screen-slug>/` visual reference and schedules these checks per stage.)*

| Display Class (D22) | Status | Viewport Rule | Min Edge (`W×H`) | Max Edge (`W×H`) | Visual & Reflow Contract |
|---|---|---|---|---|---|
| **1. Ultrawide / Large Desktop** | `Supported` | `width >= 1600px` | `1600×900` | `2560×1080` *(ultrawide cap)* | `max-width` workspace bounds & `45–75ch` reading measures; no stretched strips |
| **2. Standard Desktop Landscape** | `Primary` | `1280–1599px` & landscape (`W >= H`) | `1280×720` | `1599×900` | Full multi-pane App Shell; no clipped headers or crushed panes at either edge |
| **3a. Split-Screen / Tablet Landscape** | `Supported` | `900–1279px` & landscape (`W >= H`) | `900×640` | `1279×800` | Horizontal-first: collapse secondary chrome, convert persistent side panels to overlay drawers |
| **3b. Tight Split / Portrait Tablet / Vertical Monitor** | `Supported` | `640–899px` (any) OR `900–1440px` portrait (`H > W`) | `640×900` | `899×900` & `1080×1920` | Vertical-first stack (covers 50% 1080p splits, T3 Code side previews, vertical monitors); zero horizontal scroll |
| **4. Mobile Web Portrait** | `Supported` | `360–639px` | `360×800` | `639×900` | Single-column flow, touch-safe bottom sheets/drawers, `>=44×44px` targets, `>=16px` inputs *(Phase 2 UI Builder: inspect/triage/narrow-safe parity; full drag/resize authoring primary on `1–3a`)* |
| **5. Short-Height Landscape** | `Supported` | `max-height: 500px` | `800×480` | `1280×500` | Unstick secondary toolbars/filter bars/footers so scrollable content retains usable height |

- **Transition sweep (L3):** Programmatically step `2560×1080 → 1600×900 → 1599×900 → 1280×720 → 1279×800 → 900×640 → 899×900 → 640×900 → 639×900 → 360×800`, plus landscape ↔ portrait (`1080×1920 ↔ 1920×1080`, `800×480 ↔ 480×800`) on every active route with an open overlay/draft, asserting zero horizontal overflow, zero dead-zone console/layout errors, and preserved route/draft/overlay/focus state.
- **Visual-reference comparison method:** Automated L3 structured bounding-box/overflow/visibility assertions (`scrollWidth <= clientWidth`, primary CTA & error-disclosure visibility, tap-target floor) paired with `docs/ui-blueprints/<screen-slug>/` visual comparison at Gate 4A/4B (optional Playwright visual baselines once a screen's blueprint locks).

### 4.3 Deliverable Documentation Clarity Checks (README, User, Dev & Agent Docs)
Checked systematically at **Gate 3.5** (`cold-reader-docs` lens) and **Gate 4A/4B** (cold-consumer walkthrough):

| Doc Surface | Location | Verified Criteria |
|---|---|---|
| **Root README** | `README.md` | Clear 60-second overview, exact prerequisites, copy-pasteable quick-start using only canonical `scripts/*` and real CLI flags/ports, accurate architecture/phase summary, zero dead links or invented flags |
| **User Docs** | `docs/user/` | Explains how a human uses `ws` (dashboard, deep links, Studio, Interactive UI Builder, 3-tier vars, troubleshooting) without leaking build/internal details; every walkthrough step is executable verbatim |
| **Developer Docs** | `docs/dev/` *(or `CONTRIBUTING.md`)* | Explains host Go + Docker UI setup, `portmap` workflow, `$WS_ROOT/ws-cache/`, canonical `scripts/*`, how to run Gates 1–3 locally, and how to add a system/view/contract test cleanly |
| **Agent Docs & CLI Help** | `docs/agent/`, `AGENTS.md`, `ws --help`, `ws-libcheck --help` | Terse, unambiguous trigger rules, exact flags/exit codes/stdout shapes, override env vars (`WS_DIR`, `WS_AGENT_ID`, `WS_BASE_URL`), token-minimal usage rules, and `ws-libcheck` additive-PR policy — readable cold by any provider |

---

## 5. Latency, Resource & Bundle Budgets (`base_tech_spec.md` §13)

| Dimension | Target Budget | CI Assertion Ceiling (Headroom) | Verified At |
|---|---|---|---|
| Offline `ws status` / `ws plan check` (direct `flock` flat-file fallback) | `< 50 ms` p95 | `< 200 ms` per invocation (regression guard) | Gate 3 (`tests/integration/`) |
| SSE disconnect → reconnect → snapshot consistency (local loopback) | `< 1 s` | `< 5 s` | Gate 3 (Playwright L3) |
| Client-side Live Feed ring buffer | `1,000` events max (bounded) | Exact cap asserted in Vitest L1 | Gate 2 (Vitest L1) |
| Embedded `ui/dist/` static bundle (Phase 1 Core Spine) | Lean SPA (zero CDN/runtime deps) | Tracked in `scripts/build_ui.sh` output (target `<= 250 KB` gzipped in Phase 1; revisited when Phase 2 local `mermaid` chunk is code-split) | Gate 1 (`scripts/build_ui.sh`) |

---

## 6. Timeouts, Timeout Triage, Determinism & Isolation

### 6.1 Per-Test Timeouts & Timeout Triage Rule
Every test that can block, wait on I/O, or spin carries an explicit finite timeout (`base_tech_spec.md` §13):

| Tier / Runner | Default Timeout | Notes |
|---|---|---|
| Go Gate 2 suite (`CGO_ENABLED=1 go test -race`) | `60 s` package suite / `5 s` per-test `context.WithTimeout` | Zero wall-clock `time.Sleep` synchronization |
| Go Gate 3 integration (`-tags=integration -race`) | `90 s` package suite / `10 s` per-test `context.WithTimeout` | Live `ws-daemon` + `fsnotify` + multi-process `flock` |
| Vitest L1–L2 (`ui/vitest.config.ts`) | `testTimeout: 5000`, `hookTimeout: 5000` | Deterministic `vi.useFakeTimers()` for timers/backoff |
| Playwright L3 (`ui/playwright.config.ts`) | `timeout: 60000`, `expect.timeout: 10000`, `actionTimeout: 10000` | Full D22 Viewport Min/Max & Transition Matrix (§4.2.1) across evergreen Chromium/Firefox |

**Timeout Triage & Realism Rule:** Whenever any test hits its timeout, never blindly bump the global limit or mask it with retries:
1. **Audit hang/bug vs. tight timer first:** Inspect whether the failure is a genuine bug (deadlock, leaked goroutine, missing `ctx.Done()` check, unclosed SSE stream, dangling React promise, `fsnotify` race) vs. deterministic work legitimately exceeding a too-tight timer (e.g. cold Docker/Playwright startup or `-race` instrumentation overhead).
2. **Fix bugs and hangs first:** Any deadlock, race, or logic bug is fixed at the root cause.
3. **Document legitimate overrides explicitly:** Only when deterministic work genuinely requires more headroom, add a **documented per-test or per-suite timeout override** with its one-line rationale rather than inflating global timeouts.

### 6.2 Determinism & Parallel-Safe Isolation
- **Race detection mandatory:** Go unit and integration tests always run under `CGO_ENABLED=1 go test -race`.
- **Ephemeral ports & temp dirs:** Every test spawning `ws-daemon` binds `127.0.0.1:0` (OS-assigned ephemeral port) and uses `t.TempDir()` for `XDG_CONFIG_HOME`, target `.agent-ws/`, and temporary Git repos/worktrees.
- **Strict `portmap` isolation:** Every test exercising `scripts/portmap.sh` sets `PORTMAP_HOME="$(mktemp -d)"` so host `~/.portmap/registry.json` is never modified or polluted (`docs/services.md`).
- **Deterministic clocks:** Injectable clock interfaces (Go) and `vi.useFakeTimers()` (Vitest) govern timestamps, debounce windows, and timeouts in Gate 2 tests.

---

## 7. CI Pipeline & Trigger Matrix

Hosted CI (`.github/workflows/ci.yml`) and local developer runs invoke the **exact same canonical `scripts/*`** (zero divergent CI-only flags):

| Trigger | Canonical Commands Executed | Gates Covered |
|---|---|---|
| **Every push & PR (Fast Gate)** | `scripts/lint_go.sh`, `scripts/lint_ui.sh`, `scripts/build.sh` (`build_ui.sh` + `build_go.sh`), `scripts/test_go.sh`, `scripts/test_ui.sh` | Gates 1 & 2 |
| **PR to `main`, stage-gate & manual dispatch (Deep Gate)** | All Fast Gate jobs **plus** `scripts/test_e2e.sh` (Go `-tags=integration -race` live daemon/CLI/`flock`/`fsnotify` + Playwright L3 smoke & D22 Viewport Min/Max + Transition Matrix across every route) | Gate 3 |

---

## 8. Golden Fixtures & Cross-Language Contract Discipline

- **Shared golden wire fixtures (`tests/fixtures/wire/`):** Committed `snake_case`, RFC 3339 UTC JSON files covering `GET /health`, `GET ./api/projects`, `GET ./api/snapshot`, `POST ./api/plan/check`, SSE event envelopes (`status.updated`, `plan.task_checked`, `workspace.disk_changed`), and 3-level `ErrorDetail` responses (`recoverable`/`degraded`/`fatal`).
  - Go `tests/contract_wire_test.go` asserts marshal/unmarshal round-trip parity against `tests/fixtures/wire/`.
  - Vitest `ui/tests/contract/` asserts parser/type-guard/projection parity against the **exact same** fixture files.
  - Any wire change must update `docs/api_projection.md`, `schemas/*.schema.json`, Go structs, TS types, and golden fixtures in the same change.
- **Golden CLI stdout fixtures (`tests/fixtures/cli/`):** Pin exact terse non-TTY plain-text and `--json` output for `ws` and `ws-libcheck` (`VERDICT: build_new` / `VERDICT: review_and_extend`), ensuring token-minimal output never silently bloats or leaks ANSI codes.

---

## 9. Gate 3.5 External Review & Gate 4A/4B Two-Stage Handshake

### 9.1 Per-Stage Handshake (Pre-4A Pause → Gate 3.5 → Gate 4A → Gate 4B)
Gate 4 runs at the end of **every stage** via a self-contained checklist at `tests/stage_<phase>_<stage>_user_test.md` (with Gates 1–3 green as a strict precondition):

1. **Pre-4A Pause (Mandatory Stop):** Once Gates 1–3 pass for Stage `<phase>.<stage>`, the Main Agent stops, presents a concise Gates 1–3 summary, recommends the **Gate 3.5** mode, active lenses (including `cold-reader-docs` whenever README/user/dev/agent docs changed), and AI Studio thread instruction (*"Open a NEW AI Studio thread"* vs. *"Reuse Stage `<phase>.<stage>` thread"*), and waits for lead go-ahead before launching Gate 3.5 or Gate 4A.
2. **Gate 3.5 — Optional External Review (shared skill `external-code-review`):**
   - **`ai-studio`:** Version-Control Sub-Agent confirms `dev` is pushed and pins `<base_sha>..<head_sha>`; Main Agent emits the copy-paste handover prompt. Lead pastes AI Studio's response → saved verbatim to `tmp/handoff/gate3_5_stage_<phase>_<stage>_raw.md` → dedicated read-only **Review-Triage Sub-Agent** verifies every finding with `file:line` evidence into `tmp/handoff/gate3_5_stage_<phase>_<stage>_triage.md` (`ACCEPT` / `DEFER` / `REJECT`). Main Agent never triages raw review dumps directly. Accepted `BLOCKER`/`MAJOR` fixes land via targeted Task Sub-Agents through Gates 1–3 before Gate 4A starts.
   - **`fallback`:** Read-only **Local Review Sub-Agent** runs the exact same lenses and writes `tmp/handoff/gate3_5_stage_<phase>_<stage>_triage.md`.
   - **`skip`:** Logged as `Gate 3.5: Skipped (<reason>)` in `docs/worklog.md`; proceed directly to Gate 4A.
3. **Gate 4A — UX, Functionality & Docs First Pass (Dedicated Testing Sub-Agent):** After lead go-ahead (and Gate 3.5 closure/skip), a dedicated **Gate-4 Testing Sub-Agent** runs all `[Gate 4A -> 4B]` items in `tests/stage_<phase>_<stage>_user_test.md`, writes its UX + Cold-Consumer Doc Audit report to `tmp/handoff/gate4_stage_<phase>_<stage>.md`, and escalates any UX, functional, or documentation clarity defects for fix + Gate 1–3 re-verification before Gate 4B.
4. **Gate 4B — Lead Final Verification & Sign-Off:** Main Agent presents Gate 4A's report alongside `tests/stage_<phase>_<stage>_user_test.md` (including any `[Human / Gate 4B]` hands-on visual/interactive checks). The stage closes only on explicit lead sign-off recorded in `docs/worklog.md`. On the final stage of a phase, closing Gate 4B also executes the **phase library lifecycle review** (`base_tech_spec.md` §8) and tags `phase/<N>`.

### 9.2 Strict No Gate-3 Redundancy Rule (Token & Time Focus)
Gate 4A exists purely to validate **real user experience, functional ergonomics, and documentation clarity** — **never** to waste tokens or time re-running automated suites that Gates 1–3 already proved:
- **Forbidden in Gate 4A checklists:** `tests/stage_<phase>_<stage>_user_test.md` MUST NOT instruct Gate 4A to re-run `scripts/lint.sh`, `scripts/build.sh`, `scripts/test.sh`, `scripts/test_e2e.sh`, `go test`, Vitest, or Playwright. Gate 4 assumes Gates 1–3 are already green.
- **Exclusive Gate 4A focus:**
  1. **Real interactive product walkthroughs:** Running the live `ws` daemon, `ws` CLI, `ws-libcheck`, and embedded Browser UI across realistic developer/agent journeys (multi-worktree edits, live SSE updates while clicking checkboxes, Light/Dark feel, explicit min/max bound spot-checks against `docs/ui-blueprints/` across all approved D22 classes + live continuous resize & orientation-flip sweeps, error message clarity, offline fallback feel, Phase 2 Studio & Interactive UI Builder drag/drop/resize/swap/Reset/Commit UX).
  2. **Cold-consumer verification of early core stages (pre-CLI/pre-UI only):** Before the CLI/UI exist (e.g. `ws-error-go` or core `workspace` stage), Gate 4A runs as a cold consumer given only public package contracts + docs in a throwaway gitignored `tmp/sandbox/stage_<phase>_<stage>/` (`--demo` + `--interactive`) and writes a Cold-Consumer Audit of API ergonomics and doc clarity.
  3. **Verbatim documentation execution (`README.md`, user, dev, agent docs):** Following the stage's deliverable docs step-by-step without insider context to verify clarity, understandability, and zero missing steps or stale commands.

### 9.3 Self-Contained Checklist Format & Regression Carry-Forward
Every `tests/stage_<phase>_<stage>_user_test.md` contains:
- A copy-pasteable **Prerequisites & Setup** block (project root, `${VAR:-default}` env exports, required binary/service start — no Gate 1–3 test commands).
- Numbered `[ ]` steps tagged `[Gate 4A -> 4B]` or `[Human / Gate 4B]` covering happy paths, failure/recovery UX, visual/UX feel, and verbatim doc walkthroughs with explicit observable expected outcomes.
- A compact **Phase Regression Carry-Forward** section exercising core prior-stage user journeys within the same phase (from Phase 2 onward, every phase-closing Gate 4 carries forward the Core `ws` + `ws-libcheck` Smoke).

### 9.4 Phase-Level Gate 3.5 & Gate 4 Focus Matrix

| Phase | Gate 3.5 Default Policy & Lenses | Gate 4A / 4B Focus (UX, Functionality & Docs) |
|---|---|---|
| **Phase 0 — Bootstrap & Toolchain** | `skip-by-default` on pure scaffold; `cold-reader-docs` on initial `README.md` + `docs/dev/` setup guide | Cold-reader execution of `README.md` + dev setup instructions (`portmap`, Docker UI container, host Go, canonical scripts) |
| **Phase 1 — Core Spine MVP + `ws-libcheck`** | **Recommended** on `workspace` (`code-concurrency`), `transport` (`security-threat-model`, `test-gap-spec-drift`), and final Phase 1 stage (`phase-gate-holistic`, `cold-reader-docs`) | Live `ws-libcheck` against real `$WS_ROOT` + GitHub orgs; multi-worktree `ws init`/`status`/`plan check`/`url` ergonomics; offline fallback feel; stale-daemon warning; Browser UI `/` switcher, `#/feed` SSE live stream, `#/plan` interactive checkboxes, Light/Dark & D22 min/max + continuous resize/orientation UX against `docs/ui-blueprints/`, `WS_AUTH_TOKEN` flow; verbatim walkthrough of `README.md`, `docs/user/`, `docs/dev/`, and `docs/agent/` |
| **Phase 2 — Studio Lite & Interactive UI Builder** | **Recommended** on `studio` iframe sandbox (`security-threat-model`) and Interactive UI Builder layout/commit flow (`test-gap-spec-drift`, `cold-reader-docs`, `phase-gate-holistic`) | Offline Mermaid flow viewing, prompt-pack copy + image drop-zone UX, sandboxed prototype iframe isolation feel, and hands-on **Interactive UI Builder** UX (drag/drop + keyboard/single-pointer alternatives, resize, remove, swap variants, edit component parts, add components, Reset baseline fidelity, Commit diff & agent handoff clarity, D22 min/max & cross-class resize transitions against `docs/ui-blueprints/`) + updated user/agent docs |
| **Phase 3 — Interactive Steering & 3-Tier Vars** | **Recommended** on `ws config link` path-jail (`security-threat-model`), per-`agent_id` `ws sync` cursors (`code-concurrency`), and phase gate (`phase-gate-holistic`, `cold-reader-docs`) | Inline comments UX, delta-only `ws sync` across two simulated parallel agents, Copy Sync Nudge, Decisions/Contracts/Gates feel, live `dev`/`bake` slider tuning + Dirty/Bake workflow, `ws config link` safety UX + updated docs |
| **Phase 4 — Multi-Agent & Diagnostics** | **Recommended** on passive `ws hook` intake & `systemd --user` / `docker/server.Dockerfile` (`code-concurrency`, `security-threat-model`, `phase-gate-holistic`, `cold-reader-docs`) | Multi-worker strip & Review Inbox UX, file-collision & thrash alerts, soft-interrupt steer queue, `ws hook` zero-token capture, `systemd --user` install/restart ergonomics + complete final `README.md`/user/dev/agent cold-reader audit |
