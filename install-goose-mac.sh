#!/bin/bash

set -euo pipefail

VERSION="${VERSION:-v3.26.0}"
ARCH="$(uname -m)"

case "$ARCH" in
  arm64)
    BINARY_ARCH="arm64"
    ;;
  x86_64)
    BINARY_ARCH="x86_64"
    ;;
  *)
    echo "Unsupported macOS architecture: $ARCH" >&2
    exit 1
    ;;
esac

INSTALL_DIR="${INSTALL_DIR:-$HOME/.local/bin}"
TMP_FILE="$(mktemp)"
DOWNLOAD_URL="https://github.com/pressly/goose/releases/download/${VERSION}/goose_darwin_${BINARY_ARCH}"

mkdir -p "$INSTALL_DIR"

curl -fL "$DOWNLOAD_URL" -o "$TMP_FILE"
install -m 0755 "$TMP_FILE" "$INSTALL_DIR/goose"
rm -f "$TMP_FILE"

echo "Installed goose ${VERSION} to $INSTALL_DIR/goose"
echo "Make sure $INSTALL_DIR is in your PATH"
