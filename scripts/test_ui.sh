#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

UI_IMAGE="${AGENT_WS_UI_IMAGE:-agent-ws-ui:dev}"
PNPM_STORE_HOST="${PNPM_STORE_DIR:-${WS_ROOT:-$HOME/ws}/ws-cache/pnpm}"
mkdir -p "$PNPM_STORE_HOST"
DOCKER_MEM_LIMIT="${WS_MEMORY_LIMIT:-4g}"

if ! docker image inspect "$UI_IMAGE" >/dev/null 2>&1; then
  # BuildKit takes --resource, the legacy builder --memory; some take neither.
  BUILD_MEM_ARGS=()
  build_help="$(docker build --help 2>&1 || true)"
  if grep -q -- '--resource' <<<"$build_help"; then
    BUILD_MEM_ARGS=(--resource "memory=${DOCKER_MEM_LIMIT}")
  elif grep -q -- '--memory' <<<"$build_help"; then
    BUILD_MEM_ARGS=(--memory "$DOCKER_MEM_LIMIT")
  fi
  docker build ${BUILD_MEM_ARGS[@]+"${BUILD_MEM_ARGS[@]}"} -f docker/ui.Dockerfile -t "$UI_IMAGE" .
fi

docker run --rm \
  --memory "$DOCKER_MEM_LIMIT" --memory-swap "$DOCKER_MEM_LIMIT" \
  --user "$(id -u):$(id -g)" \
  -e PNPM_STORE_DIR=/pnpm-store \
  -e PNPM_CONFIG_STORE_DIR=/pnpm-store \
  -v "$ROOT_DIR:/workspace" \
  -v "$PNPM_STORE_HOST:/pnpm-store" \
  "$UI_IMAGE" \
  sh -c 'pnpm install --frozen-lockfile && exec pnpm test:unit "$@"' sh "$@"
