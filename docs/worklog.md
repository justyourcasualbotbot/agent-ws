# agent-ws — Worklog (Doc 7)

Append-only, factual execution log for `agent-ws` (`justyourcasualbotbot/agent-ws`). Every completed task, stage gate, Gate 3.5 external review decision (including AI Studio thread state), and Gate 4A/4B sign-off appends one `---`-separated entry below.

---
## [2026-12-25] Planning Bootstrap (Docs 1–6) — Planning Complete
- **Actor:** Main Agent / Lead
- **Outcome:** SIGNED OFF
- **Summary:**
  - Staged and verified byte-for-byte parity of Doc 1 (`docs/base_tech_spec.md`, `docs/go_tech_spec.md`, `docs/typescript_tech_spec.md`, `docs/system_architecture_spec.md`, `docs/web_ui_tech_spec.md`, `docs/spec_selection.md`, `docs/services.md`).
  - Reserved persistent `portmap` ports on host (`agent-ws-daemon` → `127.0.0.1:20000`, `agent-ws-dev-ui` → `127.0.0.1:20001`).
  - Lead accepted Doc 2 (`docs/project_understanding.md`), Doc 3 (`docs/testing_spec.md`), Doc 4 (`docs/git_workflow.md`), Doc 5 (`docs/project_plan.md`), and Doc 6 (`docs/agent_workflow.md`).
  - Initialized Doc 7 (`docs/worklog.md`).
- **Gates / Checks:** Planning gate complete (Docs 1–6 accepted; zero implementation code written yet). AI Studio thread tracker: none opened yet.
- **Artifacts:** `docs/spec_selection.md`, `docs/services.md`, `docs/project_understanding.md`, `docs/testing_spec.md`, `docs/git_workflow.md`, `docs/project_plan.md`, `docs/agent_workflow.md`, `docs/worklog.md`

---
## [2026-12-25] Task 0.1.1 — Go Module, Linter, Portmap Wrapper & Entry Stubs
- **Actor:** Task Sub-Agent (`0.1.1`) / Main Agent (audit)
- **Outcome:** PASS
- **Summary:**
  - Installed host Go `go1.27.5` and `golangci-lint` `v2.16.0` (SHA-256 verified) under `~/.local/go` and `~/.local/bin`; verified empty GitHub remotes `justyourcasualbotbot/agent-ws` and `ws-base-libs/ws-error-go`.
  - Created `.gitignore`, root `deps.json` (`native_manifests` only), `go.mod`/`go.sum` (`go 1.27.0`, `toolchain go1.27.5`, `cobra v1.10.2`), `.golangci.yml` (v2 schema with `depguard` `list-mode: lax` rules), `scripts/portmap.sh` (via `~/.ops-toolkit/portmap/install.sh --into scripts/portmap.sh`), cycle-free `internal/userapi/` + `internal/userapi/internal/app/`, and `cmd/ws` + `cmd/ws-libcheck` stubs.
- **Gates / Checks:** Gate 1–2 PASS (`gofmt`, `go vet`, `golangci-lint config verify` + `run` `0 issues`, `CGO_ENABLED=0 go build -mod=readonly` for `ws` & `ws-libcheck`, `--version`/`--help`, `CGO_ENABLED=1 go test -race -timeout 60s ./cmd/... ./internal/...`).
- **Artifacts:** `tmp/handoff/0.1.1.md`, commits `8895654` (`deps: initialize Go module and root deps.json`) & `f5f4d8f` (`0.1.1: scaffold Go toolchain, linter, portmap wrapper, and entry stubs`)

---
## [2026-12-25] Task 0.1.2 — Dockerized UI Toolchain & React/Vite/TS/Biome/Vitest Scaffold
- **Actor:** Task Sub-Agent (`0.1.2`) / Main Agent (audit)
- **Outcome:** PASS
- **Summary:**
  - Built `docker/ui.Dockerfile` (`agent-ws-ui:dev`: Node `24.24.0`, pnpm `12.30.1`, git, Playwright `1.66.1` Chromium in `/ms-playwright`, arbitrary-UID safe with `PNPM_CONFIG_STORE_DIR=/pnpm-store`).
  - Scaffolded strict-ESM `ui/` (`package.json`, `pnpm-lock.yaml`, `pnpm-workspace.yaml` `allowBuilds` for `ws-error-typescript@6125847da2e3b09c8d0ee5c4a945d7641cc53d9d`, `tsconfig.json`, `biome.json` with `tailwindDirectives: true` & 3 `noRestrictedImports` layer rules, `vite.config.ts` on port `20001` with `base: './'`, `vitest.config.ts`, `playwright.config.ts`, minimal React entry & `tests/smoke.test.ts`).
- **Gates / Checks:** Gate 1–2 PASS inside Docker as host UID (`pnpm install --frozen-lockfile` warm & cold stores, `pnpm lint` 0 errors/warnings + negative/positive Biome layer checks, `pnpm build` `ui/dist/` 223,692 B / ~70 kB gzipped, `pnpm test:unit` 2/2 in 774ms, Playwright Chromium non-root launch, zero root-owned files).
- **Artifacts:** `tmp/handoff/0.1.2.md`, commits `5b5f848` (`deps: initialize UI package manifest and lockfile`) & `ccbbed6` (`0.1.2: scaffold Docker UI toolchain and React/Vite/TS/Biome/Vitest`)

---
## [2026-12-25] Task 0.1.3 — Canonical Scripts, CI Workflow, Portmap Test, Setup Docs & Gate 4 Checklist
- **Actor:** Task Sub-Agent (`0.1.3`)
- **Outcome:** PASS
- **Summary:**
  - Added `ui/embed.go` (`package ui`, `//go:embed all:dist`, `var DistFS embed.FS`) so Go builds cleanly embed `ui/dist/`.
  - Authored all 14 executable canonical scripts (`scripts/build_go.sh`, `scripts/build_ui.sh`, `scripts/build.sh`, `scripts/lint_go.sh`, `scripts/lint_ui.sh`, `scripts/lint.sh`, `scripts/format_go.sh`, `scripts/format_ui.sh`, `scripts/test_go.sh`, `scripts/test_ui.sh`, `scripts/test.sh`, `scripts/test_e2e.sh`, `scripts/dev_go.sh`, `scripts/dev_ui.sh`) using repo-relative paths, shared `GOMODCACHE` and pnpm caches, host-UID Docker execution, automatic `ui/dist/` and `agent-ws-ui:dev` bootstrapping, and `portmap` claim/release traps on `127.0.0.1:20000` (`agent-ws-daemon`) and `127.0.0.1:20001` (`agent-ws-dev-ui`).
  - Added `.github/workflows/ci.yml` (Fast Gate on every push/PR; Deep Gate `test_e2e.sh` on PR to `main` and `workflow_dispatch`), `tests/portmap_wrapper_test.go` (isolated `PORTMAP_HOME` claim/collision/release + `ui.DistFS` verification), `README.md`, `docs/dev/setup.md`, and `tests/stage_0_1_user_test.md` (cold-reader walkthrough & ergonomics checklist with zero Gate 1–3 redundancy).
- **Gates / Checks:** Gate 1–2 PASS (`./scripts/lint.sh`, `./scripts/build.sh`, `./scripts/test.sh`, `./scripts/test_e2e.sh`, fresh-clone `ui/dist/` auto-build, `dev_go.sh`/`dev_ui.sh` portmap claim & release, zero root-owned files, zero hardcoded host paths).
- **Artifacts:** `tmp/handoff/0.1.3.md`, commit `c571be0` (`0.1.3: add canonical scripts, ui embed, CI, portmap test, and setup docs`)

---
## [2026-12-25] Stage 0.1 — Gates 1–3 Verification & Gate 3.5 Decision (Initial Pass)
- **Actor:** Main Agent / Lead
- **Outcome:** PASS (Gate 3.5 Skipped)
- **Summary:**
  - Verified all Stage `0.1` Gates 1–3 cleanly from committed `dev` (`c571be0`, pushed to `origin/dev`, `main..dev`: `98b077c..c571be0`).
  - Gate 3.5 (`external-code-review`): Skipped (Phase 0 pure scaffold — lead selected `skip` at Pre-4A Pause; AI Studio thread tracker: none opened).
- **Gates / Checks:** `./scripts/lint.sh` PASS; `./scripts/build.sh` PASS (`ui/dist/` ~70 kB gzipped); `./scripts/test.sh` PASS (Go `-race` + Vitest 2/2); `./scripts/test_e2e.sh` PASS (CLI `--version`, `ui.DistFS`, Playwright Chromium render).
- **Artifacts:** `dev@c571be0`, `tests/stage_0_1_user_test.md`

---
## [2026-12-25] Stage 0.1 — Gate 4A Initial Pass (`dev@c571be0`)
- **Actor:** Gate 4A Tester
- **Outcome:** PASS *(superseded by `0.1.3-fix` & `0.1.3-memguard` — rerun scheduled on updated `HEAD`)*
- **Summary:**
  - Executed all 15/15 `[Gate 4A -> 4B]` items in `tests/stage_0_1_user_test.md` on `dev@c571be0` (0 findings, zero Gate 1–3 re-runs): cold-reader walkthrough of `README.md` & `docs/dev/setup.md`, CLI `--help`/`--version`/`--unknown-flag`, `portmap.sh` exit-3 fallback, `dev_go.sh`, and live `dev_ui.sh` + `SIGTERM` release.
- **Gates / Checks:** Gate 4A PASS (`15/15`, `git status` unchanged).
- **Artifacts:** `tmp/handoff/gate4_stage_0_1.md`

---
## [2026-12-25] Stage 0.1 — Cross-Model Review (Opus 5.6 `high`)
- **Actor:** Review Sub-Agent (`claude-opus-5-6`, `effort: high`, read-only)
- **Outcome:** CHANGES REQUESTED
- **Summary:**
  - Reviewed `98b077c..c571be0` on `dev` at Lead's request (`git status` verified unchanged before/after).
  - Surfaced 1 Blocker (`B1`: CI `WS_ROOT` inside checkout broke warm-cache `gofmt`), 6 Major (`M1–M2` `depguard` rules, `M3` unconditional `pnpm install --frozen-lockfile`, `M4` `go mod tidy -diff`, `M5` Phase 0 status note in docs, `M6` Linux `--network host` loopback dev UI), and 6 Minor (`N1–N6`).
- **Gates / Checks:** Read-only review; findings empirically reproduced in scratch copy.
- **Artifacts:** `dev@c571be0`

---
## [2026-12-25] Task 0.1.3-fix — Stage 0.1 Opus Review Fixes
- **Actor:** Task Sub-Agent (`0.1.3-fix`, `claude-sonnet-5-6`, `effort: medium`) / Main Agent (audit)
- **Outcome:** PASS
- **Summary:**
  - Applied all 13 Opus 5.6 review findings (`B1`, `M1–M6`, `N1–N6`): CI `WS_ROOT` moved to `$RUNNER_TEMP/ws` + pinned `golangci-lint` `v2.16.0` installer; `.golangci.yml` `depguard` isolation & `types/**` fixes; unconditional `pnpm install --frozen-lockfile` in all UI scripts; `go mod tidy -diff` in `lint_go.sh`; Phase 0 status notes in `README.md` & `docs/dev/setup.md`; Linux `--network host` + loopback Vite in `dev_ui.sh`; child-PID `SIGTERM`/`SIGINT` handling in `dev_go.sh`; nested `ui-kit` Biome rules; flag-aware `test_go.sh`; non-skipped `TestPortmapWrapperMissingToolExit3`; copy-pasteable `Prerequisites & Setup` in `tests/stage_0_1_user_test.md`.
- **Gates / Checks:** Local Gates 1–3 re-verified PASS on committed `bddc3c1` (`./scripts/lint.sh`, `./scripts/build.sh`, `./scripts/test.sh`, `./scripts/test_e2e.sh`); GitHub Actions CI run `5175294` on `origin/dev@bddc3c1` PASSED (`2m37s`).
- **Artifacts:** `tmp/handoff/0.1.3-fix.md`, commit `bddc3c1` (`0.1.3: fix Stage 0.1 review findings (CI cache, depguard, UI & dev scripts)`)

---
## [2026-12-25] Task 0.1.3-memguard — Docker Memory Caps
- **Actor:** Task Sub-Agent (`0.1.3-memguard`, `claude-sonnet-5-6`)
- **Outcome:** PASS
- **Summary:**
  - All 7 `docker run` sites cap `--memory`/`--memory-swap` at `${WS_MEMORY_LIMIT:-4g}`; `docker build` uses `--resource memory=` (fallback `--memory`, else none). Build steps are capped on memory only, not swap.
- **Gates / Checks:** under `memguard`: `lint.sh`, `build.sh`, `test.sh`, `test_e2e.sh` PASS; live `dev_ui.sh` 200 / SIGTERM 143 / port released.
- **Artifacts:** `tmp/handoff/0.1.3-memguard.md` (uncommitted)

---
## [2026-12-25] Stage 0.1 / Phase 0 — Fresh Gate 4A, Lead Gate 4B Sign-Off & Library Lifecycle Review
- **Actor:** Gate 4A Tester (`gemini-4-neon`, `high`) / Main Agent / Lead
- **Outcome:** SIGNED OFF (Phase 0 Closed)
- **Summary:**
  - Verified all Stage `0.1` Gates 1–3 under `memguard --need 4G` on `dev@4316b92`; GitHub Actions warm-cache CI run `5175721` on `origin/dev@4316b92` PASSED (`2m40s`).
  - Fresh Gate 4A pass on `dev@4316b92` (`tmp/handoff/gate4_stage_0_1.md`) returned `PASS` (0 findings across new `Prerequisites & Setup` block + 15/15 checks; confirmed `NetworkMode=host`, `Memory=4294967296`, `MemorySwap=4294967296`, `VITE_HOST=127.0.0.1`, clean `SIGTERM` release, zero Gate 1–3 re-runs, clean `git status`).
  - **Phase 0 Library Lifecycle Review:** `ws-error-typescript` (`v0.1.0`) is reused cleanly via `ui/package.json` + `ui/pnpm-lock.yaml`; zero project-local modules are promotion candidates yet (`ws-base-libs/ws-error-go` `v0.1.0` starts next in Stage `1.1`).
  - **Lead Gate 4B Sign-Off:** Lead explicitly signed off Stage `0.1` / Phase 0 on 2026-12-25 ("Looks good. You can sign it off and continue").
- **Gates / Checks:** Gates 1–3 PASS (`memguard --need 4G`); GitHub CI `5175721` PASS; Gate 3.5 Skipped (Phase 0 scaffold); Gate 4A PASS (`dev@4316b92`); Gate 4B SIGNED OFF.
- **Artifacts:** `tmp/handoff/gate4_stage_0_1.md`, `dev@4316b92`, Phase 0 `dev -> main` PR pending merge + `phase/0` tag

---
## [2026-12-25] Task 1.1.1b — Consume `ws-error-go@v0.1.0`
- **Actor:** Task Sub-Agent (`1.1.1b`, `claude-sonnet-5-6`)
- **Outcome:** PASS
- **Summary:**
  - Added `github.com/ws-base-libs/ws-error-go v0.1.0` (commit `c790881`, tag `b33eb0f`) to `go.mod`/`go.sum` with no `replace`; added `tests/wserror_consumer_test.go`. Completes Task `1.1.1`.
- **Gates / Checks:** under `memguard`: `lint_go.sh`, `build_go.sh`, `test_go.sh -v -run TestWSError`, `test_go.sh` PASS.
- **Artifacts:** `tmp/handoff/1.1.1.md` (uncommitted)

---
## [2026-12-25] Task 1.1.2 — `ws-libcheck` CLI & Library Checker
- **Actor:** Task Sub-Agent (`1.1.2`, `claude-sonnet-5-6`)
- **Outcome:** PASS
- **Summary:**
  - Added `internal/userapi/internal/libcheck/`, the `userapi` facade, `cmd/ws-libcheck` flags and exit codes (`0`/`10`/`1`/`2`), golden CLI tests, `docs/agent/ws-libcheck.md` and `tests/stage_1_1_user_test.md`. Bare invocation now exits `2`.
- **Gates / Checks:** under `memguard`: `lint_go.sh`, `build_go.sh`, `test_go.sh` PASS; live smoke `error/go` 10, `error/cpp23` 10, `quantum flux/go` 0.
- **Artifacts:** `tmp/handoff/1.1.2.md` (uncommitted)

---
## [2026-12-25] Task 1.1.2-fix — Gate 3.5 Review Fixes (`ws-libcheck`)
- **Actor:** Task Sub-Agent (`1.1.2-fix`, `claude-sonnet-5-6`)
- **Outcome:** PASS
- **Summary:**
  - Fixed A1-A3 and D1, D5-D8: scanned counts and `<org>/<name>` + `matched=` output, `(org, name)` keying, golden `--json` fixtures, language-word and plural handling, test gaps, README and guide.
- **Gates / Checks:** under `memguard`: `lint_go.sh`, `build_go.sh`, `test_go.sh` PASS; live smoke PASS.
- **Artifacts:** `tmp/handoff/1.1.2-fix.md` (uncommitted)

---
## [2026-12-26] Stage 1.1 — Gate 3.5, Independent Gate 4A (Neon + Opus) & Lead Gate 4B Sign-Off
- **Actor:** Gate 3.5 Reviewer (`claude-opus-5-6`, `high`) / Gate 4A Testers (`gemini-4-neon`, `high` & `claude-opus-5-6`, `high`) / Main Agent / Lead
- **Outcome:** SIGNED OFF (Stage 1.1 Closed)
- **Summary:**
  - Gate 3.5 (`local_fallback_review`, Opus 5.6 `high`) on `4de84c0..b9c2981` found `ACCEPT=3 (MAJOR=3), DEFER=8, REJECT=5, SPEC_GAP=1`; all 3 `ACCEPT` (`A1–A3`), `D1/D5–D8`, and `S1` were resolved in `f316b5a` & `ba75f95` (GitHub Actions CI `5176886` PASSED `2m43s`; post-fix Gates 1–3 PASS under `memguard --need 4G`).
  - Gate 4A (`gemini-4-neon`, `high`) on `dev@ba75f95` returned `PASS` (0 findings, 10/10 live checks + cold-reader `docs/agent/ws-libcheck.md` & `README.md`, zero Gate 1–3 re-runs).
  - Independent universal-lib review + Gate 4A (`claude-opus-5-6`, `high`) on `ws-error-go@v0.1.0` + `b9c2981..ba75f95` + `tests/stage_1_1_user_test.md` returned `PASS WITH MINOR NOTES` (`0 BLOCKER, 0 MAJOR, 11 MINOR`; `ws-error-go@v0.1.0` README example built and ran verbatim under `memguard`; 12/12 Gate 4A items PASS).
  - Applied quick text cleanups `P1` (`docs/git_workflow.md:18`), `P2` (`docs/project_plan.md:94,122`), and `U1` (`docs/agent/ws-libcheck.md:78`).
  - **Lead Decisions & Gate 4B Sign-Off (2026-12-26):** Keep Go `1.27.0` / `toolchain go1.27.5` pinned; adopt standard MIT `LICENSE` for `ws-error-go`; execute additive `ws-error-go` `v0.1.1` (`L1`, `L3`, `L4`, `L5`) now; Stage `1.1` Gate 4B **SIGNED OFF**.
- **Gates / Checks:** Gates 1–3 PASS (`memguard --need 4G`); GitHub CI `5176886` PASS; Gate 3.5 CLOSED (Opus 5.6 `high`); Gate 4A PASS (Neon `high` + Opus 5.6 `high`); Gate 4B SIGNED OFF.
- **Artifacts:** `tmp/handoff/gate3_5_stage_1_1_triage.md`, `tmp/handoff/gate4_stage_1_1.md`, `tmp/handoff/gate4_stage_1_1_opus.md`, commits `fe9d572`, `cd13fdb`, `b9c2981`, `f316b5a`, `ba75f95`

---
## [2026-12-26] Task 1.2.1 — Core `system`, `bus`, `fsutil` & `workspace` System
- **Actor:** Task Sub-Agent (`1.2.1`, `claude-sonnet-5-6`)
- **Outcome:** PASS
- **Summary:**
  - Added the `System` contract, in-process bus, file-safety primitives and `workspace` system (registry, Git root and `agent_id` resolution, debounced watcher); upgraded `ws-error-go` to `v0.1.1`.
  - `.golangci.yml`: added `workspace-isolation`; `system-types-leaf` is now strict.
- **Gates / Checks:** under `memguard --need 4G`: `lint_go.sh`, `build_go.sh`, `test_go.sh` PASS.
- **Artifacts:** `tmp/handoff/1.2.1.md` (uncommitted)

---
## [2026-12-26] Task 1.2.2 — Standalone `plan` & `sync` Systems
- **Actor:** Task Sub-Agent (`1.2.2`, `claude-sonnet-5-6`)
- **Outcome:** PASS
- **Summary:**
  - Added `plan` (ATX sections, stable task anchors, idempotent `CheckPlanTask`) and `sync` (locked `seq` JSONL appends, per-agent `cursors.json`).
  - `.golangci.yml`: added `plan-isolation` and `sync-isolation`; negative probes rejected by both.
- **Gates / Checks:** under `memguard --need 4G`: `lint_go.sh`, `build_go.sh`, `test_go.sh` PASS; `-count=5` on `plan`/`sync` PASS (93.1% / 88.6%).
- **Artifacts:** `tmp/handoff/1.2.2.md` (uncommitted)

---
## [2026-12-26] Task 1.2.3 — App Wiring, Public `userapi` & Phase 1 Offline `ws` CLI
- **Actor:** Task Sub-Agent (`1.2.3`, `claude-sonnet-5-6`)
- **Outcome:** PASS
- **Summary:**
  - Wired `workspace`, `plan` and `sync` in `internal/app`, re-exported them through `userapi`, and added `ws init`, `url`, `status`, `plan read`, `plan check` with golden text/JSON tests.
  - Added `InitRequest.Slug`, watcher-free one-shot mode, and `tests/stage_1_2_user_test.md`.
- **Gates / Checks:** under `memguard --need 4G`: `lint_go.sh`, `build_go.sh`, `test_go.sh` PASS; one-shot commands about 4 ms.
- **Artifacts:** `tmp/handoff/1.2.3.md` (uncommitted)
