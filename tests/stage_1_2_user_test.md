# Stage 1.2 User Verification Checklist — Phase 1 offline `ws` CLI

This checklist validates that `ws init`, `url`, `status`, `plan read` and `plan check` feel
right in a live repository with several worktrees, with no daemon running.

> **Scope note:** Automated formatting, linting, builds and test suites are verified before Gate 4. Do **not** re-run them as part of this checklist.

## Tag Legend

- `[Gate 4A -> 4B]` — Live walkthrough executed in Gate 4A and reported for Lead review.
- `[Human / Gate 4B]` — Final human review and sign-off items.

---

## Prerequisites & Setup

Run from the repository root (the `agent-ws` directory), in one shell:

```bash
# Confirm this is the project root and the binary is already built.
test -f go.mod && test -d scripts && echo "project root OK"
ls -l build/ws
export PATH="$PWD/build:$PATH"

# Isolated sandbox, so the real registry (~/.config/ws/registry.json) is untouched.
export SANDBOX="$(mktemp -d)"
export XDG_CONFIG_HOME="$SANDBOX/config"
unset WS_DIR WS_AGENT_ID T3CODE_THREAD_ID WS_BASE_URL

git init -q -b main "$SANDBOX/demo"
cd "$SANDBOX/demo"
git -c user.name=t -c user.email=t@example.invalid commit -q --allow-empty -m init
command -v ws
```

If the binary is missing, stop and report it. The sandbox unsets `T3CODE_THREAD_ID` so that
`agent_id` comes from the branch. Print `$?` immediately after a command to check its exit code.
Run the sections in order; each one builds on the last.

---

## 1. Init and Links

- [ ] `[Gate 4A -> 4B]` `ws status "too early"` — exit `1`, one line naming `NotInitialized` and suggesting `ws init`.
- [ ] `[Gate 4A -> 4B]` `ws init` — exit `0`, at most 3 lines: `slug=demo`, the `.agent-ws` path, a `/p/demo/#/feed` URL, and `WARN: .agent-ws/ is not gitignored`.
- [ ] `[Gate 4A -> 4B]` `git status --short` — `.agent-ws/` is untracked and `.gitignore` was not created or edited.
- [ ] `[Gate 4A -> 4B]` `echo ".agent-ws/" > .gitignore && ws init` — same slug, no `WARN`, and `.agent-ws/plan.md` is unchanged.
- [ ] `[Gate 4A -> 4B]` `ws url; ws url plan; ws url plan:T1; ws url projects` — four one-line links: `…/p/demo/#/feed`, `…/#/plan`, `…/#/plan#T1`, and the base URL with `/`.
- [ ] `[Gate 4A -> 4B]` `WS_BASE_URL=https://ws.example/ ws url` and `ws url --port 8080` — the link base follows the override. (Nothing serves these links until Stage `1.3`.)

## 2. Multi-Worktree Status

- [ ] `[Gate 4A -> 4B]` `ws status "started" --state working` — one line, `seq=1 agent=main state=working`.
- [ ] `[Gate 4A -> 4B]` `git worktree add -q -b feature/x ../linked && (cd ../linked && ws status "from the worktree")` — `seq=2 agent=feature-x`, and no `../linked/.agent-ws` exists.
- [ ] `[Gate 4A -> 4B]` `(cd ../linked && WS_AGENT_ID=reviewer ws status "env id" --task T1 --parent main)` then `ws status "flag id" --agent solo --state done` — `agent=reviewer`, then `agent=solo`.
- [ ] `[Gate 4A -> 4B]` `cat .agent-ws/events.jsonl` — four records in `seq` order with the agents above; the third carries `task_id` and `parent_agent`.

## 3. Plan

```bash
cat > .agent-ws/plan.md <<'PLAN'
# Plan

## Phase One

- [ ] [T1] first task
- [ ] write the docs

## Phase Two

- [ ] [T2] second task
PLAN
```

- [ ] `[Gate 4A -> 4B]` `ws plan read` prints the file as written; `ws plan read --section phase-two` prints only that heading and its task.
- [ ] `[Gate 4A -> 4B]` `ws plan check T1 shipped and verified` — `task=T1 checked=true changed=true`; `ws plan read` shows `[x]` with the note.
- [ ] `[Gate 4A -> 4B]` Repeat the same command — `changed=false`.
- [ ] `[Gate 4A -> 4B]` Insert a few lines above `T2` in an editor, then `(cd ../linked && ws plan check T2)` — the right task is checked in the main repository's plan.
- [ ] `[Gate 4A -> 4B]` `ws plan check write-the-docs` then `ws plan check write-the-docs --uncheck` — the text anchor works both ways.

## 4. Speed, JSON and Errors

- [ ] `[Gate 4A -> 4B]` `time ws status "quick"` and `time ws plan read >/dev/null` — both feel instant.
- [ ] `[Gate 4A -> 4B]` `ws init --json`, `ws status "j" --json`, `ws url --json`, `ws plan read --json` and `ws plan check T1 --json` — each pipes cleanly into `python3 -m json.tool`, with `snake_case` keys.
- [ ] `[Gate 4A -> 4B]` `ws status "ansi" | cat -v; ws --help | cat -v` — no `^[` escape sequences.
- [ ] `[Gate 4A -> 4B]` `ws plan check NOPE` and `ws plan read --section nope` — exit `1`, one `PlanAnchorNotFound` line, no usage text.
- [ ] `[Gate 4A -> 4B]` `ws plan check`, `ws status`, `ws status x --state nope`, `ws url nope`, `ws --nope` — each exits `2` with one understandable line.
- [ ] `[Gate 4A -> 4B]` `ws --help` and `ws --version` — exit `0`; only `init`, `url`, `status` and `plan` (plus `help`) are listed.

## 5. Lead Sign-Off

- [ ] `[Human / Gate 4B]` Confirm the terse output is what you want agents to read, and the links are clickable in your terminal.
- [ ] `[Human / Gate 4B]` Confirm the `.gitignore` warning (warn, never edit) and the error messages are acceptable.
- [ ] `[Human / Gate 4B]` Record Stage `1.2` Gate 4B sign-off in `docs/worklog.md`.

## Cleanup

```bash
cd / && rm -rf "$SANDBOX" && unset SANDBOX XDG_CONFIG_HOME
```
