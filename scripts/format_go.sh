#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

if [[ -d "${HOME:-}/.local/bin" && ":$PATH:" != *":${HOME}/.local/bin:"* ]]; then
  export PATH="${HOME}/.local/bin:$PATH"
fi

mapfile -d '' go_files < <(
  find . \
    \( -path './.git' -o -path './build' -o -path './tmp' -o -path './ui/node_modules' -o -path './ui/dist' -o -path './.agent-ws' -o -path './.ws-cache-root' \) -prune \
    -o -type f -name '*.go' -print0
)

if (( ${#go_files[@]} > 0 )); then
  gofmt -w "${go_files[@]}"
fi
