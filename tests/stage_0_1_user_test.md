# Stage 0.1 User Verification Checklist — Cold-Reader Docs & Dev Ergonomics

This checklist validates Stage `0.1` developer onboarding, documentation clarity, CLI ergonomics, and `portmap` usability from a cold-reader perspective.

> **Scope note:** Automated formatting, linting, builds, unit/integration tests, and end-to-end smoke checks are already verified before Gate 4. Do **not** re-run those automated suites as part of this checklist.

## Tag Legend

- `[Gate 4A -> 4B]` — Cold-reader walkthrough and ergonomics checks executed in Gate 4A and reported for Lead review.
- `[Human / Gate 4B]` — Final human review and sign-off items.

---

## Prerequisites & Setup

Run from the repository root, in one shell:

```bash
# Confirm this is the project root.
test -f go.mod && test -d scripts && echo "project root OK"

# Defaults used by the project scripts.
export WS_ROOT="${WS_ROOT:-$HOME/ws}"
export PATH="$HOME/.local/bin:$PATH"

# Precondition: binaries already built by the earlier automated gates.
ls -l build/ws build/ws-libcheck
```

If either binary is missing, stop and report it; the earlier gates have not completed on this checkout.

---

## 1. Cold-Reader Documentation Walkthrough

- [ ] `[Gate 4A -> 4B]` Read `README.md` from start to finish as a brand-new contributor with no prior project context. Confirm the overview, prerequisites, quick start, reserved ports (`127.0.0.1:20000` and `127.0.0.1:20001`), canonical command table, and repository layout are clear and free of internal workflow jargon.
- [ ] `[Gate 4A -> 4B]` Read `docs/dev/setup.md` from start to finish. Confirm each step (prerequisites, shared cache env vars, first-run workflow, local dev servers, port checks, troubleshooting) is self-contained and copy-pasteable.
- [ ] `[Gate 4A -> 4B]` Confirm every script referenced in `README.md` and `docs/dev/setup.md` exists under `scripts/` and is executable (`ls -l scripts/`).
- [ ] `[Gate 4A -> 4B]` Confirm `README.md`, `docs/dev/setup.md`, and `scripts/*.sh` contain zero hardcoded absolute host paths (only repo-relative paths, `$HOME`, or `${WS_ROOT:-$HOME/ws}`).
- [ ] `[Gate 4A -> 4B]` Confirm documented ports (`20000` for `agent-ws-daemon`, `20001` for `agent-ws-dev-ui`) match `scripts/dev_go.sh`, `scripts/dev_ui.sh`, and `ui/vite.config.ts`.
- [ ] `[Gate 4A -> 4B]` Run the prerequisite version checks documented in `docs/dev/setup.md` (`go version`, `golangci-lint --version`, `docker version`) and verify the expected output descriptions match reality.

## 2. CLI Ergonomics (`ws` and `ws-libcheck`)

- [ ] `[Gate 4A -> 4B]` Run `./build/ws --help` and `./build/ws` (bare invocation). Confirm clean usage output, readable description, visible flags, and exit code `0`.
- [ ] `[Gate 4A -> 4B]` Run `./build/ws --version`. Confirm concise output (`ws version 0.1.0-dev`) and exit code `0`.
- [ ] `[Gate 4A -> 4B]` Run `./build/ws-libcheck --help` and `./build/ws-libcheck` (bare invocation). Confirm clean usage output, readable description, visible flags, and exit code `0`.
- [ ] `[Gate 4A -> 4B]` Run `./build/ws-libcheck --version`. Confirm concise output (`ws-libcheck version 0.1.0-dev`) and exit code `0`.
- [ ] `[Gate 4A -> 4B]` Run `./build/ws --unknown-flag` and `./build/ws-libcheck --unknown-flag`. Confirm concise, readable stderr error messages (no noisy usage walls) and non-zero exit status.

## 3. Portmap Wrapper & Dev Wrapper Ergonomics

- [ ] `[Gate 4A -> 4B]` Run `./scripts/portmap.sh --help` and `./scripts/portmap.sh list`. Confirm clear output and confirm `agent-ws-daemon` (`20000`) and `agent-ws-dev-ui` (`20001`) appear cleanly in the registry.
- [ ] `[Gate 4A -> 4B]` Verify missing-tool fallback clarity by running `OPS_TOOLKIT_HOME="$(mktemp -d)" PATH="/usr/bin:/bin" ./scripts/portmap.sh list`. Confirm exit code `3` and a clear, actionable install message on stderr.
- [ ] `[Gate 4A -> 4B]` Run `./scripts/dev_go.sh --version`. Confirm it runs cleanly, prints `ws version 0.1.0-dev`, and leaves `agent-ws-daemon` (`20000`) reverted to `reserved` in `./scripts/portmap.sh list`.
- [ ] `[Gate 4A -> 4B]` Start `./scripts/dev_ui.sh`, confirm Vite listens on `http://127.0.0.1:20001` (for example via `curl -sI http://127.0.0.1:20001` returning `200 OK`), then stop it with `Ctrl-C` (interactive) or `SIGTERM` (background). Confirm `agent-ws-dev-ui` (`20001`) reverts to `reserved` in `./scripts/portmap.sh list` and `find ui -not -user "$(id -u)"` returns no root-owned files.

## 4. Lead Sign-Off

- [ ] `[Human / Gate 4B]` Review Gate 4A walkthrough notes and confirm `README.md` and `docs/dev/setup.md` meet readability and onboarding standards for a cold reader.
- [ ] `[Human / Gate 4B]` Confirm CLI naming, help text, and local port layout (`20000` / `20001`) match project expectations.
- [ ] `[Human / Gate 4B]` Record Stage `0.1` Gate 4B sign-off in `docs/worklog.md`.
