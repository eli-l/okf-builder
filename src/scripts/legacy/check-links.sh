#!/usr/bin/env bash
# legacy — see Makefile for the Go build
# check-links.sh — Find broken bundle-relative links in an OKF bundle.
#
# Scans all .md files for markdown links of the form (/path/to/x.md) where
# the path starts with /, and checks whether <bundle>/<path> exists.
#
# Usage: src/scripts/legacy/check-links.sh <bundle>
# Exit:  0 = no broken links, 1 = broken links found, 2 = usage error

set -u

if [ $# -ne 1 ]; then
  echo "Usage: $0 <bundle-path>" >&2
  exit 2
fi

BUNDLE="$1"

if [ ! -d "$BUNDLE" ]; then
  echo "ERROR: $BUNDLE is not a directory" >&2
  exit 2
fi

cd "$BUNDLE" || exit 1

# Find all bundle-relative .md links
LINKS=$(grep -rEho '\]\(/[^)]+\.md\)' . 2>/dev/null | tr -d ']()' | sort -u)

if [ -z "$LINKS" ]; then
  echo "No bundle-relative links found in $BUNDLE"
  exit 0
fi

BROKEN=0
TOTAL=0
while IFS= read -r p; do
  [ -z "$p" ] && continue
  TOTAL=$((TOTAL + 1))
  if [ -f ".$p" ]; then
    echo "✅ $p"
  else
    echo "❌ BROKEN: $p"
    BROKEN=$((BROKEN + 1))
  fi
done <<< "$LINKS"

echo ""
echo "Total links: $TOTAL"
echo "Broken:      $BROKEN"

if [ "$BROKEN" -gt 0 ]; then
  exit 1
fi
exit 0
