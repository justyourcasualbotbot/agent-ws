#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

APP_NAME="agent-ws-dev-ui"
PORT="${AGENT_WS_UI_PORT:-20001}"
BIND="${AGENT_WS_UI_BIND:-127.0.0.1}"
DAEMON_PORT="${AGENT_WS_DAEMON_PORT:-20000}"

UI_IMAGE="${AGENT_WS_UI_IMAGE:-agent-ws-ui:dev}"
PNPM_STORE_HOST="${PNPM_STORE_DIR:-${WS_ROOT:-$HOME/ws}/ws-cache/pnpm}"
mkdir -p "$PNPM_STORE_HOST"
DOCKER_MEM_LIMIT="${WS_MEMORY_LIMIT:-4g}"

CONTAINER_NAME="agent-ws-dev-ui-$$"
CHILD_PID=""
PORTMAP_CLAIMED=0
cleanup() {
  if [[ -n "$CHILD_PID" ]] && kill -0 "$CHILD_PID" 2>/dev/null; then
    docker stop -t 2 "$CONTAINER_NAME" >/dev/null 2>&1 || true
    wait "$CHILD_PID" 2>/dev/null || true
  fi
  if [[ "$PORTMAP_CLAIMED" -eq 1 ]]; then
    PORTMAP_CLAIMED=0
    "$ROOT_DIR/scripts/portmap.sh" release --app "$APP_NAME" --port "$PORT" >/dev/null 2>&1 || true
  fi
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

claim_rc=0
"$ROOT_DIR/scripts/portmap.sh" claim \
  --app "$APP_NAME" \
  --port "$PORT" \
  --bind "$BIND" \
  --purpose "agent-ws Vite TypeScript dev server (dashboard UI)" \
  --pid "$$" \
  --no-prompt || claim_rc=$?

if [[ "$claim_rc" -eq 0 ]]; then
  PORTMAP_CLAIMED=1
elif [[ "$claim_rc" -ne 3 ]]; then
  exit "$claim_rc"
fi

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

DOCKER_ARGS=(
  run --rm --init
  --name "$CONTAINER_NAME"
  --memory "$DOCKER_MEM_LIMIT" --memory-swap "$DOCKER_MEM_LIMIT"
  --user "$(id -u):$(id -g)"
  -e PNPM_STORE_DIR=/pnpm-store
  -e PNPM_CONFIG_STORE_DIR=/pnpm-store
  -v "$ROOT_DIR:/workspace"
  -v "$PNPM_STORE_HOST:/pnpm-store"
)

if [[ "$(uname -s)" == "Linux" ]]; then
  # Host networking lets the container reach a loopback-bound daemon; Vite
  # itself binds the host loopback address.
  DOCKER_ARGS+=(
    --network host
    -e PORT="$PORT"
    -e VITE_HOST="$BIND"
    -e AGENT_WS_DAEMON_URL="${AGENT_WS_DAEMON_URL:-http://127.0.0.1:${DAEMON_PORT}}"
  )
else
  # Docker Desktop: publish on the host bind address and reach the host daemon
  # through host.docker.internal.
  DOCKER_ARGS+=(
    --add-host=host.docker.internal:host-gateway
    -p "${BIND}:${PORT}:20001"
    -e PORT=20001
    -e VITE_HOST=0.0.0.0
    -e AGENT_WS_DAEMON_URL="${AGENT_WS_DAEMON_URL:-http://host.docker.internal:${DAEMON_PORT}}"
  )
fi

DEV_CMD=(sh -c 'pnpm install --frozen-lockfile && exec pnpm dev "$@"' sh "$@")

if [[ -t 0 && -t 1 ]]; then
  docker "${DOCKER_ARGS[@]}" -it "$UI_IMAGE" "${DEV_CMD[@]}"
else
  docker "${DOCKER_ARGS[@]}" "$UI_IMAGE" "${DEV_CMD[@]}" &
  CHILD_PID=$!
  wait "$CHILD_PID"
fi
