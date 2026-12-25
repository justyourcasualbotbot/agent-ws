#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

if [[ -d "${HOME:-}/.local/bin" && ":$PATH:" != *":${HOME}/.local/bin:"* ]]; then
  export PATH="${HOME}/.local/bin:$PATH"
fi

export GOMODCACHE="${GOMODCACHE:-${WS_ROOT:-$HOME/ws}/ws-cache/go/mod}"
mkdir -p "$GOMODCACHE"

if [[ ! -f "$ROOT_DIR/ui/dist/index.html" ]]; then
  "$ROOT_DIR/scripts/build_ui.sh"
fi

mapfile -d '' go_files < <(
  find . \
    \( -path './.git' -o -path './build' -o -path './tmp' -o -path './ui/node_modules' -o -path './ui/dist' -o -path './.agent-ws' -o -path './.ws-cache-root' \) -prune \
    -o -type f -name '*.go' -print0
)

if (( ${#go_files[@]} > 0 )); then
  unformatted="$(gofmt -l "${go_files[@]}")"
  if ! test -z "$unformatted"; then
    echo "lint_go: unformatted Go files (run ./scripts/format_go.sh):" >&2
    echo "$unformatted" >&2
    exit 1
  fi
fi

go mod tidy -diff
go vet ./...
golangci-lint run ./...
