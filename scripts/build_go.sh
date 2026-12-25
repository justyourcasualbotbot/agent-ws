#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

if [[ -d "${HOME:-}/.local/bin" && ":$PATH:" != *":${HOME}/.local/bin:"* ]]; then
  export PATH="${HOME}/.local/bin:$PATH"
fi

export GOMODCACHE="${GOMODCACHE:-${WS_ROOT:-$HOME/ws}/ws-cache/go/mod}"
mkdir -p "$GOMODCACHE" "$ROOT_DIR/build"

if [[ ! -f "$ROOT_DIR/ui/dist/index.html" ]]; then
  "$ROOT_DIR/scripts/build_ui.sh"
fi

CGO_ENABLED=0 go build -mod=readonly ./ui
CGO_ENABLED=0 go build -mod=readonly -o build/ws ./cmd/ws
CGO_ENABLED=0 go build -mod=readonly -o build/ws-libcheck ./cmd/ws-libcheck
