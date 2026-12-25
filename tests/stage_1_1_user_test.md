# Stage 1.1 User Verification Checklist — `ws-error-go` and `ws-libcheck`

This checklist validates, against the live workspace and GitHub, that `ws-libcheck` gives a
correct and readable answer and that its agent guide can be followed cold.

> **Scope note:** Automated formatting, linting, builds and test suites are verified before Gate 4. Do **not** re-run them as part of this checklist.

## Tag Legend

- `[Gate 4A -> 4B]` — Cold-reader walkthrough and live checks executed in Gate 4A and reported for Lead review.
- `[Human / Gate 4B]` — Final human review and sign-off items.

---

## Prerequisites & Setup

Run from the repository root (the `agent-ws` directory), in one shell:

```bash
# Confirm this is the project root.
test -f go.mod && test -d scripts && echo "project root OK"

export WS_ROOT="${WS_ROOT:-$HOME/ws}"
export PATH="$HOME/.local/bin:$PATH"

# Precondition: the binary is already built.
ls -l build/ws-libcheck

# Precondition: live GitHub checks need an authenticated gh.
gh auth status
```

If the binary is missing, stop and report it. Print `$?` immediately after each command
below to check its exit code.

---

## 1. Live `$WS_ROOT` + GitHub Checks

- [ ] `[Gate 4A -> 4B]` `./build/ws-libcheck --capability error --lang go` — exit `10`, `VERDICT: review_and_extend`, a `SCANNED:` line with non-zero `local=` and `remote=` counts, `ws-base-libs/ws-error-go` listed with `matched=error`, no `ws-error`, `ws-eventbus` or `ws-config`, and a final `RULE:` line.
- [ ] `[Gate 4A -> 4B]` `./build/ws-libcheck --capability error --lang cpp23` — exit `10`, both `ws-base-libs/ws-error` and `ws-base-libs/ws-error-cpp23` listed.
- [ ] `[Gate 4A -> 4B]` `./build/ws-libcheck --capability "quantum flux" --lang go` — exit `0`, `VERDICT: build_new`, a `SCANNED:` line with per-org counts, no `MATCH:` or `RULE:` line.
- [ ] `[Gate 4A -> 4B]` `./build/ws-libcheck --capability "event bus" --lang embedded-c` — exit `10`, `ws-base-libs/ws-bus-embedded-c` listed.
- [ ] `[Gate 4A -> 4B]` `./build/ws-libcheck --capability error --lang cpp23 --offline` — `SCANNED: ... remote=0 (offline)`, only `source=local` matches, each with a `path=` that exists under `$WS_ROOT`.
- [ ] `[Gate 4A -> 4B]` `./build/ws-libcheck --capability error --lang go --json | python3 -m json.tool` — parses, keys are `snake_case`.
- [ ] `[Gate 4A -> 4B]` `./build/ws-libcheck --capability error --lang go | cat -v` — no `^[` escape sequences.
- [ ] `[Gate 4A -> 4B]` `GH_CONFIG_DIR="$(mktemp -d)" GH_TOKEN= GITHUB_TOKEN= ./build/ws-libcheck --capability error --lang go` — exit `1`, a `RemoteUnavailable` message that suggests `--offline`, and no `VERDICT:` line.
- [ ] `[Gate 4A -> 4B]` `./build/ws-libcheck` and `./build/ws-libcheck --capability error --lang cobol` — exit `2` with a one-line `InvalidQuery` message. (Bare invocation exited `0` before this stage.)
- [ ] `[Gate 4A -> 4B]` `./build/ws-libcheck --help` and `--version` — exit `0`, readable.

## 2. Agent Guide Walkthrough

- [ ] `[Gate 4A -> 4B]` Read `docs/agent/ws-libcheck.md` with no other context. Run every command in its Examples section verbatim (with `export PATH="$PWD/build:$PATH"` first) and confirm each result matches its comment.
- [ ] `[Gate 4A -> 4B]` Confirm the guide's flag table matches `--help`, and that it is provider-neutral and states the additive-PR rule.

## 3. Lead Sign-Off

- [ ] `[Human / Gate 4B]` Confirm the matches and verdicts are the ones you would want an agent to act on, including the any-keyword matching rule.
- [ ] `[Human / Gate 4B]` Confirm the guide is acceptable as the pre-task instruction for agents.
- [ ] `[Human / Gate 4B]` Record Stage `1.1` Gate 4B sign-off in `docs/worklog.md`.
