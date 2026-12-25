#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

UI_IMAGE="${AGENT_WS_UI_IMAGE:-agent-ws-ui:dev}"
PNPM_STORE_HOST="${PNPM_STORE_DIR:-${WS_ROOT:-$HOME/ws}/ws-cache/pnpm}"
mkdir -p "$PNPM_STORE_HOST"

if ! docker image inspect "$UI_IMAGE" >/dev/null 2>&1; then
  docker build -f docker/ui.Dockerfile -t "$UI_IMAGE" .
fi

if [[ ! -f "$ROOT_DIR/ui/node_modules/.modules.yaml" ]]; then
  docker run --rm \
    --user "$(id -u):$(id -g)" \
    -e PNPM_STORE_DIR=/pnpm-store \
    -e PNPM_CONFIG_STORE_DIR=/pnpm-store \
    -v "$ROOT_DIR:/workspace" \
    -v "$PNPM_STORE_HOST:/pnpm-store" \
    "$UI_IMAGE" \
    pnpm install --frozen-lockfile
fi

docker run --rm \
  --user "$(id -u):$(id -g)" \
  -e PNPM_STORE_DIR=/pnpm-store \
  -e PNPM_CONFIG_STORE_DIR=/pnpm-store \
  -v "$ROOT_DIR:/workspace" \
  -v "$PNPM_STORE_HOST:/pnpm-store" \
  "$UI_IMAGE" \
  pnpm test:unit "$@"
