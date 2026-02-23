#!/usr/bin/env sh
set -e

# taipir installer
# Usage: curl -fsSL https://raw.githubusercontent.com/srmullen/taipir/main/install.sh | sh

REPO="srmullen/taipir"
BIN_DIR="/usr/local/bin"
BIN_NAME="taipir"

# Detect OS
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
case "$OS" in
  linux)  ;;
  darwin) ;;
  *)
    echo "Unsupported OS: $OS"
    echo "Please download a binary manually from https://github.com/${REPO}/releases"
    exit 1
    ;;
esac

# Detect architecture
ARCH=$(uname -m)
case "$ARCH" in
  x86_64)        ARCH="amd64" ;;
  arm64|aarch64) ARCH="arm64" ;;
  *)
    echo "Unsupported architecture: $ARCH"
    echo "Please download a binary manually from https://github.com/${REPO}/releases"
    exit 1
    ;;
esac

# Fetch the latest release tag (no jq required)
LATEST=$(curl -fsSL "https://api.github.com/repos/${REPO}/releases/latest" \
  | grep '"tag_name"' \
  | sed 's/.*"tag_name": *"\([^"]*\)".*/\1/')

if [ -z "$LATEST" ]; then
  echo "Could not determine the latest release. Check https://github.com/${REPO}/releases"
  exit 1
fi

VERSION="${LATEST#v}"
ARCHIVE="taipir_${VERSION}_${OS}_${ARCH}.tar.gz"
URL="https://github.com/${REPO}/releases/download/${LATEST}/${ARCHIVE}"

echo "Installing taipir ${LATEST} (${OS}/${ARCH})..."

TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT

curl -fsSL "$URL" -o "${TMP}/${ARCHIVE}"
tar -xzf "${TMP}/${ARCHIVE}" -C "$TMP"

# Install binary (use sudo only if we cannot write to the target directory)
if [ -w "$BIN_DIR" ]; then
  mv "${TMP}/${BIN_NAME}" "${BIN_DIR}/${BIN_NAME}"
else
  sudo mv "${TMP}/${BIN_NAME}" "${BIN_DIR}/${BIN_NAME}"
fi

echo "taipir ${LATEST} installed to ${BIN_DIR}/${BIN_NAME}"
"${BIN_DIR}/${BIN_NAME}" --help > /dev/null 2>&1 && echo "Installation verified." || true
