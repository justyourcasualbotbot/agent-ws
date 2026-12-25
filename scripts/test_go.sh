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

# A positional argument is a package only if it is not the value of a preceding
# flag (e.g. `-run TestFoo`). Everything after -args belongs to the test binary.
has_pkg_arg=0
skip_next=0
for arg in "$@"; do
  if (( skip_next == 1 )); then
    skip_next=0
    continue
  fi
  case "${arg/#--/-}" in
    -args) break ;;
    -run | -skip | -bench | -benchtime | -blockprofilerate | -count | -cpu | \
      -fuzz | -fuzztime | -fuzzminimizetime | -list | -parallel | -shuffle | \
      -timeout | -covermode | -coverpkg | -coverprofile | -cpuprofile | \
      -memprofile | -memprofilerate | -blockprofile | -mutexprofile | \
      -mutexprofilefraction | -trace | -outputdir | -tags | -ldflags | \
      -gcflags | -asmflags | -mod | -modfile | -overlay | -pgo | -buildmode | \
      -exec | -toolexec | -o | -p | -vet)
      skip_next=1
      ;;
    -*) ;;
    *)
      has_pkg_arg=1
      break
      ;;
  esac
done

if (( has_pkg_arg == 1 )); then
  CGO_ENABLED=1 go test -race -timeout 60s "$@"
else
  # Packages go first so that a trailing -args cannot swallow them.
  CGO_ENABLED=1 go test -race -timeout 60s ./... "$@"
fi
