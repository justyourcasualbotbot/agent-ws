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

has_pkg_arg=0
for arg in "$@"; do
  if [[ "$arg" != -* ]]; then
    has_pkg_arg=1
    break
  fi
done

if (( has_pkg_arg == 1 )); then
  CGO_ENABLED=1 go test -race -timeout 60s "$@"
else
  CGO_ENABLED=1 go test -race -timeout 60s "$@" ./...
fi
