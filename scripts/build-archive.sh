#!/usr/bin/env bash
#
# build-archive.sh — local mirror of the release pipeline.
#
# Usage:
#   scripts/build-archive.sh <os> <arch> [version]
#
#   os      linux | darwin | windows
#   arch    amd64 | arm64
#   version defaults to "dev" (use the literal string when not on a tag)
#
# Cross-compiles the four binaries for <os>/<arch>, assembles the same
# archive layout that release.yml uses, and writes the packed file to
# dist/. Prints the archive layout so you can eyeball it before tagging.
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

# Prefer gvm-managed Go and pin to the exact patch required by src/go.mod.
# We avoid sourcing gvm directly because its helper scripts use `set -u`
# and reference several unbound env vars; just point PATH at the gvm Go
# install instead.
#
# Try the exact required version first, then fall back to the newest
# installed 1.26.x so the script keeps working as 1.26.7 / 1.26.8 / ...
# get released without a script update.
GVM_GO_BIN=""
for candidate in "$HOME/.gvm/gos/go1.26.6/bin" \
                   $(ls -d "$HOME/.gvm/gos"/go1.26.*/bin 2>/dev/null | sort -rV); do
  if [[ -x "$candidate/go" ]]; then
    GVM_GO_BIN="$candidate"
    break
  fi
done
if [[ -n "$GVM_GO_BIN" ]]; then
  export PATH="$GVM_GO_BIN:$PATH"
fi

export GOOS="$OS"
export GOARCH="$ARCH"
export CGO_ENABLED="0"

# Resolve repo root (this script lives in scripts/, so one level up).
REPO="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$REPO"

STAGING="$(mktemp -d)"
trap 'rm -rf "$STAGING"' EXIT

ROOT="okf-builder_${VERSION}_${OS}_${ARCH}"

echo "==> cross-compiling ${OS}/${ARCH} (CGO disabled, stripped)"
echo "    go: $(go version) (required by src/go.mod: go 1.26.6)"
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
mkdir -p "$ROOT/bin"
cp SKILL.md README.md LICENSE Makefile .gitignore "$ROOT/"
cp -R src scripts-bash examples "$ROOT/"
rm -rf "$ROOT/src/build" "$ROOT/build"
mv "$STAGING"/* "$ROOT/bin/"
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