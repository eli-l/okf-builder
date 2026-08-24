#!/usr/bin/env bash
#
# build-archive.sh — local mirror of the release pipeline.
#
# Usage:
#   src/scripts/build-archive.sh <os> <arch> [version]
#
#   os      linux | darwin | windows
#   arch    amd64 | arm64
#   version defaults to "dev" (use the literal string when not on a tag)
#
# Cross-compiles the four binaries for <os>/<arch> into dist/scripts/,
# copies SKILL.md into dist/, and packs the entire dist/ as a flat
# archive (no inner wrapper — `tar -C dist -czf ... .` so consumers
# extract directly to SKILL.md + scripts/). The legacy bash scripts
# under dist/scripts/legacy/ are already in place (committed to the
# repo) and ship with the archive as-is.
#
# Requires: bash, go (1.24+), tar, zip (only when os=windows).

set -euo pipefail

OS="${1:-}"
ARCH="${2:-}"
VERSION="${3:-dev}"

if [[ -z "$OS" || -z "$ARCH" ]]; then
  echo "usage: $0 <os> <arch> [version]" >&2
  echo "  os:   linux | darwin | windows" >&2
  echo "  arch: amd64 | arm64" >&2
  exit 2
fi

case "$OS" in
  linux|darwin) ARCHIVE=tar.gz ;;
  windows)      ARCHIVE=zip   ;;
  *)            echo "unknown os: $OS" >&2; exit 2 ;;
esac
case "$ARCH" in
  amd64|arm64) ;;
  *)           echo "unknown arch: $ARCH" >&2; exit 2 ;;
esac

# Cross-compile extension (Go won't auto-add it under -o).
EXT=""
[[ "$OS" == "windows" ]] && EXT=".exe"

# Prefer gvm-managed Go (e.g. go1.26.6) if available; fall back to whatever
# `go` is on PATH. CI installs go1.26 via actions/setup-go, but local
# developers usually have a different default. We avoid sourcing gvm
# directly because its helper scripts use `set -u` and reference several
# unbound env vars; just point PATH at the gvm Go install instead.
GVM_GO_BIN="$HOME/.gvm/gos/go1.26.6/bin"
if [[ -x "$GVM_GO_BIN/go" ]]; then
  export PATH="$GVM_GO_BIN:$PATH"
fi

export GOOS="$OS"
export GOARCH="$ARCH"
export CGO_ENABLED="0"

# Resolve repo root (this script lives in src/scripts/, so two levels up).
REPO="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$REPO"

echo "==> cross-compiling ${OS}/${ARCH} (CGO disabled, stripped)"
echo "    go: $(go version)"
mkdir -p dist/scripts
# Clear stale platform binaries from previous runs so the archive
# doesn't ship both linux and windows executables.
rm -f dist/scripts/okf-* dist/scripts/*.exe
(
  cd src
  for bin in okf-validate okf-regenerate-index okf-check-links okf-migrate-v01-to-v02; do
    go build -trimpath -buildvcs=false -ldflags "-s -w" \
      -o "../dist/scripts/${bin}${EXT}" \
      "./cmd/${bin}"
  done
)

echo "==> inspecting binaries"
file dist/scripts/*

echo "==> staging dist/ for archive"
# Copy SKILL.md (the only pre-existing file that ships in the archive).
# Legacy bash scripts are already in dist/scripts/legacy/ (committed).
cp SKILL.md dist/SKILL.md

echo "==> dist/ layout"
find dist -type f | sort

echo "==> packing (flat — cd dist && archive .)"
ROOT="okf-builder_${VERSION}_${OS}_${ARCH}"
if [[ "$ARCHIVE" == "tar.gz" ]]; then
  (cd dist && tar -czf "../${ROOT}.tar.gz" .)
else
  (cd dist && zip -qr "../${ROOT}.zip" .)
fi
ls -lh "${ROOT}.${ARCHIVE}"

echo "==> done"
