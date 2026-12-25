#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

if [[ -d "${HOME:-}/.local/bin" && ":$PATH:" != *":${HOME}/.local/bin:"* ]]; then
  export PATH="${HOME}/.local/bin:$PATH"
fi

export GOMODCACHE="${GOMODCACHE:-${WS_ROOT:-$HOME/ws}/ws-cache/go/mod}"
mkdir -p "$GOMODCACHE"

APP_NAME="agent-ws-daemon"
PORT="${AGENT_WS_DAEMON_PORT:-20000}"
BIND="${AGENT_WS_DAEMON_BIND:-127.0.0.1}"

CHILD_PID=""
PORTMAP_CLAIMED=0
cleanup() {
  if [[ -n "$CHILD_PID" ]] && kill -0 "$CHILD_PID" 2>/dev/null; then
    kill -TERM "$CHILD_PID" 2>/dev/null || true
    # Give the child up to 5s to shut down before forcing it.
    for _ in {1..50}; do
      kill -0 "$CHILD_PID" 2>/dev/null || break
      sleep 0.1
    done
    kill -KILL "$CHILD_PID" 2>/dev/null || true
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
  --purpose "agent-ws multi-project workspace daemon (HTTP API, SSE, embedded web UI)" \
  --pid "$$" \
  --no-prompt || claim_rc=$?

if [[ "$claim_rc" -eq 0 ]]; then
  PORTMAP_CLAIMED=1
elif [[ "$claim_rc" -ne 3 ]]; then
  exit "$claim_rc"
fi

if [[ ! -f "$ROOT_DIR/ui/dist/index.html" ]]; then
  "$ROOT_DIR/scripts/build_ui.sh"
fi

export AGENT_WS_DAEMON_PORT="$PORT"
export AGENT_WS_DAEMON_BIND="$BIND"

# Run a command as a tracked child so traps fire while it is still running.
run_child() {
  "$@" <&0 &
  CHILD_PID=$!
  local rc=0
  wait "$CHILD_PID" || rc=$?
  CHILD_PID=""
  return "$rc"
}

# `go run` does not forward SIGTERM to the program it starts, so build first and
# run the binary directly.
mkdir -p "$ROOT_DIR/build"
run_child go build -mod=readonly -o build/ws-dev ./cmd/ws
run_child "$ROOT_DIR/build/ws-dev" "$@"
