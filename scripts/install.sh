#!/usr/bin/env bash
# Build and install the Codex × OpenCode Connector.
#
# Usage:
#   ./scripts/install.sh                 # install to ~/.local/bin
#   PREFIX=$HOME/bin ./scripts/install.sh
#   ./scripts/install.sh --build-only
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BIN_NAME="codex-opencode-executor"
BUILD_DIR="$ROOT/bin"
BUILD_ONLY=0

for arg in "$@"; do
  case "$arg" in
    --build-only) BUILD_ONLY=1 ;;
    -h|--help)
      sed -n '2,10p' "$0" | sed 's/^# \{0,1\}//'
      exit 0
      ;;
    *)
      echo "unknown argument: $arg" >&2
      exit 2
      ;;
  esac
done

if ! command -v go >/dev/null 2>&1; then
  echo "error: Go is not installed or not on PATH." >&2
  echo "Install Go 1.26.3+ from https://go.dev/dl/ and retry." >&2
  exit 1
fi

GO_VERSION="$(go env GOVERSION 2>/dev/null | sed 's/^go//')"
echo "Using Go ${GO_VERSION:-unknown}"

mkdir -p "$BUILD_DIR"
echo "Building $BIN_NAME..."
( cd "$ROOT" && go build -trimpath -o "$BUILD_DIR/$BIN_NAME" ./cmd/codex-opencode-executor )

BIN_PATH="$BUILD_DIR/$BIN_NAME"
if [ ! -x "$BIN_PATH" ]; then
  echo "error: build did not produce $BIN_PATH" >&2
  exit 1
fi

if [ "$BUILD_ONLY" -eq 1 ]; then
  echo "Built: $BIN_PATH"
  exit 0
fi

PREFIX="${PREFIX:-$HOME/.local}"
INSTALL_DIR="$PREFIX/bin"
mkdir -p "$INSTALL_DIR"
install -m 0755 "$BIN_PATH" "$INSTALL_DIR/$BIN_NAME"

echo
echo "Installed: $INSTALL_DIR/$BIN_NAME"
echo
echo "Register it with Codex:"
echo
echo "  codex mcp add codex-opencode-executor \\"
echo "    --env OPENCODE_MODE=local \\"
echo "    --env CODEX_OPENCODE_EXECUTOR_DEFAULT_MODEL=opencode-go/deepseek-v4.1-flash \\"
echo "    --env CODEX_OPENCODE_EXECUTOR_DEFAULT_AGENT=build \\"
echo "    --env CODEX_OPENCODE_EXECUTOR_PERMISSION_MODE=inherit \\"
echo "    --env CODEX_OPENCODE_EXECUTOR_ISOLATION_MODE=auto \\"
echo "    -- \"$INSTALL_DIR/$BIN_NAME\""
echo
echo "Then restart Codex and call handoff_health."
