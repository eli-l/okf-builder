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
# Cross-compiles the four binaries for <os>/<arch>, assembles the same
# archive layout that release.yml uses, and writes the packed file to
# dist/. The archive contains NO Go source — only the pre-compiled
# binaries under scripts/, the legacy bash scripts under scripts/legacy/,
# the example bundle, and the docs. Prints the archive layout so you
# can eyeball it before tagging.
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

STAGING="$(mktemp -d)"
trap 'rm -rf "$STAGING"' EXIT

ROOT="okf-builder_${VERSION}_${OS}_${ARCH}"

echo "==> cross-compiling ${OS}/${ARCH} (CGO disabled, stripped)"
echo "    go: $(go version)"
(
  cd src
  for bin in okf-validate okf-regenerate-index okf-check-links okf-migrate-v01-to-v02; do
    go build -trimpath -buildvcs=false -ldflags "-s -w" \
      -o "${STAGING}/${bin}${EXT}" \
      "./cmd/${bin}"
  done
)

echo "==> inspecting binaries"
file "$STAGING"/*

echo "==> assembling archive root: $ROOT"
# Final archive layout (stripped of Go source + rebuild tooling):
#   ROOT/
#   ├── scripts/              # pre-compiled binaries
#   │   ├── okf-validate
#   │   ├── okf-regenerate-index
#   │   ├── okf-check-links
#   │   ├── okf-migrate-v01-to-v02
#   │   └── legacy/          # deprecated bash validators
#   ├── examples/
#   ├── SKILL.md
#   ├── README.md
#   ├── LICENSE
#   ├── Makefile
#   └── .gitignore
# The src/ directory is intentionally NOT shipped so consumers don't
# pull down 5k+ lines of Go source just to use the binaries. The
# build-archive.sh script is also excluded — consumers either use the
# shipped binaries as-is, or clone the repo at the tagged commit to
# rebuild. The legacy bash validators stay so anyone still pinned on
# v0.1 has a fallback path.
mkdir -p "$ROOT/scripts/legacy"
cp SKILL.md README.md LICENSE Makefile .gitignore "$ROOT/"
cp -R examples "$ROOT/"
cp -R src/scripts/legacy "$ROOT/scripts/"
mv "$STAGING"/* "$ROOT/scripts/"
rmdir "$STAGING"

echo "==> archive layout"
find "$ROOT" -type f | sort

echo "==> packing"
mkdir -p dist
if [[ "$ARCHIVE" == "tar.gz" ]]; then
  tar -C . -czf "dist/${ROOT}.tar.gz" "$ROOT"
else
  (cd "$ROOT" && zip -qr "../dist/${ROOT}.zip" .)
fi
ls -lh "dist/${ROOT}.${ARCHIVE}"

echo "==> done"
rm -rf "$ROOT"