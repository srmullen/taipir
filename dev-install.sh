#!/usr/bin/env bash
set -euo pipefail

# Build and install taipir from local source for development.
# Install destination (in order of preference):
#   1. Wherever 'taipir' already lives in PATH
#   2. $GOBIN (if set)
#   3. $GOPATH/bin (if GOPATH is set)
#   4. ~/go/bin

REPO_ROOT="$(cd "$(dirname "$0")" && pwd)"
BIN_NAME="taipir"

# Determine install directory
if command -v "$BIN_NAME" >/dev/null 2>&1; then
    INSTALL_DIR="$(dirname "$(command -v "$BIN_NAME")")"
elif [ -n "${GOBIN:-}" ]; then
    INSTALL_DIR="$GOBIN"
elif [ -n "${GOPATH:-}" ]; then
    INSTALL_DIR="$GOPATH/bin"
else
    INSTALL_DIR="$HOME/go/bin"
fi

echo "Building taipir from source..."
cd "$REPO_ROOT"

git config core.hooksPath .githooks

make web

go vet ./...

TMPBIN="$(mktemp)"
trap 'rm -f "$TMPBIN"' EXIT

go build -o "$TMPBIN" .

echo "Installing to $INSTALL_DIR/$BIN_NAME..."
if [ -w "$INSTALL_DIR" ]; then
    mv "$TMPBIN" "$INSTALL_DIR/$BIN_NAME"
else
    sudo mv "$TMPBIN" "$INSTALL_DIR/$BIN_NAME"
fi

echo "Done. Verifying..."
"$INSTALL_DIR/$BIN_NAME" help >/dev/null
echo "$("$INSTALL_DIR/$BIN_NAME" help 2>&1 | head -1)"
