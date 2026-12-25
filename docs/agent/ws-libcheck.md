# `ws-libcheck` — check before you build

Run this before starting any new universal (domain-free) library, module or workspace.
It reports whether an existing repository already covers the capability.

## Usage

```bash
ws-libcheck --capability <keywords> --lang <token> [flags]
```

Build and install it from the `agent-ws` repository so other repositories can use it:

```bash
./scripts/build_go.sh                                          # writes ./build/ws-libcheck
ln -sf "$PWD/build/ws-libcheck" "$HOME/.local/bin/ws-libcheck" # ~/.local/bin must be on PATH
```

| Flag | Meaning |
|---|---|
| `--capability` | Required. Comma- or space-separated keywords, e.g. `"error handling"` or `"error,result"`. |
| `--lang` | Required. One of `go`, `typescript`, `cpp23`, `embedded-c`, `embedded-cpp20`, `python`. |
| `--orgs` | GitHub organisations to scan. Default `ws-base-libs,ws-workspaces,ws-sandboxes`. |
| `--ws-root` | Workspace root. Default `$WS_ROOT`, else `~/ws`. |
| `--offline` | Skip GitHub; check only the local `ws-libs`, `ws-workspaces` and `ws-sandboxes` directories. |
| `--json` | Emit `snake_case` JSON instead of plain text. |
| `--help`, `--version` | Show usage or version. |

The live scan needs the `gh` CLI, installed and authenticated. It lists at most 200
repositories per organisation.

## Exit codes

| Code | Meaning |
|---|---|
| `0` | `VERDICT: build_new` (also `--help` and `--version`). |
| `10` | `VERDICT: review_and_extend`. |
| `1` | `RemoteUnavailable` (severity degraded) or another runtime error. No verdict is printed. |
| `2` | `InvalidQuery` (severity recoverable): missing or unknown flag, bad value, or `--offline` without a workspace root. |

`10` is a result, not a failure. Do not let `set -e` or a CI step treat it as one.

## Standing rule

On `review_and_extend`:

> review and extend via additive backward-compatible PR; do not delete existing APIs unless explicitly instructed; flag major issues

Read each match before deciding. On `RemoteUnavailable`, fix `gh` access or re-run with
`--offline`, and treat an offline `build_new` as provisional: it only covers what is cloned.

## Matching

- A repository matches when **any** keyword appears as a word in its name, topics or
  description, or as part of its name. Results are ordered by the number of matched
  keywords, then by name, then by organisation.
- Plurals: keywords and repository words both lose a trailing `s` when longer than three
  characters and not ending in `ss`, `us` or `is`. So `errors` and `error` give the same
  result, while `status`, `bus`, `class` and `redis` are left intact.
- Words that only repeat `--lang` are ignored (`go`/`golang`, `typescript`/`ts`,
  `cpp23`/`c++23`/`c++`/`cpp`, `python`/`py`, `embedded`/`c`,
  `embedded`/`cpp20`/`c++20`/`c++`/`cpp`, each only for its own language). If the query
  has nothing else, they are kept as keywords and will match broadly.
- A repository is identified by organisation and name. A local clone belongs to the
  organisation of its directory (`ws-libs` is `ws-base-libs`; `ws-workspaces` and
  `ws-sandboxes` map to themselves) and merges only with that remote repository.
- A `ws-<name>-<lang>` suffix decides the language. The un-suffixed `ws-error`,
  `ws-eventbus` and `ws-config` are C++23. Other repositories are classified from topics,
  description and local marker files.
- Libraries whose language cannot be determined are left out. Workspace and sandbox
  repositories with no determinable language match every `--lang`.
- `build_new` is only as good as the keywords. Try a synonym before building.

## Examples

```bash
ws-libcheck --capability error --lang go              # exit 10: ws-error-go
ws-libcheck --capability error --lang cpp23           # exit 10: ws-config, ws-error, ws-error-cpp23
ws-libcheck --capability "quantum flux" --lang go     # exit 0:  build_new
ws-libcheck --capability error --lang cpp23 --offline # local clones only
ws-libcheck --capability error --lang go --json
```

## Output

Plain text, in order: `VERDICT:`, `QUERY:`, `SCANNED:`, one `MATCH:` line (plus an indented
description) per repository, then `RULE:` when something matched. Output never contains
ANSI codes.

```text
SCANNED: local=<N> remote=<M> (<org>=<count>, ...)
SCANNED: local=<N> remote=0 (offline)
MATCH: <org>/<name> [<languages>] source=<local|remote|both> matched=<kw,...> url=<url> path=<local_path>
```

`url=` is omitted for `source=local`, and `path=` for `source=remote` (not cloned). Check the
`SCANNED:` counts before trusting `build_new`: `local=0` may mean a wrong `--ws-root`.

JSON fields: `capability`, `keywords`, `lang`, `offline`, `orgs`, `ws_root`, `scanned_local`,
`scanned_remote`, `scanned_by_org` (a list of `{org, count}`; empty offline), `verdict`,
`rule` (empty for `build_new`) and `matches`. Each match has `name`, `org`, `source`
(`local`, `remote` or `both`), `languages`, `description`, `url`, `local_path` (relative to
`ws_root`) and `matched_keywords`. Errors go to stderr as text, also with `--json`.
