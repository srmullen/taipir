#!/usr/bin/env bash
set -e

INSTALL_DIR="${INSTALL_DIR:-/usr/local/bin}"
BINARY="taipir"

echo "Building $BINARY..."
go build -o "$BINARY" .

echo "Installing to $INSTALL_DIR/$BINARY..."
mv "$BINARY" "$INSTALL_DIR/$BINARY"

echo "Done. Run '$BINARY' to get started."
