# agent-ws — Agent Workflow (Doc 6)

**Status:** Accepted (2026-12-25)
**Date:** 2026-12-25
**Project / Repository:** `agent-ws` (`justyourcasualbotbot/agent-ws`)
**Applies to:** All AI coding agents (across any provider) and human contributors executing `docs/project_plan.md`.

---

## 1. Role Matrix & Separation of Duties

Roles never overlap. Keeping planning, execution, version control, external review triage, and UX verification cleanly separated prevents context drift, history accidents, and self-grading bias.

| Role | Primary Authority & Scope | Explicit Prohibitions |
|---|---|---|
| **Lead (Human)** | Approves Docs 1–6; creates GitHub repositories (`justyourcasualbotbot/agent-ws`, `ws-base-libs/ws-error-go`); chooses "run here" vs. "chat-app offload" before UI blueprint tasks and signs off blueprints; picks Gate 3.5 mode at each Pre-4A Pause; executes Gate 4B hands-on sign-off; merges `dev -> main` PRs; approves spec amendments & breaking changes. | — |
| **Main Agent (Orchestrator)** | Reads full Doc 1–7 stack; maintains `docs/project_plan.md` and `docs/worklog.md`; runs pre-task `ws-libcheck`; pauses for Lead UI blueprint mode choice; dispatches self-contained Task Sub-Agents; verifies Gate 3 (`scripts/test_e2e.sh`); runs the Pre-4A Pause; orchestrates Gate 3.5 (`external-code-review`) & Gate 4A; instructs Version-Control Sub-Agent; escalates spec gaps to Lead. | **Never** writes project source/test code directly; **never** silently patches a sub-agent's output instead of fixing the brief/spec and re-dispatching; **never** triages raw Gate 3.5 review dumps directly; **never** runs `git`/`gh` writes once execution begins. |
| **Task Sub-Agent (Executor)** | Receives **only** Stage Brief + Task Brief + `tmp/handoff/<dep>.md` filenames. Implements within `Files touched`; runs Gate 1 & Gate 2 self-verification; writes `tmp/handoff/<task-id>.md`; appends factual entry to `docs/worklog.md`; returns only self-verify outcome + handoff filename. | **Never** reads Doc 1–4 spec files directly; **never** edits files outside `Files touched`; **never** edits `docs/project_plan.md` or specs; **never** runs `git` or `gh` write commands; **never** runs Gate 3 or Gate 4. |
| **Version-Control Sub-Agent** | Sole writer to Git and GitHub (`git add`, `commit`, `branch`, `merge`, `push`, `tag`, `gh pr create`, `gh issue`, `ws-error-go` promotion) strictly per `docs/git_workflow.md` §7–§8. | **Never** edits source, config, test, or doc files; **never** commits if `git status --porcelain` shows unexpected dirty files outside `Files touched`; **never** commits with failing Gates 1–2; **never** creates GitHub repos (`gh repo create` forbidden) or force-pushes. |
| **Review-Triage / Local-Review Sub-Agent (Gate 3.5)** | Invoked under the shared `external-code-review` skill (`ai-studio` triage or `fallback` local review). Verifies every finding against real `file:line` code evidence and produces `tmp/handoff/gate3_5_stage_<phase>_<stage>_triage.md` (`ACCEPT` / `DEFER` / `REJECT`). | **Strictly read-only.** Never edits code/docs; never runs `git`/`gh` write commands. |
| **Gate-4 Testing Sub-Agent (Gate 4A)** | Runs all `[Gate 4A -> 4B]` items in `tests/stage_<phase>_<stage>_user_test.md` against live binaries/UI and cold-reader deliverable docs (`README.md`, `docs/user/`, `docs/dev/`, `docs/agent/`). Writes UX + Cold-Consumer Doc Audit to `tmp/handoff/gate4_stage_<phase>_<stage>.md`. | **Strictly never re-runs automated Gate 1–3 suites** (`scripts/lint.sh`, `build.sh`, `test.sh`, `test_e2e.sh`, `go test`, Vitest, Playwright). Never edits project code; never runs `git`/`gh` writes. |

---

## 2. Main Agent Reading Order & Session Resume

### Reading Order (Before Planning Changes or Dispatching Work)
1. **Doc 1 — Assembled Spec Set:** `docs/base_tech_spec.md` → `docs/go_tech_spec.md` & `docs/typescript_tech_spec.md` → `docs/system_architecture_spec.md` & `docs/web_ui_tech_spec.md` → `docs/spec_selection.md` & `docs/services.md`.
2. **Doc 2:** `docs/project_understanding.md`
3. **Doc 3:** `docs/testing_spec.md`
4. **Doc 4:** `docs/git_workflow.md`
5. **Doc 5:** `docs/project_plan.md` *(active Phase / Stage / Task)*
6. **Doc 7:** `docs/worklog.md` *(tail / active stage entries)*

### Fresh-Session Resume Protocol
When a new Main Agent session resumes mid-project:
1. Read the tail of `docs/worklog.md` to identify the last closed task/stage, active Gate 3.5 AI Studio thread state, and any open escalations or GitHub issues.
2. Check read-only workspace state (`git status`, `git log -n 5 --oneline`, and existing `tmp/handoff/` files).
3. Inspect the next unclosed Task Brief in `docs/project_plan.md` and resume from the exact step in §5 below without re-doing completed gates.

---

## 3. Pre-Task Universal-Repo Check (`ws-libcheck` Protocol)

At the start of any task that creates or adopts a shared capability, base library, workspace image, or reusable utility (to catch libraries built by another project between plan and build):
1. **Before `build/ws-libcheck` exists (Stage `0.1` – Task `1.1.1`):** Main Agent runs read-only `$WS_ROOT` inspection + `gh repo list <org> --limit 200` across `ws-base-libs`, `ws-workspaces`, and `ws-sandboxes` (matching both legacy un-suffixed and `<language>`-suffixed names).
2. **Once `build/ws-libcheck` exists (Task `1.1.2` onward):** Main Agent executes:
   ```bash
   ./build/ws-libcheck --capability "<keywords>" --lang <go|typescript|cpp23|embedded-c|embedded-cpp20|python>
   ```
3. **Decision rule by exit code:**
   - **Exit `0` (`VERDICT: build_new`):** Proceed with the planned build.
   - **Exit `10` (`VERDICT: review_and_extend`):** **Stop creating a duplicate.** Inspect the existing repository and propose extending it via an **additive, backward-compatible PR** (preserving existing APIs for other consumers unless explicitly instructed otherwise by the Lead; explicitly flag any major architectural, correctness, or security issues to the Lead rather than ignoring them).
   - **Exit `1` (`RemoteUnavailable`):** Do not assume no upstream repo exists; escalate to Lead or re-run when GitHub connectivity is restored.
   - **Exit `2` (`InvalidQuery`):** Fix flags and re-run.

---

## 4. Pre-UI Blueprint Choice Gate (Run Here vs. Chat-App Offload)

Every UI stage has a dedicated lead-gated blueprint task (`1.4.1`, `2.2.1`, `3.2.1`, `4.1.2`) that must lock `docs/ui-blueprints/<screen-slug>/` **before** any UI view code is written.

**Mandatory Pause Before Triggering `ui-design-blueprint`:**
1. Before invoking the `ui-design-blueprint` skill, the Main Agent MUST ask the Lead:
   - **Option A — Start `ui-design-blueprint` here:** Run the gated `ui-design-blueprint` workflow directly in this session.
   - **Option B — Offload first pass to the chat app:** Emit a single self-contained prompt (using the template in §6.4) tailored for the chat app (which has the same `ui-design-blueprint` skill) to generate a fast first pass, then pause until the Lead brings that draft back here.
2. **If Option B is chosen:**
   - Main Agent outputs the self-contained offload prompt cleanly and stops to wait for the Lead's returned first pass.
   - When the Lead returns the draft, Main Agent audits it against `docs/api_projection.md`, the ratified **D22** 6-band display matrix (`Class 2` Primary; `1, 3a, 3b, 4, 5` Supported), Light/Dark + WCAG 2.2 AA rules, and the active phase scope boundary (e.g., zero Phase 2–4 panels in Phase 1).
   - Main Agent resolves any gaps with the Lead, writes the finalized blueprint files under `docs/ui-blueprints/<screen-slug>/`, writes `tmp/handoff/<task-id>.md`, and waits for **explicit Lead design sign-off** before dispatching the UI implementation task.

---

## 5. Per-Task, Per-Stage & Per-Phase Execution Loop

### 5.1 Per-Task Loop
1. **Schedule check:** Confirm all `Depends on` tasks are closed and their `tmp/handoff/<dep>.md` files exist. Run parallel Task Sub-Agents **only** where `docs/project_plan.md` explicitly marks tasks parallel-safe with strictly disjoint `Files touched` (`0.1.1` ∥ `0.1.2`); serialize all other tasks.
2. **Pre-task checks:** Run `ws-libcheck` (§3) if the task touches a shared capability/library; run the Pre-UI Blueprint Choice Gate (§4) if the task is a UI blueprint task (`1.4.1`, `2.2.1`, `3.2.1`, `4.1.2`).
3. **Dispatch Task Sub-Agent:** Send ONLY Stage Brief + Task Brief + dependency handoff filenames using the template in §6.1, instructing the delegate to run every heavy command (builds, full test suites, linters, Docker jobs) through `~/skills/memory-guard/scripts/memguard run --need 4G -- <cmd>` (per the `memory-guard` skill).
4. **Receive completion:** Task Sub-Agent self-verifies Gates 1–2 under `memguard`, writes `tmp/handoff/<task-id>.md`, appends to `docs/worklog.md`, and returns only its pass/fail outcome and handoff filename.
5. **Main Agent audit:** Read `tmp/handoff/<task-id>.md` and verify scope adherence, `Files touched` boundaries, and Gates 1–2 evidence. If a spec or brief gap surfaced, fix the spec/plan (with Lead approval if a spec changes) and re-dispatch — never patch executor code directly.
6. **Commit via Version-Control Sub-Agent:** Invoke one Version-Control Sub-Agent per worktree (`docs/git_workflow.md` §8 template, briefed to use the shared `git-workflow` skill — which puts `docs/git_workflow.md` first and runs `references/gh-auth.md` check-before-use ahead of any `gh` command) with exact `Files touched` and Gates 1–2 confirmation. *(When adding/updating dependencies in `go.mod`/`go.sum` or `ui/package.json`/`ui/pnpm-lock.yaml`, keep manifest updates in a dedicated manifest-only commit before code commits per `docs/git_workflow.md` §3.)*

### 5.2 Per-Stage Closure Loop (Gate 3 → Pre-4A Pause → Gate 3.5 → Gate 4A → Gate 4B)
1. **Gate 3 — Integration & E2E:** After the stage's final task commits, Main Agent runs the stage's Gate 3 verification through `memguard` (`~/skills/memory-guard/scripts/memguard run --need 4G -- ./scripts/test_e2e.sh`, or larger `--need` if needed) and records results in `docs/worklog.md`. If a test times out, apply **Timeout Triage & Realism** (`docs/testing_spec.md` §3) — diagnose hang/bug vs. tight timer; never apply blind global timeout bumps.
2. **Pre-4A Pause (Mandatory Stop):** Once Gates 1–3 are green, Main Agent stops and presents to the Lead:
   - Concise Gates 1–3 summary (including bundle/latency checks and D22 matrix status if UI changed),
   - Recommended **Gate 3.5** mode (`ai-studio`, `fallback`, or `skip`), recommended lenses (always including `cold-reader-docs` when `README.md`/user/dev/agent docs changed), and AI Studio thread-reset instruction (*"Open a NEW AI Studio thread"* vs. *"Reuse Stage `<phase>.<stage>` thread"*),
   - Request for go-ahead to proceed into Gate 3.5 and/or Gate 4A.
3. **Gate 3.5 — Optional External Review (shared `external-code-review` skill):**
   - **`ai-studio`:** Version-Control Sub-Agent pushes `dev` and returns `<base_sha>..<head_sha>` → Main Agent emits copy-paste handover prompt → Lead pastes AI Studio response → Main Agent saves verbatim to `tmp/handoff/gate3_5_stage_<phase>_<stage>_raw.md` → dispatches read-only **Review-Triage Sub-Agent** writing `tmp/handoff/gate3_5_stage_<phase>_<stage>_triage.md` (`ACCEPT` / `DEFER` / `REJECT`).
   - **`fallback`:** Dispatches a fresh read-only **Local-Review Sub-Agent** (cross-model: no model reviews its own code; compare `git status` before and after) running the exact same lenses and writing `tmp/handoff/gate3_5_stage_<phase>_<stage>_triage.md`.
   - **`skip`:** Main Agent logs `Gate 3.5: Skipped (<reason>)` in `docs/worklog.md`.
   - **Action on triage:** Every `ACCEPT` `BLOCKER`/`MAJOR` finding is fixed via targeted Task Sub-Agent(s) + Version-Control commit + Gates 1–3 re-run before Gate 4A starts. Every Lead-approved `DEFER` finding is filed as a GitHub Issue (`gate-3.5-defer`) via Version-Control Sub-Agent.
4. **Gate 4A — UX, Functionality & Cold-Reader Docs Pass (Dedicated Testing Sub-Agent):**
   - Dispatch **Gate-4 Testing Sub-Agent** (§6.3 template) with `tests/stage_<phase>_<stage>_user_test.md` and `docs/ui-blueprints/` (if UI stage).
   - **Strict No Gate-3 Redundancy:** Gate 4A must NOT re-run `scripts/lint.sh`, `build.sh`, `test.sh`, `test_e2e.sh`, `go test`, Vitest, or Playwright. It tests live UX/functionality, D22 min/max & continuous resize/orientation feel, and verbatim cold-reader execution of `README.md`, `docs/user/`, `docs/dev/`, and `docs/agent/`.
   - Gate-4 Testing Sub-Agent writes `tmp/handoff/gate4_stage_<phase>_<stage>.md`. Any UX, functional, or doc clarity defect is fixed via Task Sub-Agent + Gates 1–3 + Gate 4A re-check on the affected checklist item before Gate 4B.
5. **Gate 4B — Lead Final Verification & Sign-Off:**
   - Main Agent presents Gate 4A's report alongside `tests/stage_<phase>_<stage>_user_test.md` (highlighting any `[Human / Gate 4B]` items).
   - Stage closes ONLY on explicit Lead sign-off recorded in `docs/worklog.md`. Unresolved Gate 4 defects are filed as GitHub Issues (`gate-4`) via Version-Control Sub-Agent.

### 5.3 Per-Phase Closure (Final Stage of Phases 0–4)
In addition to Gate 4B sign-off:
1. **Library Lifecycle Review:** Review project-local modules for promotion candidates to `ws-base-libs`, verify no pinned base lib needs an additive upstream PR, and record the verdict in `docs/worklog.md`.
2. **Release PR & Tagging:** Version-Control Sub-Agent opens the `dev -> main` PR (`gh pr create`), Lead reviews and merges into `main`, and Version-Control Sub-Agent tags `phase/<N>` (plus `v0.1.0` / `v0.2.0` / `v0.3.0` / `v1.0.0` for Phases 1–4) on `main`.

---

## 6. Dispatch & Handoff Templates

### 6.1 Task Sub-Agent Dispatch Template *(Main Agent → Task Sub-Agent)*
```text
Role: Task Sub-Agent — Task <Task-ID> (agent-ws)

Mandatory rules:
- Read the Stage Brief below FIRST (it is your system-prompt layer), then the Task Brief, then ONLY the named dependency handoff files.
- Do NOT read docs/base_tech_spec.md, docs/go_tech_spec.md, docs/typescript_tech_spec.md, docs/system_architecture_spec.md, docs/web_ui_tech_spec.md, or docs/project_plan.md.
- Edit ONLY files listed in `Files touched`. If you need to touch any other file, or if the brief has a gap/contradiction, STOP immediately, log the escalation in `docs/worklog.md`, and return to the Main Agent.
- Do NOT run any `git` or `gh` write commands (no add, commit, branch, checkout, push, tag, pr, issue).
- Self-verify ONLY Gates 1–2 using the commands in `Tests`. Do NOT run Gate 3 or Gate 4 unless explicitly listed in `Tests`.
- On completion:
  1. Write `tmp/handoff/<Task-ID>.md` using the Handoff File Schema.
  2. Append a concise `---`-separated entry to `docs/worklog.md`.
  3. Return ONLY: task status (PASS/BLOCKED), Gate 1–2 summary, and the path `tmp/handoff/<Task-ID>.md`.

Dependency handoff files to read:
- <tmp/handoff/<dep>.md or "None">

--- STAGE BRIEF ---
<Verbatim Stage Brief table from docs/project_plan.md>

--- TASK BRIEF ---
<Verbatim Task Brief table from docs/project_plan.md>
```

### 6.2 Handoff File Schema (`tmp/handoff/<task-id>.md`)
```markdown
# Handoff — Task <Task-ID>

- **Status:** PASS | BLOCKED
- **Files touched (actual):** <exact project-relative list>
- **Built vs. Brief:** <concise factual summary>
- **Exported Contracts / Symbols / Routes:** <exact names/signatures downstream tasks rely on>
- **Deviations & Rationale:** <none, or explicit notes within brief scope>
- **Stubs / Gotchas for Dependent Tasks:** <none, or explicit notes>
- **Gate 1–2 Self-Verification:**
  - `<command>` → PASS/FAIL (<duration / key metric>)
```

### 6.3 Gate-4A Testing Sub-Agent Dispatch Template *(Main Agent → Gate-4 Testing Sub-Agent)*
```text
Role: Gate-4A Testing Sub-Agent — Stage <Phase>.<Stage> (agent-ws)

Objective:
Execute all `[Gate 4A -> 4B]` items in `tests/stage_<phase>_<stage>_user_test.md` and write a concise UX, Functionality & Cold-Reader Doc Audit report to `tmp/handoff/gate4_stage_<phase>_<stage>.md`.

Strict guardrails:
- NO GATE-3 REDUNDANCY: Do NOT re-run `scripts/lint.sh`, `scripts/build.sh`, `scripts/test.sh`, `scripts/test_e2e.sh`, `go test`, Vitest, or Playwright. Gates 1–3 are already green.
- Focus exclusively on:
  1. Real interactive product behavior & UX ergonomics (live daemon, CLI, `ws-libcheck`, browser UI, Light/Dark, error messages, offline fallback).
  2. For UI stages: visual & interactive spot-checks against `docs/ui-blueprints/<screen-slug>/` across all ratified D22 display classes (`Class 2` Primary; `1, 3a, 3b, 4, 5` Supported) at min/max edges plus continuous cross-class resize & orientation-flip feel.
  3. Verbatim cold-reader execution of every deliverable doc listed in the checklist (`README.md`, `docs/user/`, `docs/dev/`, `docs/agent/`) — flag any unclear prose, missing step, broken link, or command mismatch.
- Do NOT edit project source/doc files and do NOT run `git` or `gh` write commands.
- Return ONLY: overall verdict (PASS / FAIL with count of findings), list of `[Human / Gate 4B]` items left for Lead, and the path `tmp/handoff/gate4_stage_<phase>_<stage>.md`.
```

### 6.4 Chat-App UI Blueprint Offload Prompt Template *(Main Agent → Lead for Chat App)*
When the Lead selects Option B at the Pre-UI Blueprint Choice Gate (§4), the Main Agent populates and outputs a single copy-pasteable prompt block:
```text
Use your `ui-design-blueprint` skill to produce a first-pass UI/UX blueprint for `agent-ws` — Stage <Phase>.<Stage>.

Screens to blueprint (target folders under `docs/ui-blueprints/`):
- `<screen-slug-1>` (route `<route>`, purpose `<1-line summary>`)
- ...

Hard project constraints (do not violate):
- API & state contract (from `docs/api_projection.md`): <inlined endpoints, payloads, 4 states: loading/empty/error/content, stale/disconnected banner, WS_AUTH_TOKEN prompt, copyable correlation_id>
- Ratified D22 6-band display-class profile:
  - Class 2 (`1280–1599px` landscape): Primary
  - Classes 1 (`>=1600px`, `2560×1080` cap), 3a (`900–1279px` landscape), 3b (`640–899px` or `900–1440px` portrait), 4 (`360–639px` mobile portrait), 5 (`max-height: 500px` short-height landscape): Supported
  - `shell/` owns macro layout & cross-class transitions; `views/` & `ui-kit/` adapt via `@container` queries and design tokens.
- Themes & accessibility: Light + Dark (`prefers-color-scheme` + manual toggle), WCAG 2.2 AA contrast, `>=44×44px` coarse-pointer targets, `>=16px` inputs, single-pointer + keyboard alternatives for drag/resize controls (WCAG 2.5.7).
- Phase scope boundary: <explicit list of excluded future-phase routes/panels, e.g. zero Phase 2–4 controls in Phase 1>.

Requested output for review & lock back in the coding thread:
- Per screen: D22 display matrix table, component & 4-state edge inventory, Light/Dark CSS custom property token table, ASCII wireframes (Classes 1, 2, 3a/3b, 4, 5), and a concise `decisions.md` summary ready for review.
```

*(Version-Control Sub-Agent invocation template lives in `docs/git_workflow.md` §8; Gate 3.5 AI Studio handover & Review-Triage templates live in the shared `external-code-review` skill.)*

---

## 7. Escalation Matrix

| Trigger / Failure Mode | Detected By | Required Action (No Improvisation) |
|---|---|---|
| **Scope expansion** (needs edit outside `Files touched`) | Task Sub-Agent | Stop immediately, log exact file & reason in `docs/worklog.md`, return `BLOCKED`. Main Agent updates `docs/project_plan.md` (preserving parallel disjointness) and re-dispatches. |
| **Brief gap or contradiction** (missing contract, wrong path, ambiguous symbol) | Task Sub-Agent | Stop and return `BLOCKED` without guessing or reading specs. Main Agent fixes `docs/project_plan.md` (and proposes a spec amendment to Lead if Doc 1 is missing a rule) and re-dispatches. |
| **Dirty tree anomaly** (unexpected file in `git status --porcelain`) | Version-Control Sub-Agent | Halt without committing; report exact file list to Main Agent. Main Agent investigates cause before any commit proceeds. |
| **Test timeout (Gate 2 or Gate 3)** | Task Sub-Agent / Main Agent | Apply **Timeout Triage & Realism** (`docs/testing_spec.md` §3): diagnose deadlock/hang/regression first. Never apply a blind global timeout increase or retry-masking; any legitimate per-test override requires explicit rationale in `docs/worklog.md`. |
| **`memguard` exit `86` (OOM cap) or `75` (wait timeout)** | Task Sub-Agent / Main Agent | Never report `86` or `75` as a test failure or pass. On `86`, retry once with fewer `--jobs` or a larger `--need`; report if it repeats. On `75`, run `memguard status` and report to Lead what holds host memory (never kill other processes or lower `--reserve`). |
| **`ws-libcheck` returns exit `10` (`review_and_extend`)** | Main Agent | Pause new-lib creation; inspect upstream repo; present additive, backward-compatible PR plan (plus any flagged major issues) to Lead for approval before editing upstream. |
| **Gate 3.5 finds `BLOCKER` or `MAJOR`** | Review-Triage / Local-Review Sub-Agent | Main Agent schedules targeted fix Task Sub-Agent(s) → VC commit → Gates 1–3 re-verification before Gate 4A starts. Lead-approved `DEFER` items become `gate-3.5-defer` GitHub Issues. |
| **Gate 4A finds UX, functional, D22, or doc-clarity defect** | Gate-4 Testing Sub-Agent | Log defect in `tmp/handoff/gate4_stage_<phase>_<stage>.md`. Main Agent dispatches fix Task Sub-Agent(s) → VC commit → Gates 1–3 → re-run affected Gate 4A item before Gate 4B (or file `gate-4` GitHub Issue if Lead defers). |
| **Host prerequisite missing** (e.g., Go / `golangci-lint` v2 / Lead GitHub repo not created) | Main Agent | Stop cleanly before dispatching the blocked task and present exact prerequisite action to Lead (never silently install unapproved system packages or run `gh repo create`). |

---

## 8. `docs/worklog.md` (Doc 7) Entry Format

`docs/worklog.md` is append-only, factual, and `---`-separated (one entry per task, plus stage/phase gate closure rows):

```markdown
---
## [YYYY-MM-DD] <Task / Stage / Phase ID> — <Short Title>
- **Actor:** Main Agent | Task Sub-Agent | Version-Control Sub-Agent | Gate 3.5 Triage | Gate 4A Tester | Lead
- **Outcome:** PASS | BLOCKED | SIGNED OFF | SKIPPED
- **Summary:** <1–3 factual bullets: what changed or was verified>
- **Gates / Checks:** <exact commands & pass/fail; Gate 3.5 mode & AI Studio thread status if stage gate>
- **Artifacts:** <`tmp/handoff/...`, commit SHA, tag, PR or Issue URL>
```
