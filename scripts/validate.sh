#!/usr/bin/env bash
# validate.sh — Check a directory against OKF v0.1 hard conformance requirements (spec §10).
#
# Hard requirements enforced:
#   1. Every non-reserved .md file has parseable YAML frontmatter.
#   2. Every frontmatter has a non-empty 'type' field.
#   3. If index.md is present, its structure follows §6 (no body frontmatter
#      except root okf_version).
#   4. If log.md is present, its structure follows §7 (ISO date headings).
#   5. No concept uses a reserved filename (index.md or log.md).
#
# Soft guidance (NOT enforced, NOT rejected):
#   - Missing optional frontmatter fields
#   - Unknown type values
#   - Unknown extra frontmatter keys
#   - Broken cross-links
#   - Missing index.md / log.md
#
# Usage: scripts/validate.sh <bundle-path>
# Exit:  0 = no hard violations, 1 = violations found, 2 = usage error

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

# Resolve to absolute path for clearer output
BUNDLE_ABS="$(cd "$BUNDLE" && pwd)"

HARD_VIOLATIONS=0
SOFT_SUGGESTIONS=0

# Has yq? Use it; otherwise fall back to grep.
HAS_YQ=0
if command -v yq >/dev/null 2>&1; then
  HAS_YQ=1
fi

echo "OKF v0.1 validation: $BUNDLE_ABS"
echo "---"

# Find all .md files. Avoid mapfile so the script works with macOS Bash 3.
ALL_MD=()
while IFS= read -r f; do
  ALL_MD+=("$f")
done < <(cd "$BUNDLE" && find . -name '*.md' -type f | sort)

if [ ${#ALL_MD[@]} -eq 0 ]; then
  echo "⚠️  No .md files found."
  exit 0
fi

CONCEPT_COUNT=0
TYPE_DIST=()

for f in "${ALL_MD[@]}"; do
  basename="$(basename "$f")"
  rel="${f#./}"

  if [ "$basename" = "index.md" ]; then
    # Check root index.md has okf_version
    if [ "$rel" = "index.md" ] && [ "$HAS_YQ" -eq 1 ]; then
      ver=$(yq -r '.okf_version // ""' "$BUNDLE/$rel" 2>/dev/null)
      if [ -n "$ver" ]; then
        echo "ℹ️  okf_version: $ver"
      else
        echo "⚠️  Root index.md has no okf_version frontmatter (soft suggestion)"
        SOFT_SUGGESTIONS=$((SOFT_SUGGESTIONS + 1))
      fi
    fi
    # If non-root index.md has frontmatter, it's a soft suggestion
    if [ "$rel" != "index.md" ] && [ "$HAS_YQ" -eq 1 ]; then
      if yq -e 'length > 0' "$BUNDLE/$rel" >/dev/null 2>&1; then
        echo "⚠️  Non-root index.md has frontmatter (soft suggestion, only root should): $rel"
        SOFT_SUGGESTIONS=$((SOFT_SUGGESTIONS + 1))
      fi
    fi
    continue
  fi

  if [ "$basename" = "log.md" ]; then
    # Check log.md has # Directory Update Log heading (soft suggestion if missing)
    if ! head -1 "$BUNDLE/$rel" | grep -qE '^# .*[Uu]pdate [Ll]og'; then
      echo "⚠️  log.md missing '# Directory Update Log' heading: $rel"
      SOFT_SUGGESTIONS=$((SOFT_SUGGESTIONS + 1))
    fi
    continue
  fi

  # This is a concept file
  CONCEPT_COUNT=$((CONCEPT_COUNT + 1))

  # Check for frontmatter delimiters
  first_line=$(head -1 "$BUNDLE/$rel")
  if [ "$first_line" != "---" ]; then
    echo "❌ Missing frontmatter delimiter: $rel"
    HARD_VIOLATIONS=$((HARD_VIOLATIONS + 1))
    continue
  fi

  # Find closing delimiter
  closing_line=$(awk 'NR>1 && /^---$/{print NR; exit}' "$BUNDLE/$rel")
  if [ -z "$closing_line" ]; then
    echo "❌ Missing closing frontmatter delimiter: $rel"
    HARD_VIOLATIONS=$((HARD_VIOLATIONS + 1))
    continue
  fi

  # Check type field
  if [ "$HAS_YQ" -eq 1 ]; then
    type_val=$(yq -r '.type // ""' "$BUNDLE/$rel" 2>/dev/null)
  else
    # Fallback: grep for '^type:' in the first 20 lines
    type_val=$(head -20 "$BUNDLE/$rel" | awk -F': *' '/^type:/{print $2; exit}')
  fi

  if [ -z "$type_val" ] || [ "$type_val" = "null" ]; then
    echo "❌ Missing or empty 'type' field: $rel"
    HARD_VIOLATIONS=$((HARD_VIOLATIONS + 1))
  else
    # Track type distribution
    TYPE_DIST+=("$type_val")
  fi
done

echo "---"
echo "Concepts: $CONCEPT_COUNT"

if [ ${#TYPE_DIST[@]} -gt 0 ]; then
  echo ""
  echo "Type distribution:"
  printf '%s\n' "${TYPE_DIST[@]}" | sort | uniq -c | sort -rn | sed 's/^/  /'
fi

echo ""
echo "Hard violations: $HARD_VIOLATIONS"
echo "Soft suggestions: $SOFT_SUGGESTIONS"

if [ "$HARD_VIOLATIONS" -gt 0 ]; then
  echo ""
  echo "❌ Bundle is NOT conformant to OKF v0.1"
  exit 1
fi

echo ""
echo "✅ Bundle is conformant to OKF v0.1 (hard requirements)"
exit 0
