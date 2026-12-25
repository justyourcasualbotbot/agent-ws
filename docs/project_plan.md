# agent-ws — Project Plan (Doc 5)

**Status:** Accepted (2026-12-25)
**Date:** 2026-12-23 *(accepted 2026-12-25)*
**Project / Repository:** `agent-ws` (`justyourcasualbotbot/agent-ws`, module `github.com/justyourcasualbotbot/agent-ws`)
**Deliverables:** `ws` (single pure-Go daemon/CLI/embedded web hub binary), `ws-libcheck` (standalone compiled Go pre-task universal-repo checker), and promoted base library `ws-base-libs/ws-error-go` (`v0.1.0`).

---

## Global Plan Invariants *(Main Agent Scheduling Reference)*

- **Self-contained executor briefs:** Every Task Sub-Agent receives ONLY its Stage Brief followed by its Task Brief (plus named `tmp/handoff/<dep>.md` files). Executor fields carry zero spec-section pointers — every required rule, path, compulsory symbol name, and gate command is inlined below.
- **Disjoint parallel surfaces:** Parallel execution is allowed ONLY where `Files touched` sets are provably disjoint (explicitly noted per stage). All other tasks serialize in dependency order.
- **Single writer to Git/GitHub:** Code-writing, Review-Triage, and Gate-4 Testing Sub-Agents never run `git` or `gh` write commands. One dedicated Version-Control Sub-Agent commits per task after Gates 1–2 pass, pushes `dev` before Gate 3.5, and tags `phase/<N>` on `main` after Gate 4B lead sign-off.
- **Lead-only repository creation (Phase 0 / Stage 1.1 prerequisites):** Before pushing `agent-ws` or promoting `ws-error-go`, the lead creates `justyourcasualbotbot/agent-ws` (block in `docs/spec_selection.md`) and `ws-base-libs/ws-error-go` (block in `docs/project_understanding.md`), verified via `git ls-remote`.
- **Mandatory `/ui-design-blueprint` gate (with chat-app offload choice):** Every UI screen locks its visual blueprint under `docs/ui-blueprints/<screen-slug>/` **before** UI screen code is implemented, and every UI stage verifies the ratified 6-band **D22** display-class matrix (`Class 2` Primary; `1, 3a, 3b, 4, 5` Supported) at min/max edges plus dynamic cross-class resize/orientation transitions. **Before triggering `ui-design-blueprint` on any blueprint task (`1.4.1`, `2.2.1`, `3.2.1`, `4.1.2`), the Main Agent MUST ask the lead whether to:** (a) start `ui-design-blueprint` directly here, or (b) emit a self-contained handoff prompt to offload a first pass to the chat app (which has the same `ui-design-blueprint` skill), then bring that first pass back here for review, refinement, locking into `docs/ui-blueprints/<screen-slug>/`, and continuation.
- **Strict Phase 1 discipline:** Flat-file and JSONL schemas are forward-compatible from Day 1, but zero Phase 2–4 routes, stubs, or UI panels exist in Phase 1.
- **Gate 3.5 & Gate 4A/4B cadence:** After Gates 1–3 pass on every stage, Main Agent stops at the **Pre-4A Pause**, offers Gate 3.5 (`external-code-review`: `ai-studio` / `fallback` / `skip`), runs Gate 4A (dedicated Testing Sub-Agent exercising real UX, interactive feel, D22 min/max & continuous resize/orientation sweeps, and verbatim `README.md`/user/dev/agent doc execution — **strictly never re-running Gate 1–3 automated suites**), and waits for Lead Gate 4B sign-off. Phase closure adds the library lifecycle review and `phase/<N>` tag.

---

# Phase 0 — Bootstrap, Host Toolchain & Repo Scaffold

*Milestone:* Host Go + `golangci-lint` v2 verified, `agent-ws` repository initialized with `.gitignore`, `deps.json` (`native_manifests`), `go.mod`, `docker/ui.Dockerfile`, `ui/` scaffold, `scripts/portmap.sh`, canonical `scripts/*`, CI workflow, and initial `README.md` + `docs/dev/setup.md` green.

## Stage `0.1` — Host Go Toolchain, Repo Bootstrap, Docker UI Scaffold, Canonical `scripts/` & CI

| Field | Value |
|---|---|
| Stage ID | `0.1` |
| Goal | Establish the buildable Go + Dockerized React/TypeScript scaffold, canonical `scripts/*` command set, `portmap` wrapper, CI workflow, and cold-reader dev setup docs. |
| Delivers | `.gitignore`, `deps.json`, `go.mod`, `go.sum`, `.golangci.yml`, `scripts/portmap.sh`, minimal compiling `cmd/ws/`, `cmd/ws-libcheck/`, `internal/userapi/`, `docker/ui.Dockerfile`, `ui/` Vite+React+TS+Tailwind+Biome+Vitest+Playwright scaffold, canonical `scripts/*`, `.github/workflows/ci.yml`, `tests/portmap_wrapper_test.go`, `README.md`, `docs/dev/setup.md`, `tests/stage_0_1_user_test.md`. |
| Depends on | Accepted Docs 1–4; host active Go release + `golangci-lint` v2 installed; lead creates `justyourcasualbotbot/agent-ws` before initial remote push. |
| Stage context | Repository `agent-ws` (`github.com/justyourcasualbotbot/agent-ws`). Two compiled pure-Go binaries (`cmd/ws/`, `cmd/ws-libcheck/`) built with `CGO_ENABLED=0` and `-mod=readonly`; Go tests run with `CGO_ENABLED=1 go test -race -timeout 60s ./...`; Gate 1 Go formatting check uses `test -z "$(gofmt -l .)"`. Shared Go cache uses `GOMODCACHE=$WS_ROOT/ws-cache/go/mod`. `go.mod` + `go.sum` is sole authoritative Go manifest; `ui/package.json` + `ui/pnpm-lock.yaml` is sole authoritative UI manifest (`PNPM_STORE_DIR=$WS_ROOT/ws-cache/pnpm`, reusing `ws-error-typescript` pinned by Git tag/SHA); root `deps.json` contains ONLY `"native_manifests": { "go": "go.mod", "ui": "ui/package.json" }` with zero duplicated pins. Go encapsulation uses `internal/userapi/` with nested `internal/userapi/internal/` (`cmd/` imports ONLY `internal/userapi`) enforced by compiler + `golangci-lint` v2 `depguard` (`version: "2"`, `list-mode: lax`). Frontend runs inside `docker/ui.Dockerfile` (Node 24 LTS, `pnpm` 12, Playwright Chromium), with Vite `base: './'`, `strictPort: true`, container port `20001` matching `portmap` (`agent-ws-dev-ui`), proxying `/p` and `/health` to `http://host.docker.internal:20000` (`agent-ws-daemon`). Biome 2.x enables `css.parser.tailwindDirectives: true` and `noRestrictedImports` layer rules (`views/` cannot import `client/`; `ui-kit/` imports `types/` only; `client/` cannot import `state/` or `views/`). `scripts/portmap.sh` is installed via `~/.ops-toolkit/portmap/install.sh --into-project` (never vendored); tests isolate `PORTMAP_HOME` in a temp dir. All paths project-root-relative; zero absolute host paths. |
| Stage gate | Gate 1: `./scripts/lint.sh && ./scripts/build.sh` clean (`build/ws` and `build/ws-libcheck` built, `ui/dist/` embedded). Gate 2: `./scripts/test.sh` passes (`tests/portmap_wrapper_test.go` + Vitest smoke). Gate 3: `scripts/test_e2e.sh` smoke check passes. Gate 3.5: `skip-by-default` (optional `cold-reader-docs` on `README.md` + `docs/dev/setup.md`). Gate 4A/4B: `tests/stage_0_1_user_test.md` cold-reader execution of `README.md` + `docs/dev/setup.md` (zero Gate 1–3 test re-runs) + Lead sign-off + `phase/0` tag. |

### Task `0.1.1` *(Parallel-safe with `0.1.2`)*

| Field | Value |
|---|---|
| Task ID | `0.1.1` |
| Goal | Initialize Go module, `.gitignore`, root `deps.json` index, `golangci-lint` v2 config, `portmap` wrapper, and compiling Go entry stubs. |
| Context | Pin the active host Go release via `go` and `toolchain` directives in `go.mod`. `.gitignore` must cover `build/`, `tmp/`, `.agent-ws/`, `go.work`, `go.work.sum`, `ui/dist/`, `ui/node_modules/`, `ui/.vite/`, `ui/playwright-report/`, `ui/test-results/`, `.env*`, `*.pem`, `*.key`, `*.crt`, `*.log`, `.DS_Store`. `.golangci.yml` uses `version: "2"`, enables `depguard`, `errcheck`, `errorlint`, `govet`, `staticcheck`, and defines `list-mode: lax` rules `userapi-isolation`, `system-isolation`, and `system-types-leaf`. Install `scripts/portmap.sh` via `~/.ops-toolkit/portmap/install.sh --into scripts/portmap.sh` (never copy `portmap.py`). Entry stubs `cmd/ws/main.go` and `cmd/ws-libcheck/main.go` import only `internal/userapi` and print version/usage cleanly. |
| Inputs | Host Go + `golangci-lint` v2 installed; `~/.ops-toolkit/portmap/install.sh` available. |
| Outputs | `.gitignore`, `deps.json`, `go.mod`, `go.sum`, `.golangci.yml`, `scripts/portmap.sh`, `internal/userapi/app.go`, `internal/userapi/types.go`, `internal/userapi/internal/app/app.go`, `cmd/ws/main.go`, `cmd/ws-libcheck/main.go`. |
| Files touched | `.gitignore`, `deps.json`, `go.mod`, `go.sum`, `.golangci.yml`, `scripts/portmap.sh`, `internal/userapi/app.go`, `internal/userapi/types.go`, `internal/userapi/internal/app/app.go`, `cmd/ws/main.go`, `cmd/ws-libcheck/main.go`. |
| Steps | 1. Verify active Go and `golangci-lint` v2 on host and create `.gitignore` before any other file. 2. Write root `deps.json` containing `"native_manifests": { "go": "go.mod", "ui": "ui/package.json" }` and zero duplicated pins. 3. Initialize `go.mod` (`module github.com/justyourcasualbotbot/agent-ws`) with pinned `go` and `toolchain` directives and add `github.com/spf13/cobra`. 4. Write `.golangci.yml` (v2 schema) with `depguard` boundary rules for `internal/userapi/` and `internal/userapi/internal/systems/`. 5. Run `~/.ops-toolkit/portmap/install.sh --into scripts/portmap.sh` to install `scripts/portmap.sh`. 6. Create cycle-free `internal/userapi/internal/app/app.go` (owning `Status`, `ErrorCode`, `New()`), `internal/userapi/app.go` (aliasing `AppStatus`, `AppErrorCode`, `App`, `New()`), `internal/userapi/types.go`, and thin `cmd/ws/main.go` + `cmd/ws-libcheck/main.go` stubs. |
| Tests | `test -z "$(gofmt -l .)"`, `go vet ./...`, `golangci-lint run`, `CGO_ENABLED=0 go build -mod=readonly -o build/ws ./cmd/ws`, `CGO_ENABLED=0 go build -mod=readonly -o build/ws-libcheck ./cmd/ws-libcheck`, `CGO_ENABLED=1 go test -race -timeout 60s ./...`. |
| Depends on | None. |
| Handoff note | Write `tmp/handoff/0.1.1.md` with exact pinned Go version, `golangci-lint` version, and verified `build/ws` + `build/ws-libcheck` exit output. |

### Task `0.1.2` *(Parallel-safe with `0.1.1`)*

| Field | Value |
|---|---|
| Task ID | `0.1.2` |
| Goal | Create the Dockerized frontend toolchain (`docker/ui.Dockerfile`) and strict-ESM React/TypeScript/Vite/Tailwind/Biome/Vitest/Playwright scaffold under `ui/`. |
| Context | Node 24 LTS + `pnpm` 12 + `git` + Playwright Chromium inside `docker/ui.Dockerfile` mounting `$WS_ROOT/ws-cache/pnpm` as `PNPM_STORE_DIR`. `ui/package.json` pins exact versions (no `^`/`~` ranges) for `react`, `react-dom`, `zustand`, `lucide-react`, `react-markdown`, `remark-gfm`, `ws-error-typescript` (`git+https://github.com/ws-base-libs/ws-error-typescript.git#6125847da2e3b09c8d0ee5c4a945d7641cc53d9d`, with `pnpm.onlyBuiltDependencies` allowing `ws-error-typescript` so its `prepare` `tsc` script builds `dist/`), and devDependencies (`vite`, `@vitejs/plugin-react`, `tailwindcss`, `@tailwindcss/vite`, `typescript`, `@types/node`, `@types/react`, `@types/react-dom`, `@biomejs/biome`, `vitest`, `jsdom`, `@testing-library/react`, `@testing-library/jest-dom`, `@playwright/test`). `ui/tsconfig.json` enables `strict`, `noUncheckedIndexedAccess`, `exactOptionalPropertyTypes`, `noUnusedLocals`, `noUnusedParameters`, `noPropertyAccessFromIndexSignature`, `verbatimModuleSyntax`, `isolatedModules`, `ES2023`, `@/*` alias. `ui/vite.config.ts` sets `base: './'`, `strictPort: true`, default port `20001`, proxy `/p` and `/health` → `http://host.docker.internal:20000`, `assets/[name]-[hash].*`, and `sourcemap: false` in production build. `ui/vitest.config.ts` sets `environment: "jsdom"`, `testTimeout: 5000`, `hookTimeout: 5000`. `ui/playwright.config.ts` sets `timeout: 60000`, `expect.timeout: 10000`, `actionTimeout: 10000`. |
| Inputs | Docker available on host; `$WS_ROOT/ws-cache/pnpm` directory. |
| Outputs | `docker/ui.Dockerfile`, `ui/package.json`, `ui/pnpm-lock.yaml`, `ui/pnpm-workspace.yaml`, `ui/tsconfig.json`, `ui/biome.json`, `ui/vite.config.ts`, `ui/vitest.config.ts`, `ui/playwright.config.ts`, `ui/index.html`, `ui/src/main.tsx`, `ui/src/styles/index.css`, `ui/tests/smoke.test.ts`. |
| Files touched | `docker/ui.Dockerfile`, `ui/package.json`, `ui/pnpm-lock.yaml`, `ui/pnpm-workspace.yaml`, `ui/tsconfig.json`, `ui/biome.json`, `ui/vite.config.ts`, `ui/vitest.config.ts`, `ui/playwright.config.ts`, `ui/index.html`, `ui/src/main.tsx`, `ui/src/styles/index.css`, `ui/tests/smoke.test.ts`. |
| Steps | 1. Author `docker/ui.Dockerfile` (Node 24 LTS + pnpm 12 + Playwright Chromium + non-root user alignment). 2. Author `ui/package.json` with exact pins and generate `ui/pnpm-lock.yaml` inside the container using `$WS_ROOT/ws-cache/pnpm`. 3. Configure `ui/tsconfig.json`, `ui/biome.json` (`tailwindDirectives: true` + `noRestrictedImports` enforcing `views/` ↛ `client/`, `ui-kit/` → `types/` only, `client/` ↛ `state/`/`views/`), `ui/vite.config.ts`, `ui/vitest.config.ts`, and `ui/playwright.config.ts`. 4. Add minimal buildable `ui/index.html`, `ui/src/main.tsx`, `ui/src/styles/index.css`, and a passing `ui/tests/smoke.test.ts` verifying `ws-error-typescript` import. |
| Tests | Inside container: `pnpm install --frozen-lockfile`, `pnpm lint` (Biome + `tsc --noEmit`), `pnpm build` (produces `ui/dist/`), `pnpm test:unit` (Vitest smoke passes in `<5s`). |
| Depends on | None. |
| Handoff note | Write `tmp/handoff/0.1.2.md` with Docker image tag, exact pinned package versions, and verified `ui/dist/` output size. |

### Task `0.1.3`

| Field | Value |
|---|---|
| Task ID | `0.1.3` |
| Goal | Add canonical `scripts/*` wrappers, GitHub Actions CI workflow, isolated `portmap` wrapper test, initial `README.md` + `docs/dev/setup.md`, and Stage `0.1` Gate 4 checklist. |
| Context | Canonical commands used verbatim across README, briefs, checklists, and CI: `scripts/build_ui.sh`, `scripts/build_go.sh`, `scripts/build.sh`, `scripts/lint_go.sh`, `scripts/lint_ui.sh`, `scripts/lint.sh`, `scripts/format_go.sh`, `scripts/format_ui.sh`, `scripts/test_go.sh`, `scripts/test_ui.sh`, `scripts/test.sh`, `scripts/test_e2e.sh`, `scripts/dev_go.sh`, `scripts/dev_ui.sh`. `scripts/dev_go.sh` claims `agent-ws-daemon` (`127.0.0.1:20000`) and `scripts/dev_ui.sh` claims `agent-ws-dev-ui` (`127.0.0.1:20001`, forwarding `-p 127.0.0.1:20001:20001` into the UI container with `--add-host=host.docker.internal:host-gateway` and releasing via `EXIT`/`INT`/`TERM` traps). `tests/portmap_wrapper_test.go` sets `PORTMAP_HOME` to `t.TempDir()` and verifies claim, collision exit `1`/`2`, and release. `tests/stage_0_1_user_test.md` must NOT re-run Gate 1–3 test commands; it validates cold-reader execution of `README.md` and `docs/dev/setup.md`. |
| Inputs | `0.1.1` (`tmp/handoff/0.1.1.md`), `0.1.2` (`tmp/handoff/0.1.2.md`). |
| Outputs | `ui/embed.go`, `scripts/build_go.sh`, `scripts/build_ui.sh`, `scripts/build.sh`, `scripts/lint_go.sh`, `scripts/lint_ui.sh`, `scripts/lint.sh`, `scripts/format_go.sh`, `scripts/format_ui.sh`, `scripts/test_go.sh`, `scripts/test_ui.sh`, `scripts/test.sh`, `scripts/test_e2e.sh`, `scripts/dev_go.sh`, `scripts/dev_ui.sh`, `.github/workflows/ci.yml`, `tests/portmap_wrapper_test.go`, `README.md`, `docs/dev/setup.md`, `tests/stage_0_1_user_test.md`. |
| Files touched | All 20 files listed in Outputs (create). |
| Steps | 1. Add `ui/embed.go` (`//go:embed all:dist` exposing `DistFS`) so Go builds cleanly embed `ui/dist/`. 2. Author all 14 executable `scripts/*.sh` wrappers (`set -euo pipefail`, shared `GOMODCACHE=$WS_ROOT/ws-cache/go/mod` and `PNPM_STORE_DIR=$WS_ROOT/ws-cache/pnpm`, `CGO_ENABLED=0` in `build_go.sh`, `CGO_ENABLED=1 go test -race -timeout 60s ./...` in `test_go.sh`, `test -z "$(gofmt -l .)"` in `lint_go.sh`). 3. Write `.github/workflows/ci.yml` running Fast Gate (`lint.sh`, `build.sh`, `test.sh`) on every push/PR and Deep Gate (`test_e2e.sh`) on PR to `main` and manual dispatch. 4. Write `tests/portmap_wrapper_test.go` with isolated `PORTMAP_HOME`. 5. Write clear, jargon-free `README.md` and `docs/dev/setup.md` referencing only canonical `scripts/*` and real reserved ports (`20000`/`20001`). 6. Write `tests/stage_0_1_user_test.md` focused strictly on cold-reader doc walkthrough & dev ergonomics (no Gate 1–3 test re-runs). |
| Tests | `./scripts/lint.sh`, `./scripts/build.sh`, `./scripts/test.sh`. |
| Depends on | `0.1.1`, `0.1.2`. |
| Handoff note | Write `tmp/handoff/0.1.3.md` confirming all canonical scripts pass, `build/ws` embeds `ui/dist/`, and `README.md` + `docs/dev/setup.md` are ready for Gate 4A cold-reader verification. |

---

# Phase 1 — Core Spine MVP + `ws-libcheck`

*Milestone (`v0.1.0`):* Promoted `ws-base-libs/ws-error-go` (`v0.1.0`), standalone `ws-libcheck` CLI, and live `ws` single binary (`daemon`, `init`, `url`, `status`, `plan read/check`, `<50 ms` offline `flock` fallback, `fsnotify`, `/health` build-hash check, `WS_AUTH_TOKEN` non-loopback guard, embedded React/TS/Tailwind/Zustand UI with `/`, `#/feed`, `#/plan`, D22 min/max & transition verified, plus complete Phase 1 `README.md`/user/dev/agent docs). **Zero Phase 2–4 stubs, routes, or UI panels.**

## Stage `1.1` — `ws-error-go` Base Library & Standalone `ws-libcheck` CLI

| Field | Value |
|---|---|
| Stage ID | `1.1` |
| Goal | Create, verify, and promote `github.com/ws-base-libs/ws-error-go` (`v0.1.0`), then deliver the standalone `ws-libcheck` pre-task universal-repo checker CLI. |
| Delivers | Standalone out-of-tree `ws-error-go` promoted & tagged `v0.1.0` and required in `go.mod`, `tests/wserror_consumer_test.go`, `internal/userapi/internal/libcheck/`, wired `cmd/ws-libcheck/main.go`, golden CLI fixtures (`tests/fixtures/cli/libcheck_*.txt`, `tests/fixtures/cli/libcheck_*.json`), `docs/agent/ws-libcheck.md`, `tests/stage_1_1_user_test.md`. |
| Depends on | `0.1` closed; lead created empty repo `ws-base-libs/ws-error-go` (verified via `git ls-remote`). |
| Stage context | `ws-error-go` is developed in a standalone workshop directory **outside `<project-root>/`** (never inside `agent-ws/` and never wired via a committed `replace` directive). Module path `github.com/ws-base-libs/ws-error-go`, package `wserror`, stdlib only. Exports `CodedError` (`error`, `ErrorCode() string`, `ErrorMessage() string`, `ErrorSource() string`), `Error[Code ~string]` (`Code`, `Message`, `Source`, `Cause error`), and generic `New[Code ~string]` / `Wrap[Code ~string]` returning `error` (never typed-nil). `ws-libcheck` scans `$WS_ROOT/{ws-libs,ws-workspaces,ws-sandboxes}` and live GitHub orgs via `gh repo list <org> --limit 200 --json name,description,url,repositoryTopics` (unless `--offline`). Accurately distinguishes legacy un-suffixed C++23 repos (`ws-error`, `ws-eventbus`, `ws-config`) from Go/TS/other languages. Exit codes: `0` (`VERDICT: build_new`), `10` (`VERDICT: review_and_extend` + standing guardrail `RULE: review and extend via additive backward-compatible PR; do not delete existing APIs unless explicitly instructed; flag major issues`), `1` (`RemoteUnavailable` or runtime error), `2` (`InvalidQuery` / bad flags). Non-TTY stdout carries zero ANSI codes; `--json` outputs `snake_case` JSON. |
| Stage gate | Gate 1: `./scripts/lint_go.sh && ./scripts/build_go.sh`. Gate 2: `./scripts/test_go.sh` (consumer test + `libcheck` unit & golden CLI tests). Gate 3: live `ws-libcheck` invocation check against `$WS_ROOT` + `gh` orgs. Gate 3.5: optional (`test-gap-spec-drift`, `cold-reader-docs`). Gate 4A/4B: `tests/stage_1_1_user_test.md` live `ws-libcheck` ergonomics & verbatim `docs/agent/ws-libcheck.md` walkthrough. |

### Task `1.1.1`

| Field | Value |
|---|---|
| Task ID | `1.1.1` |
| Goal | Implement and standalone-verify `ws-error-go` out-of-tree, promote as `v0.1.0` via Version-Control Sub-Agent, require in `go.mod`, and verify with an app consumer test. |
| Context | Standalone workshop directory outside `<project-root>/` (e.g. `../ws-error-go-workshop/`). Module `github.com/ws-base-libs/ws-error-go`, package `wserror`, stdlib only. `Error()` formats deterministically without trailing colons when optional fields are empty; `Unwrap()` returns `Cause`; `New`/`Wrap` always return `error` (never typed-nil `*Error[Code]`). After Version-Control Sub-Agent pushes & tags `v0.1.0`, update `go.mod` + `go.sum` in a manifest-only commit and remove the standalone workshop directory. |
| Inputs | `0.1.3` closed; empty remote `github.com/ws-base-libs/ws-error-go` verified. |
| Outputs | Promoted `github.com/ws-base-libs/ws-error-go@v0.1.0`; updated `go.mod`, `go.sum`; created `tests/wserror_consumer_test.go`. |
| Files touched | `go.mod`, `go.sum`, `tests/wserror_consumer_test.go` *(plus standalone out-of-tree workshop files promoted to `ws-base-libs/ws-error-go`)*. |
| Steps | 1. Author standalone out-of-tree `ws-error-go` (`go.mod`, `error.go`, `error_test.go`, `README.md`) implementing `CodedError`, `Error[Code ~string]`, `New`, `Wrap`, `Error()`, `Unwrap()`, and `CodedError` accessors. 2. Run standalone `test -z "$(gofmt -l .)"`, `go vet ./...`, `golangci-lint run`, and `CGO_ENABLED=1 go test -race -timeout 60s ./...`. 3. Hand off to Version-Control Sub-Agent to push & tag `v0.1.0` on `ws-base-libs/ws-error-go` and delete the workshop directory. 4. Require `github.com/ws-base-libs/ws-error-go@v0.1.0` in root `go.mod` + `go.sum` and add `tests/wserror_consumer_test.go` verifying concrete `errors.As`, non-generic `CodedError` `errors.As`, `errors.Is`, and no typed-nil returns. |
| Tests | Standalone `ws-error-go` suite + `./scripts/lint_go.sh && ./scripts/test_go.sh`. |
| Depends on | `0.1.3`. |
| Handoff note | Write `tmp/handoff/1.1.1.md` with promoted `v0.1.0` SHA and exact exported signatures of `package wserror`. |

### Task `1.1.2`

| Field | Value |
|---|---|
| Task ID | `1.1.2` |
| Goal | Implement `internal/userapi/internal/libcheck/` and `cmd/ws-libcheck/main.go`, golden CLI fixtures, agent guide, and Stage `1.1` Gate 4 checklist. |
| Context | CLI flags: `--capability <keywords>` (required), `--lang <token>` (required: `go`, `typescript`, `cpp23`, `embedded-c`, `embedded-cpp20`, `python`), `--orgs` (default `ws-base-libs,ws-workspaces,ws-sandboxes`), `--ws-root` (default `$WS_ROOT` or `~/ws`), `--offline`, `--json`. Error codes (`LibCheckErrorCode`): `RemoteUnavailable` (`degraded`), `InvalidQuery` (`recoverable`). Inject a `RepoLister` interface so Gate 2 tests stub `gh` JSON output deterministically without network access. Re-export `LibCheckRequest`, `LibCheckReport`, and `RunLibCheck(ctx, req)` cleanly through `internal/userapi/` so `cmd/ws-libcheck/main.go` never imports `internal/userapi/internal/...`. |
| Inputs | `1.1.1` (`tmp/handoff/1.1.1.md`). |
| Outputs | `internal/userapi/internal/libcheck/types.go`, `internal/userapi/internal/libcheck/errors.go`, `internal/userapi/internal/libcheck/checker.go`, `internal/userapi/internal/libcheck/checker_test.go`, `internal/userapi/libcheck.go`, `cmd/ws-libcheck/main.go`, `tests/fixtures/cli/libcheck_build_new.txt`, `tests/fixtures/cli/libcheck_review_extend.txt`, `tests/fixtures/cli/libcheck_build_new.json`, `tests/fixtures/cli/libcheck_review_extend.json`, `tests/libcheck_golden_test.go`, `docs/agent/ws-libcheck.md`, `tests/stage_1_1_user_test.md`. |
| Files touched | All 11 files listed in Outputs (create/update). |
| Steps | 1. Implement `libcheck` local `$WS_ROOT` scanner, `gh repo list` adapter behind `RepoLister`, language-aware capability matcher (correctly identifying legacy un-suffixed C++23 repos), and terse text + `snake_case` JSON formatters. 2. Expose `RunLibCheck` through `internal/userapi/libcheck.go` and wire `cobra` flags + exit codes (`0`/`10`/`1`/`2`) in `cmd/ws-libcheck/main.go`. 3. Add unit tests (`checker_test.go`) and golden stdout/JSON tests (`tests/libcheck_golden_test.go`, zero ANSI non-TTY). 4. Write concise `docs/agent/ws-libcheck.md` and `tests/stage_1_1_user_test.md` (live `$WS_ROOT` + GitHub check, no Gate 1–3 re-runs). |
| Tests | `./scripts/lint_go.sh && ./scripts/build_go.sh && ./scripts/test_go.sh`. |
| Depends on | `1.1.1`. |
| Handoff note | Write `tmp/handoff/1.1.2.md` with verified `build/ws-libcheck` CLI contract and live match output. |

---

## Stage `1.2` — Core Go Spine (`bus`, `system`, `workspace`, `plan`, `sync`) & Offline `<50 ms` CLI

| Field | Value |
|---|---|
| Stage ID | `1.2` |
| Goal | Implement the in-process bus, `System` contract, `workspace`, `plan`, and `sync` systems, hidden `app` wiring, and Phase 1 offline/core `ws` CLI commands (`init`, `url`, `status`, `plan read`, `plan check`). |
| Delivers | `internal/userapi/internal/system/`, `internal/userapi/internal/bus/`, `internal/userapi/internal/systems/{workspace,plan,sync}/`, wired `internal/userapi/internal/app/` + `internal/userapi/`, `cmd/ws/` Phase 1 core subcommands, golden CLI fixtures (`tests/fixtures/cli/ws_*.txt`), `tests/cli_golden_test.go`, `tests/stage_1_2_user_test.md`. |
| Depends on | `1.1` closed. |
| Stage context | Systems live under `internal/userapi/internal/systems/<name>/` with `types/` (leaf data + `PascalCase` error codes) and `internal/` (compiler-hidden helpers). Sibling systems may import ONLY another system's `types/` package — never sibling behavior or `internal/app` (enforced by `.golangci.yml` `depguard`). Every `System` implements `Initialize(ctx, configPath, userOverridesJSON) error`, `Start(ctx) error`, `Stop(ctx) error` (bounding `wg.Wait()` against `ctx.Done()`, returning `SystemErrStopFailed` wrapping `ctx.Err()` on timeout), `Name()`, `Version()`, `Health() HealthStatus`. Wire/flat-file schemas use `snake_case` JSON, RFC 3339 UTC `time.Time`, lowercase dot-case past-tense events (`workspace.initialized`, `workspace.disk_changed`, `plan.task_checked`, `status.updated`), imperative `PascalCase` commands (`InitWorkspace`, `ReadPlan`, `CheckPlanTask`, `PostStatus`), and 3-level `ErrorSeverity` (`recoverable`, `degraded`, `fatal`). `App.Status()` aggregates system health from bus-observed events only. Global registry lives at `$XDG_CONFIG_HOME/ws/registry.json` (`~/.config/ws/registry.json`) with collision-free slugs (`<base>`, `<base>-2`, …). Per-project dir defaults to `.agent-ws/` (overridable via `--dir` / `WS_DIR`) containing `plan.md`, `events.jsonl`, `feedback.jsonl`, `cursors.json` (zero Phase 2–4 dirs created in Phase 1). Canonical root resolves via `git rev-parse --path-format=absolute --git-common-dir` (handling main checkouts, linked worktrees, bare worktrees, fallback `$PWD`). `agent_id` resolves in order: `--agent` → `WS_AGENT_ID` → `T3CODE_THREAD_ID` → worktree/branch → `"main"`. File writes use `flock` + atomic temp-file-and-rename. Zero Phase 2–4 commands or stubs. |
| Stage gate | Gate 1: `./scripts/lint_go.sh && ./scripts/build_go.sh`. Gate 2: `./scripts/test_go.sh` (all standalone system tests, worktree/identity/`flock`/`fsnotify`/anchor/cursor/golden-CLI tests). Gate 3: multi-worktree & multi-process `flock` smoke. Gate 3.5: **Recommended** (`code-concurrency`, `test-gap-spec-drift`). Gate 4A/4B: `tests/stage_1_2_user_test.md` live CLI + multi-worktree ergonomics (no Gate 1–3 re-runs). |

### Task `1.2.1`

| Field | Value |
|---|---|
| Task ID | `1.2.1` |
| Goal | Implement `system`, lightweight in-process `bus`, and `workspace` system (`registry.json`, Git worktree root, `agent_id`, `flock` + atomic writes, `fsnotify`) with standalone unit tests. |
| Context | Add `github.com/fsnotify/fsnotify` and `golang.org/x/sys` to `go.mod` + `go.sum` (manifest-only commit first or dedicated dependency step per git workflow). `bus` uses bounded per-subscriber channels (`workspace` 64, `plan` 64, `sync` 256, `transport` 256), serial per-system dispatch loops, non-recursive `Publish`, and boundary `recover()` converting panics into `HealthFailed`. `workspace` wraps `flock`, atomic write-temp-rename, `fsnotify` with 100ms debounce, canonical Git worktree root resolution, `agent_id` precedence, and `$XDG_CONFIG_HOME/ws/registry.json`. Error codes (`WorkspaceErrorCode`): `NotInitialized`, `SlugNotFound`, `LockTimeout`, `IOFailed`, `PathEscape`. Update `.golangci.yml` with per-system `depguard` rules for `workspace`. |
| Inputs | `1.1.2` (`tmp/handoff/1.1.2.md`). |
| Outputs | `go.mod`, `go.sum`, `.golangci.yml`, `internal/userapi/internal/system/system.go`, `internal/userapi/internal/bus/bus.go`, `internal/userapi/internal/bus/bus_test.go`, `internal/userapi/internal/fsutil/fsutil.go`, `internal/userapi/internal/fsutil/fsutil_test.go`, `internal/userapi/internal/systems/workspace/types/types.go`, `internal/userapi/internal/systems/workspace/types/errors.go`, `internal/userapi/internal/systems/workspace/internal/gitroot.go`, `internal/userapi/internal/systems/workspace/internal/registry.go`, `internal/userapi/internal/systems/workspace/workspace_system.go`, `internal/userapi/internal/systems/workspace/workspace_system_test.go`. |
| Files touched | All 14 files listed in Outputs. |
| Steps | 1. Upgrade `ws-error-go` to `v0.1.1` and add `fsnotify` and `golang.org/x/sys` to `go.mod`/`go.sum`. 2. Implement `system.System`, `Health`, `HealthStatus`, `SystemErrorCode`, and `bus.Bus` with `Event`/`Command` envelopes, `ErrorSeverity`/`ErrorDetail`, bounded queues, panic recovery, and unit tests. 3. Implement shared low-level `internal/userapi/internal/fsutil/` (POSIX `flock` with context/timeout, atomic temp-file-and-rename, and symlink-safe path-jail confinement) with unit tests. 4. Implement `workspace` system: Git worktree root resolver (main, linked worktree, bare worktree, non-Git fallback), `agent_id` resolver (`--agent` → `WS_AGENT_ID` → `T3CODE_THREAD_ID` → branch → `"main"`), `registry.json` collision-free slug management, and debounced `fsnotify` watcher publishing `workspace.disk_changed`. 5. Add `.golangci.yml` sibling `depguard` rules and comprehensive race-clean unit tests using `t.TempDir()`. |
| Tests | `./scripts/lint_go.sh && ./scripts/test_go.sh` (verify main/linked/bare/non-Git worktrees, all 5 `agent_id` precedence levels, concurrent `flock`, and `fsnotify` external edit detection). |
| Depends on | `1.1.2`. |
| Handoff note | Write `tmp/handoff/1.2.1.md` with exact `bus`, `system`, and `workspace/types` exported APIs and storage lock helpers. |

### Task `1.2.2`

| Field | Value |
|---|---|
| Task ID | `1.2.2` |
| Goal | Implement standalone `plan` (`plan.md` stable anchors & section reads) and `sync` (append-only `events.jsonl`/`feedback.jsonl` with monotonic `seq` and per-`agent_id` `cursors.json`) systems with unit tests. |
| Context | `plan` parses Markdown headings (GitHub-style normalized slugs) and checkable tasks with explicit inline IDs (`- [ ] [T1.1] ...` or `<!-- id: t1-1 -->`, falling back to normalized task-text slug). Line insertions above a task never break `CheckPlanTask(id, checked, note)`. Error codes (`PlanErrorCode`): `PlanNotFound`, `PlanAnchorNotFound`, `PlanAnchorAmbiguous`. `sync` appends monotonic-`seq` `snake_case` RFC 3339 UTC records `{seq, ts, project_id, agent_id, parent_agent, task_id, target_agent, kind, payload}` to `events.jsonl` and `feedback.jsonl` and manages `.agent-ws/cursors.json` per `agent_id` so advancing worker A's cursor never consumes updates for `"*"` or worker B. Error codes (`SyncErrorCode`): `InvalidEnvelope`, `CursorFailed`. Update `.golangci.yml` with per-system `depguard` rules for `plan` and `sync`. |
| Inputs | `1.2.1` (`tmp/handoff/1.2.1.md`). |
| Outputs | `.golangci.yml`, `internal/userapi/internal/systems/plan/types/types.go`, `internal/userapi/internal/systems/plan/types/errors.go`, `internal/userapi/internal/systems/plan/plan_system.go`, `internal/userapi/internal/systems/plan/plan_system_test.go`, `internal/userapi/internal/systems/sync/types/types.go`, `internal/userapi/internal/systems/sync/types/errors.go`, `internal/userapi/internal/systems/sync/sync_system.go`, `internal/userapi/internal/systems/sync/sync_system_test.go`. |
| Files touched | All 9 files listed in Outputs. |
| Steps | 1. Implement `plan` system (`ReadPlan` full or `--section` subtree, `CheckPlanTask` by stable anchor with optional inline note, atomic rewrite under lock, publishing `plan.task_checked` / `plan.updated`). 2. Implement `sync` system (`PostStatus` appending `status.updated` to `events.jsonl`, `ReadEvents` snapshot/since-seq, `cursors.json` read/advance per `agent_id` for `feedback_seq` and `event_seq`). 3. Add `.golangci.yml` sibling-behavior deny rules so `plan`, `sync`, and `workspace` can only import each other's `types/`. 4. Write standalone race-clean unit tests for both systems against an in-process bus (verifying stable anchors after line insertions, missing/ambiguous anchor errors, monotonic `seq`, and multi-agent cursor isolation). |
| Tests | `./scripts/lint_go.sh && ./scripts/test_go.sh`. |
| Depends on | `1.2.1`. |
| Handoff note | Write `tmp/handoff/1.2.2.md` with exact `plan/types` and `sync/types` contracts and event payloads. |

### Task `1.2.3`

| Field | Value |
|---|---|
| Task ID | `1.2.3` |
| Goal | Wire `internal/userapi/internal/app/`, public `internal/userapi/`, and Phase 1 core/offline `cmd/ws/` commands (`init`, `url`, `status`, `plan read`, `plan check`) with golden CLI tests and Stage `1.2` Gate 4 checklist. |
| Context | `internal/userapi/app.go` re-exports `CodedError`, `Error[Code]`, `AppStatus`, `AppErrorCode`, `App`, and `New()`. `internal/userapi/internal/app/` wires `workspace`, `plan`, and `sync` to `bus`, supports both long-running daemon mode and `<50 ms` one-shot offline CLI mode, and aggregates `App.Status()` from bus events only. `cmd/ws/` uses `cobra` with global flags `--dir`, `--agent`, `--parent`, `--task`, `--json`, `--host`, `--port` and subcommands `init [--slug]`, `url [target]`, `status "<msg>" [--state]`, `plan read [--section]`, `plan check <id> [note]`. Terse non-TTY stdout (1–3 lines, zero ANSI codes); errors write one concise line with code to stderr (exit `1`/`2`). `ws init` warns non-destructively if `.agent-ws/` is not gitignored. |
| Inputs | `1.2.2` (`tmp/handoff/1.2.2.md`). |
| Outputs | `internal/userapi/internal/systems/workspace/types/types.go`, `internal/userapi/internal/systems/workspace/internal/registry.go`, `internal/userapi/internal/systems/workspace/workspace_system.go`, `internal/userapi/app.go`, `internal/userapi/types.go`, `internal/userapi/internal/app/app.go`, `internal/userapi/internal/app/app_test.go`, `cmd/ws/main.go`, `cmd/ws/root.go`, `cmd/ws/cmd_init.go`, `cmd/ws/cmd_url.go`, `cmd/ws/cmd_status.go`, `cmd/ws/cmd_plan.go`, `tests/fixtures/cli/ws_init.txt`, `tests/fixtures/cli/ws_init.json`, `tests/fixtures/cli/ws_status.txt`, `tests/fixtures/cli/ws_status.json`, `tests/fixtures/cli/ws_plan_check.txt`, `tests/fixtures/cli/ws_plan_check.json`, `tests/cli_golden_test.go`, `tests/stage_1_2_user_test.md`. |
| Files touched | All 21 files listed in Outputs. |
| Steps | 1. Wire `workspace`, `plan`, and `sync` in `internal/userapi/internal/app/app.go` with reverse-order bounded `Stop(ctx)` and bus-driven `Status()`. 2. Expose Phase 1 operations & type/const re-exports in `internal/userapi/app.go` and `internal/userapi/types.go`. 3. Implement `cmd/ws/` Phase 1 offline/core commands (`init`, `url`, `status`, `plan read`, `plan check`) with terse stdout + `--json` and `WS_BASE_URL` link generation (default `http://127.0.0.1:20000`). 4. Add `tests/cli_golden_test.go` + golden fixtures verifying non-TTY zero-ANSI terse stdout and valid `snake_case` `--json`. 5. Author `tests/stage_1_2_user_test.md` (live multi-worktree CLI walkthrough, zero Gate 1–3 re-runs). |
| Tests | `./scripts/lint_go.sh && ./scripts/build_go.sh && ./scripts/test_go.sh`. |
| Depends on | `1.2.2`. |
| Handoff note | Write `tmp/handoff/1.2.3.md` with exact `userapi.App` methods and verified CLI golden outputs. |

---

## Stage `1.3` — API Projection, `transport` System (`net/http` + SSE + Auth) & Daemon CLI

| Field | Value |
|---|---|
| Stage ID | `1.3` |
| Goal | Pin the Phase 1 HTTP/SSE API projection + golden wire fixtures, build the `transport` system (`net/http` `ServeMux`, SSE hub, embedded `ui/dist/`, `WS_AUTH_TOKEN` non-loopback guard, `/health` `build_hash`), and wire `ws daemon` + online/offline CLI auto-fallback. |
| Delivers | `docs/api_projection.md`, `schemas/api_v1.schema.json`, `tests/fixtures/wire/*.json`, `tests/contract_wire_test.go`, `internal/userapi/internal/systems/transport/`, `cmd/ws/cmd_daemon.go` + online HTTP client fallback, `tests/integration/daemon_cli_test.go`, `tests/stage_1_3_user_test.md`. |
| Depends on | `1.2` closed. |
| Stage context | Phase 1 HTTP/SSE endpoints ONLY (zero Phase 2–4 routes): `GET /health` (`status`, `version`, `build_hash`, `pid`, `started_at`), `GET /api/projects` (hub switcher), `POST /api/auth/session` (exchanges `WS_AUTH_TOKEN` into `HttpOnly` `SameSite=Strict` cookie when non-loopback auth is active), `GET /p/<slug>/api/snapshot`, `POST /p/<slug>/api/status`, `POST /p/<slug>/api/plan/check` (idempotent `checked: boolean` + `correlation_id`), `GET /p/<slug>/events` (SSE with `Last-Event-ID` resume; gap emits `stream.resync_required` / instructs snapshot refresh), and static embedded `ui/dist/` served at `/` and `/p/<slug>/`. Wire contract: `snake_case` JSON, RFC 3339 UTC strings, lowercase dot-case events, `PascalCase` commands & error codes, 3-level `ErrorDetail{code, severity, message, source}`. Loopback `127.0.0.1` requires no auth; binding any non-loopback `--host` without `WS_AUTH_TOKEN` fails startup immediately with `AuthRequired` (`fatal`). `ws daemon` integrates `scripts/portmap.sh` (`agent-ws-daemon` on `127.0.0.1:20000` by default) and releases on exit. `ws` CLI checks `/health` `build_hash`, warns on `StaleDaemon`, and falls back to `<50 ms` direct `flock` flat-file I/O when daemon is offline. |
| Stage gate | Gate 1: `./scripts/lint_go.sh && ./scripts/build.sh`. Gate 2: `./scripts/test_go.sh` (`contract_wire_test.go` + `transport` unit tests). Gate 3: `./scripts/test_e2e.sh` Go integration leg (`tests/integration/daemon_cli_test.go` incl. live daemon, `fsnotify`, multi-process `flock`, 401 auth rejection, offline `<50 ms` [CI `<200 ms`] latency budget). Gate 3.5: **Recommended (critical)** (`security-threat-model`, `code-concurrency`, `test-gap-spec-drift`). Gate 4A/4B: `tests/stage_1_3_user_test.md` live daemon/SSE/curl/CLI + auth + stale-daemon UX (no Gate 1–3 re-runs). |

### Task `1.3.1`

| Field | Value |
|---|---|
| Task ID | `1.3.1` |
| Goal | Author `docs/api_projection.md`, `schemas/api_v1.schema.json`, shared golden wire fixtures under `tests/fixtures/wire/`, and Go golden round-trip contract tests. |
| Context | Single source of truth across the Go/TS seam for Phase 1. Must document every Phase 1 endpoint, command idempotency declaration, SSE event envelope, `Last-Event-ID` resync semantics, 3-level `ErrorDetail`, and `WS_AUTH_TOKEN` session cookie exchange. Fixtures under `tests/fixtures/wire/` (`health.json`, `projects.json`, `snapshot.json`, `plan_check_req.json`, `sse_status_updated.json`, `sse_plan_task_checked.json`, `error_recoverable.json`, `error_fatal.json`) will be asserted identically by Go (`tests/contract_wire_test.go`) and Vitest L1 (`ui/tests/contract/`). |
| Inputs | `1.2.3` (`tmp/handoff/1.2.3.md`). |
| Outputs | `docs/api_projection.md`, `schemas/api_v1.schema.json`, `internal/userapi/internal/systems/transport/types/types.go`, `internal/userapi/internal/systems/transport/types/errors.go`, `tests/fixtures/wire/health.json`, `tests/fixtures/wire/projects.json`, `tests/fixtures/wire/snapshot.json`, `tests/fixtures/wire/plan_check_req.json`, `tests/fixtures/wire/sse_status_updated.json`, `tests/fixtures/wire/sse_plan_task_checked.json`, `tests/fixtures/wire/error_recoverable.json`, `tests/fixtures/wire/error_fatal.json`, `tests/contract_wire_test.go`. |
| Files touched | All 13 files listed in Outputs (create). |
| Steps | 1. Write `docs/api_projection.md` and `schemas/api_v1.schema.json` pinning all Phase 1 routes, envelopes, idempotency, SSE resume, and error codes (`TransportErrorCode`: `PortCollision`, `AuthRequired`, `StaleDaemon`, `StreamResyncRequired`). 2. Define Go wire structs in `transport/types/types.go` (`snake_case` tags, RFC 3339 UTC `time.Time`, `*ErrorDetail`). 3. Create the 8 committed golden JSON files in `tests/fixtures/wire/`. 4. Write `tests/contract_wire_test.go` asserting strict round-trip marshal/unmarshal equality against every fixture. |
| Tests | `./scripts/lint_go.sh && ./scripts/test_go.sh` (`contract_wire_test.go` green). |
| Depends on | `1.2.3`. |
| Handoff note | Write `tmp/handoff/1.3.1.md` listing all fixture paths and exact Phase 1 API projection endpoints for Stages `1.3.2`, `1.4`, and `1.5`. |

### Task `1.3.2`

| Field | Value |
|---|---|
| Task ID | `1.3.2` |
| Goal | Implement the `transport` HTTP/SSE/embed/auth system, wire `ws daemon` + online/offline CLI client + stale-daemon check, add Gate 3 Go integration tests, and author Stage `1.3` Gate 4 checklist. |
| Context | Uses Go stdlib `net/http` `ServeMux` and `ui.DistFS` (`//go:embed`). `build_hash` injected via `-ldflags` in `scripts/build_go.sh` (defaults to `"dev"`). Per-client SSE ring buffer (256) drops slow clients and signals snapshot resync on `Last-Event-ID` gap. Non-loopback bind without `WS_AUTH_TOKEN` fails startup (`AuthRequired`); constant-time token comparison (`crypto/subtle.ConstantTimeCompare`); session cookie sets `HttpOnly`, `SameSite=Strict`, `Path=/`. Update `.golangci.yml` with `transport` `depguard` rules. Gate 3 integration tests (`//go:build integration`) bind `127.0.0.1:0` and use `t.TempDir()` + isolated `PORTMAP_HOME`. |
| Inputs | `1.3.1` (`tmp/handoff/1.3.1.md`), `1.2.3` (`tmp/handoff/1.2.3.md`). |
| Outputs | `.golangci.yml`, `scripts/build_go.sh`, `internal/userapi/internal/systems/transport/internal/auth.go`, `internal/userapi/internal/systems/transport/internal/sse.go`, `internal/userapi/internal/systems/transport/transport_system.go`, `internal/userapi/internal/systems/transport/transport_system_test.go`, `internal/userapi/internal/app/app.go`, `internal/userapi/app.go`, `cmd/ws/cmd_daemon.go`, `cmd/ws/client.go`, `cmd/ws/cmd_status.go`, `cmd/ws/cmd_plan.go`, `tests/integration/daemon_cli_test.go`, `tests/stage_1_3_user_test.md`. |
| Files touched | All 14 files listed in Outputs. |
| Steps | 1. Implement `transport` HTTP handlers, SSE hub (`Last-Event-ID` + `r.Context()` cleanup), `ui.DistFS` static serving, and fail-closed `WS_AUTH_TOKEN` auth middleware + session cookie endpoint. 2. Wire `transport` into `internal/userapi/internal/app/app.go` and inject `build_hash` via `scripts/build_go.sh`. 3. Implement `cmd/ws/cmd_daemon.go` (`start|stop|status|restart` with `scripts/portmap.sh` claim/release) and `cmd/ws/client.go` (online loopback HTTP + `/health` `build_hash` stale check + transparent `<50 ms` offline `flock` fallback). 4. Write unit tests (`transport_system_test.go`) and Gate 3 integration tests (`tests/integration/daemon_cli_test.go`: live daemon + CLI + `fsnotify` + multi-process `flock` + 401 auth + offline `<200 ms` CI latency assertion). 5. Write `tests/stage_1_3_user_test.md` (live daemon + curl SSE + CLI + auth + stale-daemon UX, no Gate 1–3 re-runs). |
| Tests | `./scripts/lint_go.sh && ./scripts/build.sh && ./scripts/test_go.sh && CGO_ENABLED=1 go test -tags=integration -race -timeout 90s ./tests/integration/...`. |
| Depends on | `1.3.1`. |
| Handoff note | Write `tmp/handoff/1.3.2.md` confirming live `/health`, `/p/<slug>/api/snapshot`, `/p/<slug>/events`, and offline fallback timings. |

---

## Stage `1.4` — Phase 1 UI Design Blueprints (`/ui-design-blueprint` — Mandatory Pre-UI Gate)

| Field | Value |
|---|---|
| Stage ID | `1.4` |
| Goal | Produce lead-approved UI/UX blueprints under `docs/ui-blueprints/` for all three Phase 1 screens before writing any UI view code. |
| Delivers | `docs/ui-blueprints/project-switcher/`, `docs/ui-blueprints/live-feed/`, `docs/ui-blueprints/markdown-plan/` (D22 display matrix layouts, component & 4-state edge inventories, Light/Dark design tokens, wireframes, and decisions/handoff prompts). |
| Depends on | `1.3.1` (`docs/api_projection.md` pinned). |
| Stage context | **Pre-blueprint choice gate:** Before invoking `ui-design-blueprint`, ask the lead whether to (a) run `ui-design-blueprint` directly here, or (b) receive a self-contained prompt (inlining the screens, API contracts, D22 matrix, theme/a11y rules, and Phase 1 scope boundary) to offload a first pass to the chat app (which has the same skill), then return the draft here for review, locking into `docs/ui-blueprints/`, and continuation. Follow the shared `ui-design-blueprint` skill strictly for every Phase 1 screen: Project Switcher (`/`), Live Feed (`/p/<slug>/#/feed`), and Markdown Plan (`/p/<slug>/#/plan`). Active ratified D22 display classes: **Class `2` (`1280–1599px` landscape) Primary**; **Classes `1` (`>=1600px`, `2560×1080` cap), `3a` (`900–1279px` landscape), `3b` (`640–899px` or `900–1440px` portrait), `4` (`360–639px` mobile portrait), `5` (`max-height: 500px` short-height landscape) Supported**. Light + Dark themes (`prefers-color-scheme` + manual toggle), WCAG 2.2 AA, `shell/` macro layout vs. `@container` view reflow, narrow-viewport error banner & copyable `correlation_id` resilience, `>=44×44px` coarse-pointer targets, `>=16px` inputs, zero Phase 2–4 panels or nav tabs. |
| Stage gate | Lead approval of all 3 blueprints in `docs/ui-blueprints/` (Gate 4B design sign-off). Zero production UI code written in this stage. |

### Task `1.4.1`

| Field | Value |
|---|---|
| Task ID | `1.4.1` |
| Goal | Author and lock `/ui-design-blueprint` specs for `project-switcher`, `live-feed`, and `markdown-plan` across all 6 D22 display classes. |
| Context | Produce complete blueprint folders (`decisions.md`, token definitions, 4-state edge-state matrices, ASCII/HTML wireframes across D22 Classes `1, 2, 3a, 3b, 4, 5`) ready to serve as Stage `1.5`'s visual reference for Gate 3–4 checks. Do NOT start `ui-design-blueprint` until the lead chooses either "run here" or "offload first pass to chat app". |
| Inputs | `1.3.1` (`docs/api_projection.md`, `tmp/handoff/1.3.1.md`). |
| Outputs | `docs/ui-blueprints/project-switcher/decisions.md`, `docs/ui-blueprints/live-feed/decisions.md`, `docs/ui-blueprints/markdown-plan/decisions.md` *(plus any blueprint HTML reality-check/token artifacts inside those three directories)*. |
| Files touched | `docs/ui-blueprints/project-switcher/**`, `docs/ui-blueprints/live-feed/**`, `docs/ui-blueprints/markdown-plan/**`. |
| Steps | 1. **Ask the lead first:** run `ui-design-blueprint` here, or output a self-contained prompt to offload the first pass to the chat app (same skill) before reviewing and continuing here. 2. If offloaded, produce the self-contained prompt (screens, `docs/api_projection.md` endpoints/states, D22 Classes `1–5`, Light/Dark + WCAG 2.2 AA, Phase 1 boundary), pause for the lead's returned first pass, then review/refine it against project constraints and write the finalized files under `docs/ui-blueprints/`. If run here, execute the `ui-design-blueprint` gated workflow directly for `project-switcher`, `live-feed`, and `markdown-plan` covering D22 Classes `1–5`, Light + Dark tokens, all four states (`loading`, `empty`, `error`, `content`), disconnected stale banner, and `WS_AUTH_TOKEN` prompt. 3. Verify zero Phase 2–4 controls or navigation placeholders appear. 4. Lock the decisions & visual references with lead sign-off. |
| Tests | Lead visual/blueprint review sign-off; verify all links and relative paths resolve cleanly. |
| Depends on | `1.3.1`. |
| Handoff note | Write `tmp/handoff/1.4.1.md` with exact locked token names, shell breakpoint boundaries, and screen layout summaries for Stage `1.5`. |

---

## Stage `1.5` — Phase 1 Embedded Browser UI (`ui/`), Full D22 E2E & Phase 1 Deliverable Docs

| Field | Value |
|---|---|
| Stage ID | `1.5` |
| Goal | Implement the Phase 1 embedded React/TS/Tailwind/Zustand dashboard UI (`/`, `#/feed`, `#/plan`), verify the full D22 Viewport Min/Max & Transition Matrix against live `ws-daemon`, embed `ui/dist/` into `build/ws`, and deliver complete Phase 1 `README.md`/user/dev/agent docs. |
| Delivers | `ui/src/{types,client,state,ui-kit,shell,views}/`, `ui/tests/{contract,views,e2e}/`, embedded `build/ws` (`v0.1.0`), `README.md`, `docs/user/getting-started.md`, `docs/dev/architecture.md`, `docs/agent/ws-cli.md`, `AGENTS.md`, `tests/stage_1_5_user_test.md`. |
| Depends on | `1.3` and `1.4` closed. |
| Stage context | Strict `ui/src/` layer boundaries enforced by Biome `noRestrictedImports`: `views/` never imports `client/`; `ui-kit/` imports `types/` only; `client/` never imports `state/` or `views/`; `shell/` is the composition root owning D22 viewport-class macro layout & cross-class transitions; `views/` & `ui-kit/` adapt via `@container` and design tokens (never scattered viewport media queries or UA sniffing). Reuses `ws-error-typescript` (`Result<T, E>`, exhaustive `ErrorDisplayMap` with mandatory fallback arm + copyable `correlation_id`). Relative URLs ONLY (`./api/...`, `./events`) + Vite `base: './'` + hash routing (`#/feed`, `#/plan`) so the UI works under `/p/<slug>/`, SSH tunnels, reverse proxies, and T3 preview panes. Snapshot-then-stream sync (`GET ./api/snapshot` + SSE `Last-Event-ID`, dedup by monotonic `seq`, capped 1,000-event ring buffer, rAF batching). Pessimistic checkbox mutations with `correlation_id` and retry on error. Zero tokens in `localStorage`. Active D22 display classes: `2` Primary (`1280×720`–`1599×900`); `1` (`1600×900`–`2560×1080`), `3a` (`900×640`–`1279×800`), `3b` (`640×900`–`899×900` & `1080×1920`), `4` (`360×800`–`639×900`), `5` (`800×480`–`1280×500`) Supported. Visual references: `docs/ui-blueprints/{project-switcher,live-feed,markdown-plan}/`. Zero Phase 2–4 routes or UI panels. |
| Stage gate | Gate 1: `./scripts/lint.sh && ./scripts/build.sh` (`ui/dist/` `<= 250 KB` gzipped, embedded into `build/ws`). Gate 2: `./scripts/test.sh` (Go + Vitest L1 contract against `tests/fixtures/wire/` + L2 4-state/a11y/container-extreme tests). Gate 3: `./scripts/test_e2e.sh` (Go integration + Playwright L3 smoke & full D22 Min/Max + Transition Sweep across `/`, `#/feed`, `#/plan`). Gate 3.5: **Recommended (phase gate)** (`phase-gate-holistic`, `cold-reader-docs`, `test-gap-spec-drift`, `security-threat-model`). Gate 4A/4B: `tests/stage_1_5_user_test.md` (live UX, D22 min/max visual spot-checks vs. `docs/ui-blueprints/`, continuous resize/orientation sweep, Light/Dark, verbatim execution of `README.md`, `docs/user/`, `docs/dev/`, `docs/agent/` — zero Gate 1–3 re-runs) + Phase 1 library lifecycle review + `phase/1` & `v0.1.0` tags. |

### Task `1.5.1`

| Field | Value |
|---|---|
| Task ID | `1.5.1` |
| Goal | Implement UI `types/`, `client/`, `state/`, `ui-kit/`, and `shell/` layers plus Vitest L1 contract tests against shared `tests/fixtures/wire/`. |
| Context | Implement strict runtime type guards in `client/` (zero unchecked `as any`), `EventSource` SSE wrapper with `AbortSignal` timeouts and exponential backoff (`vi.useFakeTimers()` testable), Zustand projection store with 1,000-event ring buffer and pending-command correlation tracking, `ErrorDisplayMap` (`satisfies Record<KnownErrorCode, Presentation>` + mandatory unknown-code fallback with copyable `correlation_id`), and `shell/` hosting D22 viewport-class layout (`1, 2, 3a, 3b, 4, 5`), Light/Dark theme toggle, degraded/disconnected banner (wrapping cleanly at `360px` & `<=500px` height), `WS_AUTH_TOKEN` session cookie prompt, error boundary, and not-found route. |
| Inputs | `1.3.1` (`docs/api_projection.md`, `tests/fixtures/wire/*`), `1.4.1` (`docs/ui-blueprints/*`). |
| Outputs | `ui/src/types/wire.ts`, `ui/src/types/errors.ts`, `ui/src/client/api.ts`, `ui/src/client/sse.ts`, `ui/src/state/store.ts`, `ui/src/ui-kit/ErrorBanner.tsx`, `ui/src/ui-kit/StateFrame.tsx`, `ui/src/ui-kit/ThemeToggle.tsx`, `ui/src/shell/AppShell.tsx`, `ui/src/shell/ErrorBoundary.tsx`, `ui/src/shell/AuthGate.tsx`, `ui/src/styles/index.css`, `ui/tests/contract/wire_contract.test.ts`, `ui/tests/contract/store_sse.test.ts`. |
| Files touched | All 14 files listed in Outputs. |
| Steps | 1. Define `ui/src/types/` matching `docs/api_projection.md` and `ws-error-typescript` (`Result<T, E>` + `ErrorDisplayMap`). 2. Implement `ui/src/client/api.ts` (relative `./api/...`, `AbortSignal` timeouts, cookie auth) and `ui/src/client/sse.ts` (relative `./events`, `Last-Event-ID`, reconnect callbacks). 3. Implement `ui/src/state/store.ts` (snapshot-then-stream, `seq` dedup, 1,000-event ring buffer, pessimistic pending-command tracking). 4. Build presentational `ui/src/ui-kit/` and `ui/src/shell/` (D22 macro layout, Light/Dark tokens from `docs/ui-blueprints/`, error boundary, `AuthGate`). 5. Write Vitest L1 contract tests asserting parity with every JSON file in `tests/fixtures/wire/`, disconnect→stale→reconnect→re-snapshot, command timeout→terminal→retry (fake timers), and unknown-code fallback. |
| Tests | `./scripts/lint_ui.sh && ./scripts/test_ui.sh` (all L1 contract tests green within `5s` per test). |
| Depends on | `1.3.1`, `1.4.1`. |
| Handoff note | Write `tmp/handoff/1.5.1.md` with exported `store`, `ui-kit`, and `shell` props/routes for Task `1.5.2`. |

### Task `1.5.2`

| Field | Value |
|---|---|
| Task ID | `1.5.2` |
| Goal | Implement Phase 1 views (`/`, `#/feed`, `#/plan`), Vitest L2 view/a11y/container-extreme tests, Playwright L3 + full D22 Min/Max & Transition Matrix E2E suite, Phase 1 deliverable docs, and Stage `1.5` Gate 4 checklist. |
| Context | Views use `@container` queries and design tokens (never viewport media queries) and render all 4 states (`loading`, `empty`, `error`, `content`). `PlanView.tsx` renders Markdown safely via `react-markdown` + `remark-gfm` (zero `dangerouslySetInnerHTML`), maps stable anchors to interactive checkboxes sending `POST ./api/plan/check` (`CheckPlanTask`, pessimistic ack + inline error retry). Playwright L3 suite (`ui/tests/e2e/`) spawns real `build/ws` on an ephemeral port with `PORTMAP_HOME` isolated, runs happy/error/disconnect/auth flows, asserts min/max edge overflow (`scrollWidth <= clientWidth`), CTA/error-disclosure visibility, and runs the full D22 cross-class transition sweep (`2560×1080 → 1600×900 → 1599×900 → 1280×720 → 1279×800 → 900×640 → 899×900 → 640×900 → 639×900 → 360×800` + landscape↔portrait `1080×1920 ↔ 1920×1080`, `800×480 ↔ 480×800`) asserting preserved route, filter/draft, overlay, and focus state. Deliverable docs must be crystal-clear and executable verbatim by a cold reader. |
| Inputs | `1.5.1` (`tmp/handoff/1.5.1.md`), `1.3.2` (`tmp/handoff/1.3.2.md`), `1.4.1` (`docs/ui-blueprints/*`). |
| Outputs | `ui/src/views/ProjectSwitcherView.tsx`, `ui/src/views/LiveFeedView.tsx`, `ui/src/views/PlanView.tsx`, `ui/src/main.tsx`, `ui/tests/views/views.test.tsx`, `ui/tests/e2e/phase1_smoke_d22.spec.ts`, `scripts/test_e2e.sh`, `README.md`, `docs/user/getting-started.md`, `docs/dev/architecture.md`, `docs/agent/ws-cli.md`, `AGENTS.md`, `tests/stage_1_5_user_test.md`. |
| Files touched | All 13 files listed in Outputs. |
| Steps | 1. Implement `ProjectSwitcherView.tsx`, `LiveFeedView.tsx` (agent filter, rAF-batched SSE feed), `PlanView.tsx` (interactive checkboxes + stable anchors), and wire hash routes in `ui/src/main.tsx`. 2. Write Vitest L2 tests (`ui/tests/views/views.test.tsx`) covering 4 states per view, unknown-code fallback, keyboard/WCAG 2.2 AA roles/labels, and `@container` extreme widths. 3. Write `ui/tests/e2e/phase1_smoke_d22.spec.ts` and finalize `scripts/test_e2e.sh` executing both Go integration and Playwright L3 + full D22 Min/Max & Transition Matrix. 4. Write/update `README.md`, `docs/user/getting-started.md`, `docs/dev/architecture.md`, `docs/agent/ws-cli.md`, and `AGENTS.md`. 5. Author `tests/stage_1_5_user_test.md` (live UX, D22 min/max spot-checks vs. `docs/ui-blueprints/`, continuous resize/orientation sweep, Light/Dark, verbatim doc execution — zero Gate 1–3 re-runs). |
| Tests | `./scripts/lint.sh && ./scripts/build.sh && ./scripts/test.sh && ./scripts/test_e2e.sh`. |
| Depends on | `1.5.1`, `1.3.2`. |
| Handoff note | Write `tmp/handoff/1.5.2.md` with bundle size (`ui/dist/`), Playwright D22 matrix summary, and Phase 1 deliverables checklist for Gate 3.5 & Gate 4A/4B. |

---

# Phase 2 — Studio Lite & Interactive Pre-Wiring UI Builder

*Milestone (`v0.2.0`):* `studio` system, locally bundled offline Mermaid flow viewer, sandboxed iframe hosting for `.agent-ws/studio/` and `.agent-ws/prototypes/`, visual reference & prompt-pack board, **Interactive Pre-Wiring UI Builder** (drag/drop, resize, remove, swap variants, edit component parts, add from palette, Reset & Commit-to-agent), `ws link`/`brief`/`artifact`/`layout` CLI commands, and Phase 2 docs.

## Stage `2.1` — `studio` System, Sandboxed Prototype Serving & Phase 2 CLI

| Field | Value |
|---|---|
| Stage ID | `2.1` |
| Goal | Build the `studio` system (refs, Mermaid flows, zero-build UI kit, sandboxed prototypes, and Interactive UI Builder layout/palette storage) and expose Phase 2 API routes and CLI commands (`ws link`, `ws brief add`, `ws artifact add`, `ws layout add/read`). |
| Delivers | Updated `docs/api_projection.md`, `schemas/api_v2_studio.schema.json`, `tests/fixtures/wire/studio_*.json`, `internal/userapi/internal/systems/studio/`, Phase 2 `transport` routes & iframe sandbox headers, `cmd/ws/` Phase 2 subcommands, security/integration tests, `tests/stage_2_1_user_test.md`. |
| Depends on | Phase 1 closed (`phase/1`). |
| Stage context | All paths inside `.agent-ws/{refs,flows,studio,prototypes}/` are strictly confined inside canonical project root (`PathEscape` on traversal/symlink escape). Prototypes served at `/p/<slug>/prototypes/<name>/` carry strict CSP (`default-src 'self' 'unsafe-inline' data: blob:; connect-src 'none'`) and are hosted inside `<iframe sandbox="allow-scripts">` (no `allow-same-origin`, zero dashboard API/cookie access). Interactive UI Builder flat files: `.agent-ws/studio/components.json` (palette of components, variants, resizable bounds, editable sub-parts/props) and `.agent-ws/studio/layouts/<screen>.json` (agent-proposed baseline + current working layout). Commands: `AddArtifact`, `LockDirection`, `SaveLayoutDraft`, `ResetLayout`, `CommitLayout` (persisting locked layout diff + appending `layout.committed` to `events.jsonl` & `feedback.jsonl`). Error codes (`StudioErrorCode`): `LayoutNotFound`, `InvalidLayoutSchema`, `ComponentNotFound`. |
| Stage gate | Gate 1: `./scripts/lint_go.sh && ./scripts/build.sh`. Gate 2: `./scripts/test_go.sh`. Gate 3: `./scripts/test_e2e.sh` (Go integration incl. prototype sandbox CSP/header + path-escape + layout Reset/Commit tests). Gate 3.5: **Recommended** (`security-threat-model`, `test-gap-spec-drift`). Gate 4A/4B: `tests/stage_2_1_user_test.md` (live CLI + deep links + sandbox isolation check, no Gate 1–3 re-runs). |

### Task `2.1.1`

| Field | Value |
|---|---|
| Task ID | `2.1.1` |
| Goal | Extend API projection/schemas/golden fixtures and implement `internal/userapi/internal/systems/studio/` with standalone unit tests. |
| Context | Covers refs/prompt-packs, `.agent-ws/flows/*.mmd`, `.agent-ws/studio/components.json`, `.agent-ws/studio/layouts/<screen>.json` (baseline snapshot, working draft, Reset revert, Commit diff emission), and safe path-confined prototype file reads. Update `.golangci.yml` with `studio` `depguard` rules. |
| Inputs | Phase 1 closed; `docs/api_projection.md`. |
| Outputs | `docs/api_projection.md`, `schemas/api_v2_studio.schema.json`, `tests/fixtures/wire/studio_layout.json`, `tests/fixtures/wire/studio_commit_event.json`, `tests/contract_wire_test.go`, `.golangci.yml`, `internal/userapi/internal/systems/studio/types/types.go`, `internal/userapi/internal/systems/studio/types/errors.go`, `internal/userapi/internal/systems/studio/studio_system.go`, `internal/userapi/internal/systems/studio/studio_system_test.go`. |
| Files touched | All 10 files listed in Outputs. |
| Steps | 1. Extend `docs/api_projection.md`, `schemas/api_v2_studio.schema.json`, and `tests/fixtures/wire/` for Studio & UI Builder endpoints/events. 2. Implement `studio` system handling `AddArtifact`, `LockDirection`, `SaveLayoutDraft`, `ResetLayout`, and `CommitLayout` under `flock` with path-jail checks. 3. Add `.golangci.yml` `depguard` rules and race-clean unit tests (Reset fidelity, Commit diff emission, `PathEscape`, `InvalidLayoutSchema`). |
| Tests | `./scripts/lint_go.sh && ./scripts/test_go.sh`. |
| Depends on | `1.5.2`. |
| Handoff note | Write `tmp/handoff/2.1.1.md` with exact `studio` schemas, error codes, and Reset/Commit diff payload shape. |

### Task `2.1.2`

| Field | Value |
|---|---|
| Task ID | `2.1.2` |
| Goal | Wire Studio HTTP/SSE/sandboxed-prototype routes in `transport`, add Phase 2 CLI subcommands (`ws link`, `ws brief add`, `ws artifact add`, `ws layout add/read`), integration tests, and Stage `2.1` Gate 4 checklist. |
| Context | `ws link` creates a local symlink/pointer for Git worktrees needing direct `.agent-ws/` access; `ws brief add --tool <name> --title "<t>"`, `ws artifact add <ref|flow|uikit|proto> <path>`, and `ws layout add/read <screen>` return exact terse clickable deep links (`/p/<slug>/#/studio/...`). Prototype HTTP responses enforce sandbox CSP headers and reject `..` / symlink escapes. |
| Inputs | `2.1.1` (`tmp/handoff/2.1.1.md`). |
| Outputs | `internal/userapi/internal/systems/transport/studio_handlers.go`, `internal/userapi/internal/systems/transport/transport_system.go`, `internal/userapi/internal/app/app.go`, `internal/userapi/app.go`, `internal/userapi/types.go`, `cmd/ws/cmd_link.go`, `cmd/ws/cmd_brief.go`, `cmd/ws/cmd_artifact.go`, `cmd/ws/cmd_layout.go`, `tests/integration/studio_test.go`, `tests/stage_2_1_user_test.md`. |
| Files touched | All 11 files listed in Outputs. |
| Steps | 1. Register Studio API routes and CSP-hardened `/p/<slug>/prototypes/<name>/` handler in `transport`. 2. Wire `studio` into `app` and `userapi`. 3. Implement `ws link`, `ws brief add`, `ws artifact add`, and `ws layout add/read` returning exact deep links. 4. Add integration tests verifying CSP/sandbox headers, path confinement, and Reset/Commit round-trip + `tests/stage_2_1_user_test.md`. |
| Tests | `./scripts/lint_go.sh && ./scripts/build.sh && ./scripts/test_go.sh && CGO_ENABLED=1 go test -tags=integration -race -timeout 90s ./tests/integration/...`. |
| Depends on | `2.1.1`. |
| Handoff note | Write `tmp/handoff/2.1.2.md` confirming all Studio endpoints and CLI deep links. |

## Stage `2.2` — Phase 2 UI Design Blueprints (`/ui-design-blueprint`)

| Field | Value |
|---|---|
| Stage ID | `2.2` |
| Goal | Lock `/ui-design-blueprint` visual references for Studio Lite views and the Interactive Pre-Wiring UI Builder before writing Phase 2 UI code. |
| Delivers | `docs/ui-blueprints/studio-board/`, `docs/ui-blueprints/flow-canvas/`, `docs/ui-blueprints/ui-builder/`. |
| Depends on | `2.1.1` closed. |
| Stage context | **Pre-blueprint choice gate:** Before invoking `ui-design-blueprint`, ask the lead whether to (a) run `ui-design-blueprint` directly here, or (b) receive a self-contained chat-app offload prompt (same skill) for a first pass before returning here to review, lock into `docs/ui-blueprints/`, and continue. Follows `ui-design-blueprint` across ratified D22 Classes `1, 2, 3a, 3b, 4, 5` (explicitly designing Interactive UI Builder full drag/drop/resize/part-edit authoring for Classes `1–3a` + inspect/triage/narrow-safe parity on Class `4`, single-pointer + keyboard alternatives for WCAG 2.5.7, Reset & Commit toolbar placement, and sandboxed prototype iframe framing). |
| Stage gate | Lead design sign-off on all 3 blueprints under `docs/ui-blueprints/`. |

### Task `2.2.1`

| Field | Value |
|---|---|
| Task ID | `2.2.1` |
| Goal | Author and lock blueprints for `studio-board`, `flow-canvas`, and `ui-builder` across all 6 D22 classes. |
| Context | Pin exact canvas grid/snapping semantics, component inspector sub-part editing layout, variant swapper, palette drawer collapse on `3a`/`3b`, and Class `4` narrow-safe read/triage view. Do NOT start `ui-design-blueprint` until the lead chooses either "run here" or "offload first pass to chat app". |
| Inputs | `2.1.1` (`docs/api_projection.md`, `tmp/handoff/2.1.1.md`). |
| Outputs | `docs/ui-blueprints/studio-board/decisions.md`, `docs/ui-blueprints/flow-canvas/decisions.md`, `docs/ui-blueprints/ui-builder/decisions.md`. |
| Files touched | `docs/ui-blueprints/studio-board/**`, `docs/ui-blueprints/flow-canvas/**`, `docs/ui-blueprints/ui-builder/**`. |
| Steps | 1. **Ask the lead first:** run `ui-design-blueprint` here, or generate a self-contained prompt to offload the first pass to the chat app (same skill) before reviewing and continuing here. 2. Execute the chosen path (emit offload prompt & ingest/review returned draft, OR run `ui-design-blueprint` directly here) for `studio-board`, `flow-canvas`, and `ui-builder` covering Light/Dark, 4 states, D22 Classes `1–5`, and WCAG 2.5.7 keyboard/single-pointer builder controls. 3. Lock finalized artifacts under `docs/ui-blueprints/` and obtain lead sign-off. |
| Tests | Lead visual/blueprint review sign-off. |
| Depends on | `2.1.1`. |
| Handoff note | Write `tmp/handoff/2.2.1.md` with locked UI Builder controls, palette/inspector layouts, and D22 behavior. |

## Stage `2.3` — Studio Lite & Interactive Pre-Wiring UI Builder Frontend + D22 E2E + Docs

| Field | Value |
|---|---|
| Stage ID | `2.3` |
| Goal | Implement Studio Lite views (`#/studio/refs`, `#/studio/flows`, `#/studio/uikit`, `#/studio/prototypes`) and the Interactive Pre-Wiring UI Builder (`#/studio/builder/<screen>`), verify D22 E2E, and deliver Phase 2 user/agent docs. |
| Delivers | Locally bundled `mermaid` in `ui/package.json`, Studio & UI Builder views/state/client modules, Vitest L1–L2 + Playwright L3 D22 E2E tests, `docs/user/studio-guide.md`, `docs/agent/ws-studio.md`, `tests/stage_2_3_user_test.md`. |
| Depends on | `2.1` and `2.2` closed. |
| Stage context | Code-split locally bundled `mermaid` so Phase 1 core routes stay lean and offline (zero CDN). Sandboxed prototype iframes MUST render with `sandbox="allow-scripts"` (no `allow-same-origin`). Interactive UI Builder lets the lead drag/drop, resize, remove, swap variants, edit individual component parts/props, add from `components.json` palette, with single-pointer + keyboard alternatives (WCAG 2.5.7); **Reset** calls `ResetLayout` restoring baseline cleanly; **Commit** calls `CommitLayout` persisting layout + diff and showing one-click Copy Sync Nudge. Full D22 Min/Max & Transition Matrix verified across every Studio route against `docs/ui-blueprints/{studio-board,flow-canvas,ui-builder}/`. |
| Stage gate | Gate 1: `./scripts/lint.sh && ./scripts/build.sh`. Gate 2: `./scripts/test.sh`. Gate 3: `./scripts/test_e2e.sh` (full D22 matrix + UI Builder drag/resize/swap/Reset/Commit + iframe sandbox isolation E2E). Gate 3.5: **Recommended** (`security-threat-model`, `test-gap-spec-drift`, `cold-reader-docs`, `phase-gate-holistic`). Gate 4A/4B: `tests/stage_2_3_user_test.md` (interactive UI Builder UX feel, Mermaid/refs/sandbox walkthrough, D22 sweeps, verbatim `docs/user/studio-guide.md` + `docs/agent/ws-studio.md`) + Phase 2 library lifecycle review + `phase/2` & `v0.2.0` tags. |

### Task `2.3.1`

| Field | Value |
|---|---|
| Task ID | `2.3.1` |
| Goal | Add locally bundled `mermaid` (manifest commit), Studio client/store bindings, and Studio Lite views (`refs`, `flows`, `uikit`, `prototypes`) with Vitest L1–L2 tests. |
| Context | Keep `mermaid` lazy-loaded on `#/studio/flows` only. `RefsView` supports one-click copy on Prompt Packs, image drop-zone upload/reference display, pin notes, and Lock Visual Direction. `PrototypesView` renders strict sandboxed iframes (`sandbox="allow-scripts"`). |
| Inputs | `2.1.2` (`tmp/handoff/2.1.2.md`), `2.2.1` (`tmp/handoff/2.2.1.md`). |
| Outputs | `ui/package.json`, `ui/pnpm-lock.yaml`, `ui/src/types/studio.ts`, `ui/src/client/studio.ts`, `ui/src/state/studio_store.ts`, `ui/src/views/StudioRefsView.tsx`, `ui/src/views/StudioFlowsView.tsx`, `ui/src/views/StudioPrototypesView.tsx`, `ui/tests/contract/studio_contract.test.ts`, `ui/tests/views/studio_views.test.tsx`. |
| Files touched | All 10 files listed in Outputs. |
| Steps | 1. Pin `mermaid` in `ui/package.json` + `ui/pnpm-lock.yaml` (manifest commit). 2. Implement Studio types, client endpoints, and Zustand slice + Vitest L1 contract tests against `tests/fixtures/wire/studio_*.json`. 3. Build `StudioRefsView`, `StudioFlowsView` (offline pan/zoom Mermaid), and `StudioPrototypesView` (sandboxed iframes) with 4 states & `@container` reflow + Vitest L2 tests. |
| Tests | `./scripts/lint_ui.sh && ./scripts/build_ui.sh && ./scripts/test_ui.sh`. |
| Depends on | `2.1.2`, `2.2.1`. |
| Handoff note | Write `tmp/handoff/2.3.1.md` with Studio store actions and lazy-chunk bundle measurements. |

### Task `2.3.2`

| Field | Value |
|---|---|
| Task ID | `2.3.2` |
| Goal | Implement Interactive Pre-Wiring UI Builder (`StudioBuilderView.tsx`), Playwright L3 + D22 E2E tests, Phase 2 deliverable docs, and Stage `2.3` Gate 4 checklist. |
| Context | Supports drag-and-drop placement, corner/edge resize, remove, variant swap, per-part/prop inspector editing, palette add, plus single-pointer + keyboard move/resize controls (WCAG 2.5.7). Unsaved dirty indicator distinguishes working draft from committed baseline; **Reset** reverts cleanly; **Commit** persists locked layout + diff and surfaces one-click sync nudge. Preserves unsaved layout draft across D22 cross-class resize transitions. |
| Inputs | `2.3.1` (`tmp/handoff/2.3.1.md`), `2.2.1` (`docs/ui-blueprints/ui-builder/`). |
| Outputs | `ui/src/views/StudioBuilderView.tsx`, `ui/src/ui-kit/BuilderInspector.tsx`, `ui/src/shell/AppShell.tsx`, `ui/src/main.tsx`, `ui/tests/views/builder_view.test.tsx`, `ui/tests/e2e/phase2_studio_d22.spec.ts`, `docs/user/studio-guide.md`, `docs/agent/ws-studio.md`, `tests/stage_2_3_user_test.md`. |
| Files touched | All 9 files listed in Outputs. |
| Steps | 1. Build `StudioBuilderView.tsx` + `BuilderInspector.tsx` and wire `#/studio/*` routes in `AppShell.tsx` / `main.tsx`. 2. Write Vitest L2 tests (`builder_view.test.tsx`: drag/keyboard move, resize, remove, swap, part edit, palette add, Reset fidelity, Commit payload, 4 states). 3. Write `ui/tests/e2e/phase2_studio_d22.spec.ts` verifying full D22 Min/Max + Transition Matrix (preserving unsaved layout draft across resizes), iframe sandbox isolation, and Reset/Commit E2E. 4. Author `docs/user/studio-guide.md`, `docs/agent/ws-studio.md`, and `tests/stage_2_3_user_test.md` (no Gate 1–3 re-runs; includes Phase 1 Core Smoke carry-forward). |
| Tests | `./scripts/lint.sh && ./scripts/build.sh && ./scripts/test.sh && ./scripts/test_e2e.sh`. |
| Depends on | `2.3.1`. |
| Handoff note | Write `tmp/handoff/2.3.2.md` summarizing Phase 2 E2E/D22 results for Gate 3.5 & Gate 4A/4B. |

---

# Phase 3 — Interactive Steering & 3-Tier Variables

*Milestone (`v0.3.0`):* Inline comments on plans/flows/refs, per-`agent_id` cursor delta `ws sync`, Decisions/Non-Goals/Contracts/Unhappy-Path Matrix + `ws gate status`, `vars` system enforcing 3-tier `native`/`dev`/`bake` boundary + live `tokens.json` bridge + Dirty/Bake workflow + path-jailed `ws config link`, Steering/Vars UI + D22 E2E + docs.

## Stage `3.1` — Cursor `ws sync`, Inline Comments, Decisions/Gates & `vars` System

| Field | Value |
|---|---|
| Stage ID | `3.1` |
| Goal | Implement delta-only per-`agent_id` `ws sync`, inline comments, Decisions/Non-Goals/Contracts/Gates (`ws decision add`, `ws gate status`), and the 3-tier `vars` system (`ws var define/get`, `ws config link`, `ws state set`). |
| Delivers | Updated `docs/api_projection.md`, `schemas/api_v3_steering_vars.schema.json`, golden wire fixtures, extended `plan`/`sync` systems, new `internal/userapi/internal/systems/vars/`, Phase 3 `transport` routes & CLI commands, integration/security tests, `tests/stage_3_1_user_test.md`. |
| Depends on | Phase 2 closed (`phase/2`). |
| Stage context | `ws sync` returns ONLY updates with `seq > cursor[agent_id]` matching `target_agent == "*"` or `agent_id` (unread comments, newly locked decisions/layouts/artifacts, resolved reviews, dirty `bake` vars) and advances ONLY that `agent_id`'s cursor in `cursors.json`. 3-tier boundary: `native` (edited in place via `ws config link <path>`, strictly path-jailed inside canonical project root via resolved symlink check → `PathEscape` on escape), `dev` (`.agent-ws/vars.json`, permanently excluded from user configs/builds), `bake` (`.agent-ws/vars.json`, tracks `dirty: true` when modified from default until `BakeVar` clears key after baking literal to source). `ws gate status` evaluates `Frame → Design & Prove → Contract → Build & Tune`. |
| Stage gate | Gate 1: `./scripts/lint_go.sh && ./scripts/build.sh`. Gate 2: `./scripts/test_go.sh`. Gate 3: `./scripts/test_e2e.sh` (multi-agent cursor isolation + `ws config link` traversal/symlink escape + dirty/bake tests). Gate 3.5: **Recommended (critical)** (`security-threat-model`, `code-concurrency`, `test-gap-spec-drift`). Gate 4A/4B: `tests/stage_3_1_user_test.md`. |

### Task `3.1.1`

| Field | Value |
|---|---|
| Task ID | `3.1.1` |
| Goal | Implement `plan` inline comments, `sync` per-`agent_id` delta pull (`ws sync` / `ws feedback pull`), `decisions.json`, Non-Goals, Contracts, Unhappy-Path Matrix, and `ws gate status`. |
| Context | Inline comments attach to stable heading/task/flow/ref anchors (never line numbers). `ws sync` outputs compact plain text or `--json` and advances only the caller's cursor. |
| Inputs | Phase 2 closed; `docs/api_projection.md`. |
| Outputs | `docs/api_projection.md`, `schemas/api_v3_steering_vars.schema.json`, `tests/fixtures/wire/sync_delta.json`, `internal/userapi/internal/systems/plan/comments.go`, `internal/userapi/internal/systems/sync/sync_pull.go`, `internal/userapi/internal/systems/sync/decisions_gates.go`, `internal/userapi/internal/systems/sync/sync_pull_test.go`, `cmd/ws/cmd_sync.go`, `cmd/ws/cmd_decision.go`, `cmd/ws/cmd_gate.go`. |
| Files touched | All 10 files listed in Outputs. |
| Steps | 1. Extend API projection/schemas/fixtures for Steering & Vars. 2. Implement anchor-bound inline comments, delta-only `PullSync` cursor logic, `decisions.json` (`proposed`/`locked`), Non-Goals/Contracts/Unhappy-Path readers, and `CheckGate`. 3. Wire `ws sync`, `ws feedback pull`, `ws decision add`, `ws gate status` + race-clean multi-agent cursor unit tests. |
| Tests | `./scripts/lint_go.sh && ./scripts/test_go.sh`. |
| Depends on | `2.3.2`. |
| Handoff note | Write `tmp/handoff/3.1.1.md` with exact `ws sync` delta payload and gate-evaluation rules. |

### Task `3.1.2`

| Field | Value |
|---|---|
| Task ID | `3.1.2` |
| Goal | Implement `internal/userapi/internal/systems/vars/` (3-tier `native`/`dev`/`bake` vars, live `tokens.json` bridge, path-jailed `ws config link`), HTTP/SSE routes, CLI commands, integration/security tests, and Stage `3.1` Gate 4 checklist. |
| Context | `ws config link <path>` resolves `filepath.EvalSymlinks` and verifies the canonical target sits inside the canonical project root before reading/writing (`PathEscape` otherwise). Exposes `GET /p/<slug>/api/vars` for dev-only dead-code-eliminated bridges. Update `.golangci.yml` with `vars` `depguard` rules. |
| Inputs | `3.1.1` (`tmp/handoff/3.1.1.md`). |
| Outputs | `.golangci.yml`, `internal/userapi/internal/systems/vars/types/types.go`, `internal/userapi/internal/systems/vars/types/errors.go`, `internal/userapi/internal/systems/vars/vars_system.go`, `internal/userapi/internal/systems/vars/vars_system_test.go`, `internal/userapi/internal/systems/transport/steering_vars_handlers.go`, `internal/userapi/internal/app/app.go`, `cmd/ws/cmd_var.go`, `cmd/ws/cmd_config.go`, `cmd/ws/cmd_state.go`, `tests/integration/steering_vars_test.go`, `tests/stage_3_1_user_test.md`. |
| Files touched | All 12 files listed in Outputs. |
| Steps | 1. Implement `vars` system (`DefineVar`, `UpdateVar`, `BakeVar`, `LinkConfig`, dirty tracking, `tokens.json` live bridge, symlink-safe path jail). 2. Wire HTTP/SSE routes in `transport` and CLI subcommands (`ws var define/get [--dirty]`, `ws config link`, `ws state set`). 3. Add unit & integration/security tests (symlink/traversal rejection, dirty→bake lifecycle, multi-agent `ws sync`) and `tests/stage_3_1_user_test.md`. |
| Tests | `./scripts/lint_go.sh && ./scripts/build.sh && ./scripts/test_go.sh && CGO_ENABLED=1 go test -tags=integration -race -timeout 90s ./tests/integration/...`. |
| Depends on | `3.1.1`. |
| Handoff note | Write `tmp/handoff/3.1.2.md` with Phase 3 API routes and `vars.json` contract. |

## Stage `3.2` — Phase 3 UI Blueprints, Steering & 3-Tier Vars Frontend + D22 E2E + Docs

| Field | Value |
|---|---|
| Stage ID | `3.2` |
| Goal | Lock Phase 3 UI blueprints, implement inline comments, Copy Sync Nudge, Decisions/Contracts/Gates UI, and the live 3-tier Vars/Config panel with D22 E2E and updated docs. |
| Delivers | `docs/ui-blueprints/{steering-workspace,vars-panel}/`, Steering & Vars UI views/controls, Vitest L1–L2 + Playwright L3 D22 E2E, `docs/user/steering-and-vars.md`, `docs/agent/ws-sync-and-vars.md`, `tests/stage_3_2_user_test.md`. |
| Depends on | `3.1` closed. |
| Stage context | Auto-renders sliders, toggles, color pickers, and JSON editors from declarative `vars.json` metadata (`type`, `min`, `max`, `default`, `group`, `description`), displaying a clear **Dirty / Unbaked** indicator on modified `bake` vars and a **Lock & Bake to Source** trigger + Copy Sync Nudge (`Run ws sync and apply updates.`). Full D22 Min/Max & Transition Matrix verified against `docs/ui-blueprints/{steering-workspace,vars-panel}/`. |
| Stage gate | Gate 1–3: `./scripts/lint.sh && ./scripts/build.sh && ./scripts/test.sh && ./scripts/test_e2e.sh`. Gate 3.5: **Recommended** (`phase-gate-holistic`, `cold-reader-docs`, `test-gap-spec-drift`). Gate 4A/4B: `tests/stage_3_2_user_test.md` (two-agent `ws sync` UX, slider→`tokens.json` feel, Dirty/Bake workflow, D22 sweeps, verbatim doc walkthrough) + Phase 3 library lifecycle review + `phase/3` & `v0.3.0` tags. |

### Task `3.2.1`

| Field | Value |
|---|---|
| Task ID | `3.2.1` |
| Goal | Author and lock Phase 3 `/ui-design-blueprint` specs (`steering-workspace` and `vars-panel`) with lead design sign-off before coding UI views. |
| Context | **Pre-blueprint choice gate:** Before invoking `ui-design-blueprint`, ask the lead whether to (a) run it directly here, or (b) receive a self-contained chat-app offload prompt (same skill) for a first pass before returning here to review, lock, and continue. Follow `ui-design-blueprint` across ratified D22 Classes `1, 2, 3a, 3b, 4, 5` covering Light/Dark, 4 states, inline comment threads, Copy Sync Nudge, ADR/Non-Goals/Contracts/Unhappy-Path layout, and the declarative 3-tier Vars (`native`/`dev`/`bake`) + Dirty/Bake banner. Zero UI code written in this task. |
| Inputs | `3.1.2` (`docs/api_projection.md`, `tmp/handoff/3.1.2.md`). |
| Outputs | `docs/ui-blueprints/steering-workspace/decisions.md`, `docs/ui-blueprints/vars-panel/decisions.md`. |
| Files touched | `docs/ui-blueprints/steering-workspace/**`, `docs/ui-blueprints/vars-panel/**`. |
| Steps | 1. **Ask the lead first:** run `ui-design-blueprint` here, or emit a self-contained chat-app offload prompt (same skill) for a first pass before reviewing and continuing here. 2. Execute the chosen path (emit prompt & review/refine returned first pass, OR run `ui-design-blueprint` directly here) for `steering-workspace` and `vars-panel` across D22 Classes `1–5`. 3. Lock finalized blueprints under `docs/ui-blueprints/` and obtain explicit lead design sign-off before dispatching `3.2.2`. |
| Tests | Lead visual/blueprint review sign-off. |
| Depends on | `3.1.2`. |
| Handoff note | Write `tmp/handoff/3.2.1.md` with locked Phase 3 blueprint decisions for Task `3.2.2`. |

### Task `3.2.2`

| Field | Value |
|---|---|
| Task ID | `3.2.2` |
| Goal | Implement Steering & 3-Tier Vars UI views, Playwright L3 + D22 E2E tests, Phase 3 docs, and Stage `3.2` Gate 4 checklist. |
| Context | Wire inline comment threads on Plan/Flows/Refs, Decisions ADR strip, Non-Goals box, Unhappy-Path matrix, Frozen Contracts viewer, and live 3-tier Vars panel (`native` vs `dev` vs `bake`) matching locked blueprints in `docs/ui-blueprints/{steering-workspace,vars-panel}/`. |
| Inputs | `3.1.2` (`tmp/handoff/3.1.2.md`), `3.2.1` (`tmp/handoff/3.2.1.md`, `docs/ui-blueprints/{steering-workspace,vars-panel}/`). |
| Outputs | `ui/src/types/steering_vars.ts`, `ui/src/client/steering_vars.ts`, `ui/src/state/steering_vars_store.ts`, `ui/src/views/SteeringView.tsx`, `ui/src/views/VarsView.tsx`, `ui/src/ui-kit/SyncNudgeButton.tsx`, `ui/src/shell/AppShell.tsx`, `ui/src/main.tsx`, `ui/tests/views/steering_vars_views.test.tsx`, `ui/tests/e2e/phase3_steering_vars_d22.spec.ts`, `docs/user/steering-and-vars.md`, `docs/agent/ws-sync-and-vars.md`, `tests/stage_3_2_user_test.md`. |
| Files touched | All 13 files listed in Outputs. |
| Steps | 1. Implement Phase 3 types, client, store, and views (inline comments, Copy Sync Nudge, ADR/Non-Goals/Contracts/Matrix, declarative `dev`/`bake` controls + `native` linked config viewer). 2. Write Vitest L1–L2 + Playwright L3 full D22 Min/Max & Transition Matrix tests. 3. Write Phase 3 user/agent docs and `tests/stage_3_2_user_test.md` (zero Gate 1–3 re-runs; includes Core + Studio smoke carry-forward). |
| Tests | `./scripts/lint.sh && ./scripts/build.sh && ./scripts/test.sh && ./scripts/test_e2e.sh`. |
| Depends on | `3.2.1`. |
| Handoff note | Write `tmp/handoff/3.2.2.md` summarizing Phase 3 D22 E2E results and doc checks for Gate 3.5 & Gate 4A/4B. |

---

# Phase 4 — Multi-Agent Diagnostics & Linux Service Packaging

*Milestone (`v1.0.0`):* Per-agent worker strip, decoupled "Needs You" Review Inbox, file-collision & thrash/loop detectors, soft-interrupt steer queue, optional zero-token passive `ws hook <event>` stdin intake, `systemd --user` service packaging, optional `docker/server.Dockerfile`, and final `v1.0.0` documentation polish.

## Stage `4.1` — Multi-Agent Worker Strip, Review Inbox, Diagnostics & Passive `ws hook`

| Field | Value |
|---|---|
| Stage ID | `4.1` |
| Goal | Implement multi-agent worker state tracking, decoupled Review Inbox (`ws review add`), file-collision & thrash/loop detectors, soft-interrupt steer queue, passive `ws hook <event>` intake, and the Multi-Agent Ops UI. |
| Delivers | Updated `docs/api_projection.md`, `schemas/api_v4_multiagent.schema.json`, `sync` multi-agent & diagnostics modules, `ws review add` + `ws hook <event>`, `docs/ui-blueprints/multi-agent-ops/`, Multi-Agent UI views, Vitest + Playwright D22 E2E, `tests/stage_4_1_user_test.md`. |
| Depends on | Phase 3 closed (`phase/3`). |
| Stage context | `ws hook <event>` reads provider-neutral JSON from stdin (tool call, target file, exit code, duration) with zero LLM token overhead and bounded stdin read limit (`<= 1 MiB`) so malformed input cannot OOM the CLI/daemon. File-collision detector flags when two distinct `agent_id`s modify the same canonical file within a configurable window; thrash detector flags repeated edits/reads to the same file or repeated failing commands. Review Inbox (`ws review add --title "<t>" [--artifact <path>]`) returns an exact deep link and supports async non-blocking handoffs by default. |
| Stage gate | Gate 1–3: `./scripts/lint.sh && ./scripts/build.sh && ./scripts/test.sh && ./scripts/test_e2e.sh`. Gate 3.5: **Recommended** (`code-concurrency`, `security-threat-model`, `test-gap-spec-drift`). Gate 4A/4B: `tests/stage_4_1_user_test.md` (multi-worker live UX, Review Inbox, collision/thrash alerts, `ws hook` stdin ergonomics, D22 sweeps). |

### Task `4.1.1`

| Field | Value |
|---|---|
| Task ID | `4.1.1` |
| Goal | Implement backend multi-agent tracking, Review Inbox, collision/thrash detectors, steer queue, `ws review add`, and `ws hook <event>` with unit & integration tests. |
| Context | Keep `ws hook <event>` strictly provider-neutral (stdin JSON schema documented in `docs/agent/hooks.md`), fast (`<50 ms` offline fallback), and bounded-input safe. |
| Inputs | Phase 3 closed; `docs/api_projection.md`. |
| Outputs | `docs/api_projection.md`, `schemas/api_v4_multiagent.schema.json`, `tests/fixtures/wire/multiagent_review.json`, `internal/userapi/internal/systems/sync/workers.go`, `internal/userapi/internal/systems/sync/diagnostics.go`, `internal/userapi/internal/systems/sync/diagnostics_test.go`, `internal/userapi/internal/systems/transport/multiagent_handlers.go`, `cmd/ws/cmd_review.go`, `cmd/ws/cmd_hook.go`, `tests/integration/multiagent_test.go`. |
| Files touched | All 10 files listed in Outputs. |
| Steps | 1. Extend API projection/schemas/fixtures. 2. Implement worker state projection, Review Inbox, file-collision & thrash/loop detectors, steer queue, and bounded `ws hook <event>` stdin intake. 3. Wire HTTP/SSE routes, `ws review add`, `ws hook`, and race-clean unit + integration tests. |
| Tests | `./scripts/lint_go.sh && ./scripts/build.sh && ./scripts/test_go.sh && CGO_ENABLED=1 go test -tags=integration -race -timeout 90s ./tests/integration/...`. |
| Depends on | `3.2.2`. |
| Handoff note | Write `tmp/handoff/4.1.1.md` with worker strip, Review Inbox, and diagnostic alert event payloads. |

### Task `4.1.2`

| Field | Value |
|---|---|
| Task ID | `4.1.2` |
| Goal | Author and lock `docs/ui-blueprints/multi-agent-ops/` with lead design sign-off before coding Phase 4 UI views. |
| Context | **Pre-blueprint choice gate:** Before invoking `ui-design-blueprint`, ask the lead whether to (a) run it directly here, or (b) receive a self-contained chat-app offload prompt (same skill) for a first pass before returning here to review, lock, and continue. Follow `ui-design-blueprint` across ratified D22 Classes `1, 2, 3a, 3b, 4, 5` for the per-agent worker strip (no horizontal overflow), decoupled Review Inbox, collision/thrash banners, and soft-interrupt steer queue. Zero UI code written in this task. |
| Inputs | `4.1.1` (`docs/api_projection.md`, `tmp/handoff/4.1.1.md`). |
| Outputs | `docs/ui-blueprints/multi-agent-ops/decisions.md`. |
| Files touched | `docs/ui-blueprints/multi-agent-ops/**`. |
| Steps | 1. **Ask the lead first:** run `ui-design-blueprint` here, or emit a self-contained chat-app offload prompt (same skill) for a first pass before reviewing and continuing here. 2. Execute the chosen path (emit prompt & review/refine returned first pass, OR run `ui-design-blueprint` directly here) for `multi-agent-ops` across D22 Classes `1–5`. 3. Lock finalized blueprint under `docs/ui-blueprints/multi-agent-ops/` and obtain explicit lead design sign-off before dispatching `4.1.3`. |
| Tests | Lead visual/blueprint review sign-off. |
| Depends on | `4.1.1`. |
| Handoff note | Write `tmp/handoff/4.1.2.md` with locked Phase 4 blueprint decisions for Task `4.1.3`. |

### Task `4.1.3`

| Field | Value |
|---|---|
| Task ID | `4.1.3` |
| Goal | Implement Multi-Agent Ops UI (worker strip, Review Inbox, alerts, steer queue), Playwright L3 + D22 E2E, and Stage `4.1` Gate 4 checklist. |
| Context | Worker strip supports click-to-filter timeline across all D22 classes without horizontal scroll, matching locked `docs/ui-blueprints/multi-agent-ops/`. |
| Inputs | `4.1.1` (`tmp/handoff/4.1.1.md`), `4.1.2` (`tmp/handoff/4.1.2.md`, `docs/ui-blueprints/multi-agent-ops/`). |
| Outputs | `ui/src/types/multiagent.ts`, `ui/src/client/multiagent.ts`, `ui/src/state/multiagent_store.ts`, `ui/src/views/ReviewInboxView.tsx`, `ui/src/ui-kit/WorkerStrip.tsx`, `ui/src/ui-kit/DiagnosticBanner.tsx`, `ui/src/shell/AppShell.tsx`, `ui/src/main.tsx`, `ui/tests/views/multiagent_views.test.tsx`, `ui/tests/e2e/phase4_multiagent_d22.spec.ts`, `tests/stage_4_1_user_test.md`. |
| Files touched | All 11 files listed in Outputs. |
| Steps | 1. Implement worker strip, Review Inbox, collision/thrash banners, and soft-interrupt steer queue input. 2. Write Vitest L1–L2 + Playwright L3 full D22 Min/Max & Transition Matrix tests and `tests/stage_4_1_user_test.md` (zero Gate 1–3 re-runs). |
| Tests | `./scripts/lint.sh && ./scripts/build.sh && ./scripts/test.sh && ./scripts/test_e2e.sh`. |
| Depends on | `4.1.2`. |
| Handoff note | Write `tmp/handoff/4.1.3.md` with Phase 4.1 D22 E2E results. |

## Stage `4.2` — `systemd --user` Packaging, Optional Server Docker Profile & `v1.0.0` Closure

| Field | Value |
|---|---|
| Stage ID | `4.2` |
| Goal | Package Linux `systemd --user` unit and optional minimal `docker/server.Dockerfile`, complete final cold-reader polish of all four documentation surfaces, and close `v1.0.0`. |
| Delivers | `deploy/systemd/ws.service`, `docker/server.Dockerfile`, polished `README.md`, `docs/user/operations.md`, `docs/dev/releasing.md`, `docs/agent/hooks.md`, `AGENTS.md`, `tests/stage_4_2_user_test.md`. |
| Depends on | `4.1` closed. |
| Stage context | `deploy/systemd/ws.service` runs host native `ws daemon` with `Restart=on-failure`, clean `SIGTERM` shutdown respecting `Stop(ctx)` deadlines, and `portmap` lifecycle integration. `docker/server.Dockerfile` is a minimal multi-stage `scratch`/`distroless` image for optional containerized server hosting (never required for local use). All four doc surfaces (`README.md`, `docs/user/`, `docs/dev/`, `docs/agent/` + `AGENTS.md`) undergo a complete cold-reader audit. |
| Stage gate | Gate 1–3: `./scripts/lint.sh && ./scripts/build.sh && ./scripts/test.sh && ./scripts/test_e2e.sh` + `docker build -f docker/server.Dockerfile .`. Gate 3.5: **Recommended (final release)** (`phase-gate-holistic`, `cold-reader-docs`, `security-threat-model`). Gate 4A/4B: `tests/stage_4_2_user_test.md` (full `v1.0.0` cold-reader walkthrough across Core + Studio/UI Builder + Steering/Vars + Multi-Agent + `systemd --user`, zero Gate 1–3 re-runs) + final library lifecycle review + `phase/4` & `v1.0.0` tags. |

### Task `4.2.1`

| Field | Value |
|---|---|
| Task ID | `4.2.1` |
| Goal | Author `deploy/systemd/ws.service`, optional `docker/server.Dockerfile`, complete `v1.0.0` docs polish, and Stage `4.2` release Gate 4 checklist. |
| Context | Keep `ws.service` portable using `%h` / `%t` systemd specifiers (no hardcoded user-home paths). Document `WS_AUTH_TOKEN` non-loopback deployment hardening in `docs/user/operations.md`. |
| Inputs | `4.1.3` (`tmp/handoff/4.1.3.md`). |
| Outputs | `deploy/systemd/ws.service`, `docker/server.Dockerfile`, `README.md`, `docs/user/operations.md`, `docs/dev/releasing.md`, `docs/agent/hooks.md`, `AGENTS.md`, `tests/stage_4_2_user_test.md`. |
| Files touched | All 8 files listed in Outputs. |
| Steps | 1. Write `deploy/systemd/ws.service` and optional `docker/server.Dockerfile` and verify `docker build -f docker/server.Dockerfile .` succeeds. 2. Polish `README.md`, `docs/user/operations.md`, `docs/dev/releasing.md`, `docs/agent/hooks.md`, and `AGENTS.md` for complete cold-reader clarity. 3. Author `tests/stage_4_2_user_test.md` covering full `v1.0.0` user/agent/ops walkthroughs (zero Gate 1–3 re-runs). |
| Tests | `./scripts/lint.sh && ./scripts/build.sh && ./scripts/test.sh && ./scripts/test_e2e.sh` + `docker build -f docker/server.Dockerfile .`. |
| Depends on | `4.1.3`. |
| Handoff note | Write `tmp/handoff/4.2.1.md` with release verification summary for Gate 3.5, Gate 4A/4B, library lifecycle review, and `v1.0.0` tagging. |

---

## Tech Debt & Follow-Up Backlog

### Resolved
*(None yet.)*

### Open
- **Shared provider-neutral skills (via `create-skill` after Phase 1–2 CLI contracts stabilize):**
  - Author and publish `ws-core` (`ws` CLI, deep links, `ws sync`, 3-tier config rule, overrides) and `ws-studio` (pre-wiring workflow + Interactive UI Builder) + thin trigger skill for `ws-libcheck`.
  - Propose light Phase 6–7 `ws init` bootstrap hook for `new-project-planning` and optional pre-wiring gate alignment for `base_tech_spec.md` once `ws` is live.
- **Host Go toolchain bootstrap (Phase 0 prerequisite):** Install latest active Go release + `golangci-lint` v2 on host before executing Task `0.1.1`.
