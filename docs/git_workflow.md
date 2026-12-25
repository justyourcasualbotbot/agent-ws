# agent-ws — Git & GitHub Workflow (Doc 4)

**Status:** Accepted (2026-12-23)
**Date:** 2026-12-19
**Project / Repository:** `agent-ws` (`justyourcasualbotbot/agent-ws`)
**Governing Inputs:**
- Doc 1: `docs/base_tech_spec.md` (§3, §8, §10), `docs/go_tech_spec.md` (§10, §11), `docs/typescript_tech_spec.md` (§10, §11), `docs/system_architecture_spec.md` (§13, §14, §17)
- Doc 2: `docs/project_understanding.md` (Accepted), `docs/spec_selection.md`, `docs/services.md`
- Doc 3: `docs/testing_spec.md` (Accepted)

---

## 1. Repository Topology & Credentials

- **App Repository:** `justyourcasualbotbot/agent-ws` — repository root is the project root directly (no wrapper directory). Delivers `cmd/ws/` (`ws` daemon/CLI/embedded hub) and `cmd/ws-libcheck/` (pre-task universal-repo checker).
- **Base Libraries (`ws-base-libs` org):**
  - **Reused:** `ws-base-libs/ws-error-typescript` (`v0.1.0`) consumed strictly via `ui/package.json` + `ui/pnpm-lock.yaml` (`PNPM_STORE_DIR=$WS_ROOT/ws-cache/pnpm`).
  - **Promoted (Stage 1.1):** `ws-base-libs/ws-error-go` (`v0.1.0` @ `c790881`), developed and tested in a **standalone out-of-tree workshop directory outside `<project-root>/`**, promoted by the Version-Control Sub-Agent to `github.com/ws-base-libs/ws-error-go`, tagged `v0.1.0`, and consumed strictly via root `go.mod` + `go.sum` (`GOMODCACHE=$WS_ROOT/ws-cache/go/mod`).
  - **Pre-creation rule:** Any future base library or extension requires running `ws-libcheck` (live `$WS_ROOT` + `gh repo list ws-base-libs`) and obtaining explicit lead sign-off first; extensions to existing `ws-base-libs` repos land via additive, backward-compatible PRs.
- **Root Multi-Language Index:** Root `deps.json` holds `"native_manifests": { "go": "go.mod", "ui": "ui/package.json" }` with zero duplicated pins (`base_tech_spec.md` §3, §8).
- **Transport & Auth:**
  - `git` uses SSH (`origin -> git@github.com:justyourcasualbotbot/agent-ws.git`); credentials are never embedded in remote URLs.
  - `gh` CLI authenticates via a scoped **fine-grained PAT** with finite expiry (verified before use; never logged, echoed, stored in repo files, or committed).
  - **Repository and organisation creation is lead-only.** Agents prepare complete repo-creation blocks (recorded in `docs/spec_selection.md` §6 for `justyourcasualbotbot/agent-ws` and `docs/project_understanding.md` §8.3 for `ws-base-libs/ws-error-go`) and verify reachability via `git ls-remote`; agents never run `gh repo create`.

---

## 2. Branch Model & Protected Surfaces

Two long-lived branches (`main` + `dev`), plus optional short-lived task branches for parallel tasks or isolated refactors:

| Branch | Role | Who Writes | Merge / Landing Rule |
|---|---|---|---|
| **`main`** | Stable, phase-gated release branch | Merges from `dev` only (via PR) | Merges **only at closed Phase Gates** after Gates 1–3, optional Gate 3.5, Gate 4A (UX/functionality/docs pass), Gate 4B (lead sign-off), and the phase library lifecycle review (`base_tech_spec.md` §8) all pass. Tagged `phase/<N>` immediately upon merge. |
| **`dev`** | Active buildable integration branch | Version-Control Sub-Agent (serial) | Receives one commit per completed task after **Gates 1–2** pass (always buildable). Pushed before Gate 3.5 AI Studio reviews (`<base_sha>..<head_sha>`). Stage gates close on `dev` after **Gate 3 + Gate 4A/4B** pass. |
| **`task/<id>-<slug>`** *(optional)* | Short-lived isolation for parallel or multi-step work | Version-Control Sub-Agent | Branched from `dev`; merged cleanly back to `dev` once Gates 1–2 pass, then deleted. |

**Security-Sensitive & Contract Surfaces (explicit PR callout required):**
- `internal/userapi/internal/systems/transport/` (loopback/`WS_AUTH_TOKEN` auth guard, SSE/HTTP boundaries)
- `internal/userapi/internal/systems/workspace/` (`flock`, atomic writes, canonical root / path-jail confinement)
- `internal/userapi/internal/systems/studio/` *(Phase 2 — sandboxed prototype iframe headers & CSP)*
- `internal/userapi/internal/systems/vars/` *(Phase 3 — `ws config link` path-jail)*
- `docs/api_projection.md`, `schemas/*.schema.json`, `tests/fixtures/wire/` (cross-language wire seam)

**Immutable History Rules:**
- Never rewrite published history; never force-push `main` or `dev`.
- Mistakes in published history are corrected with forward commits (`git revert`).
- Every commit landing on `dev` or `main` must leave the branch buildable with Gates 1–2 green.

---

## 3. Commit Discipline & Message Format

- **One logical unit per commit (minimum one commit per Task ID):** Never combine two tasks' `Files-touched` surfaces in a single commit.
- **Deliberate staging:** Stage only explicit paths from the task's `Files-touched` list and inspect `git diff --cached` before every `git commit`.
- **Manifest-only pin commits:** Dependency version/pin updates change **only** in dedicated manifest commits (`go.mod` + `go.sum`, `ui/package.json` + `ui/pnpm-lock.yaml`, or root `deps.json`) — never mixed with feature code (`base_tech_spec.md` §10). Committed local `replace` directives in `go.mod` are forbidden.
- **Same-change contract rules:**
  - Wire/API changes update `docs/api_projection.md`, `schemas/*.schema.json`, Go wire structs, TypeScript types + `ErrorDisplayMap`, and `tests/fixtures/wire/` in the same change.
  - Error-code additions update both the owning `types/errors.go` (or TS `types/`) and `docs/project_understanding.md` §7 in the same change.
  - User-facing CLI/UI additions update the matching `README.md`, `docs/user/`, `docs/dev/`, or `docs/agent/` surface within the same stage.
- **Subject format (`<= 72` chars, imperative mood, no trailing period):**
  - *Plan tasks:* `<Task-ID>: <imperative summary>`
    - Example: `1.2.1: implement canonical git worktree root resolver`
  - *Docs / Planning / Manifest / CI:* `<scope>: <imperative summary>`
    - Examples: `docs: accept git_workflow.md`, `deps: require ws-error-go v0.1.0`
- **Optional body:** Wrapped at 72 chars; notes security/contract touches, generated-file triggers, or issue links (`Closes #<N>`).

---

## 4. `.gitignore` Baseline

Committed in Phase 0 **before** the first source file lands so build outputs, dogfooded workspace state, transient workspaces, and secrets never enter history:
- `build/` (compiled `build/ws`, `build/ws-libcheck`, and any cross-compiled artifacts)
- `tmp/` (`tmp/scratchpad/`, `tmp/handoff/`, `tmp/sandbox/`)
- `.agent-ws/` (per-project dogfooded `ws` workspace state — excluded from production builds and commits)
- `go.work`, `go.work.sum` (temporary local Go workspace files; standalone base-lib workshops also live outside `<project-root>/`)
- `ui/dist/`, `ui/node_modules/`, `ui/.vite/`, `ui/playwright-report/`, `ui/test-results/`
- `.env*`, `*.pem`, `*.key`, `*.crt`, `*.log`, and OS/IDE scratch files (`.DS_Store`, etc.)
- **Secrets rule:** Never commit `WS_AUTH_TOKEN`, GitHub PATs, private keys, or credentials anywhere — including tests, fixtures, or docs.

---

## 5. Tags & Releases

- **Phase Gate Tags:** Annotated tags created by the Version-Control Sub-Agent on `main` immediately after a Phase Gate closes (Gate 4B signed off + library lifecycle review complete): `phase/0`, `phase/1`, `phase/2`, `phase/3`, `phase/4`.
  - Command pattern: `git tag -a phase/<N> -m "Phase <N>: <milestone summary>"`
- **Version Releases (annotated SemVer tags on `main`):**
  - `v0.1.0` — Phase 1 closed (`ws` Core Spine MVP + `ws-libcheck` + `ws-error-go` `v0.1.0`)
  - `v0.2.0` — Phase 2 closed (Studio Lite + Interactive Pre-Wiring UI Builder)
  - `v0.3.0` — Phase 3 closed (Interactive Steering, cursor-based `ws sync`, 3-tier `native`/`dev`/`bake` vars)
  - `v1.0.0` — Phase 4 closed (Multi-Agent worker strip, Review Inbox, collision/thrash diagnostics, `ws hook`, `systemd --user` + server Docker packaging)

---

## 6. Issue Workflow (Gate 3.5 Deferrals & Gate 4 Failures)

- Every defect surfaced during **Gate 4A** that cannot be fixed inside the active stage cycle, every failure during **Gate 4B** lead sign-off, and any approved `DEFER` finding from **Gate 3.5** is filed as a GitHub Issue so findings outlive the conversation.
- **Required Issue Fields:**
  - **Title:** `[Gate 4] <Phase/Stage/Task ID>: <concise failure summary>` *(or `[Gate 3.5 Defer] <Stage ID>: <summary>`)*
  - **Body:** affected Phase/Stage/Task IDs, checklist or triage reference (`tests/stage_<phase>_<stage>_user_test.md` or `tmp/handoff/gate3_5_...`), reproduction steps, expected vs. actual behavior, and display class / CLI flags if relevant.
  - **Labels:** `gate-4` / `gate-3.5-defer` / `bug` plus surface label (`workspace`, `plan`, `sync`, `transport`, `studio`, `vars`, `libcheck`, `cli`, `ui`, `d22-layout`, `security`, `docs`).
- **Closure Rule:** A Gate 4 issue closes only after the fix lands with Gates 1–3 green **and** the failed Gate 4 checklist item is re-run and confirmed passing.

---

## 7. `gh` & Git Authority Matrix

| Operation | Version-Control Sub-Agent | Lead Only |
|---|:---:|:---:|
| `git status`, `diff`, `log`, `add` *(explicit paths)*, `commit` | Yes *(on Main Agent instruction)* | Yes |
| `git checkout -b task/...`, merge `task/... -> dev`, `git push origin dev` | Yes *(after Gates 1–2 pass, or pre-Gate 3.5 sync)* | Yes |
| Promote standalone `ws-base-libs/ws-error-go` (`push`, `git tag -a v0.1.0`) | Yes *(after standalone Gates 1–2 pass & lead created repo)* | Yes |
| `git tag -a phase/<N>` / `vX.Y.Z` & push tag | Yes *(only after Gate 4B lead sign-off)* | Yes |
| `gh pr create` (`dev -> main` at Phase Gate), `gh pr view/checks` | Yes | Yes |
| `gh issue create/comment/close` *(Gate 3.5 deferrals & Gate 4 findings)* | Yes | Yes |
| `gh pr merge` into `main` | No *(unless explicitly authorized per PR)* | **Lead** |
| Create GitHub repos or orgs (`agent-ws`, `ws-base-libs/ws-error-go`) | **Forbidden** | **Lead** |
| Create/rotate fine-grained PATs, branch protection, force-push | **Forbidden** | **Lead** |

---

## 8. Version-Control Sub-Agent Contract & Invocation Template

Per `docs/system_architecture_spec.md` §17.3, **one dedicated Version-Control Sub-Agent owns all `git` and `gh` write operations** once execution starts. Code-writing Task Sub-Agents and read-only Review-Triage / Gate-4 Testing Sub-Agents never run `git` or `gh` write commands.

**Strict Guardrails:**
- Never edit source, config, test, or doc files — only stage, commit, branch, merge, tag, push, or run authorized `gh` commands.
- Before staging, compare `git status --porcelain` against the Main Agent's supplied `Files-touched` list. If **any** modified or untracked non-ignored file lies outside `Files-touched`, **stop immediately without committing** and report the anomaly to the Main Agent as a scope escalation.
- Never commit when Gates 1–2 are not confirmed passing.
- Verify no secrets (`WS_AUTH_TOKEN`, PATs), `build/`, `tmp/`, `.agent-ws/`, `go.work`, `ui/dist/`, or `ui/node_modules/` artifacts are staged.
- Return only factual results: commit SHA, branch/push status, tag name, PR URL, or issue number (or anomaly report).

### Standard Invocation Prompt Template *(Main Agent → Version-Control Sub-Agent)*

```text
Role: Version-Control Sub-Agent (agent-ws)
Action: <commit_task | push_for_gate3_5 | close_stage_gate | open_phase_pr | tag_phase_gate | promote_base_lib | file_gate4_issue>

Context:
- Repo / Branch: justyourcasualbotbot/agent-ws @ <dev | task/<id>-<slug> | main>
- Task / Stage / Phase ID: <e.g., 1.2.1>
- Goal summary: <1-line imperative description>
- Gate status: <Gate 1 PASS, Gate 2 PASS [, Gate 3 PASS, Gate 3.5 CLOSED/SKIP, Gate 4A PASS, Gate 4B SIGNED OFF]>
- Security/Contract surfaces touched: <yes (paths) | no>
- Expected Files-touched (exact relative paths):
  - <path/to/file1>
  - <path/to/file2>

Required operations:
1. Verify `git status --porcelain` matches ONLY the Expected Files-touched list above (halt and escalate on any unexpected dirty file).
2. Stage the listed files explicitly and review `git diff --cached` (confirm zero secrets, build/, tmp/, .agent-ws/, go.work, ui/dist/, or ui/node_modules/).
3. Commit with message: `<Task-ID>: <imperative subject>` (+ optional body if provided).
4. <Push dev / return <base_sha>..<head_sha> / create dev->main PR / tag phase/<N> / file or close GitHub issue #N>.

Return: commit SHA (or SHA range), branch/push status, and any tag/PR/issue URL or anomaly.
```
