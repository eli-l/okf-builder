#!/usr/bin/env bash
# legacy — see Makefile for the Go build
# regenerate-index.sh — Synthesize index.md from a directory's contents.
#
# Groups concepts by their 'type' frontmatter field, lists subdirectories last.
# Uses yq if available; falls back to a simple grep-based parser otherwise.
#
# Usage: src/scripts/legacy/regenerate-index.sh <directory> [--write]
#   --write   Write to <directory>/index.md (default: print to stdout)
# Exit:  0 = ok, 1 = error

set -u

WRITE=0
TARGET=""

while [ $# -gt 0 ]; do
  case "$1" in
    --write) WRITE=1; shift ;;
    -h|--help)
      echo "Usage: $0 <directory> [--write]"
      echo ""
      echo "Regenerate index.md for a directory by grouping concepts"
      echo "in <directory> by their 'type' frontmatter field."
      echo ""
      echo "Options:"
      echo "  --write   Write to <directory>/index.md (default: stdout)"
      echo "  -h        Show this help"
      exit 0
      ;;
    -*)
      echo "Unknown flag: $1" >&2
      exit 1
      ;;
    *)
      TARGET="$1"; shift ;;
  esac
done

if [ -z "$TARGET" ]; then
  echo "Usage: $0 <directory> [--write]" >&2
  exit 1
fi

if [ ! -d "$TARGET" ]; then
  echo "ERROR: $TARGET is not a directory" >&2
  exit 1
fi

cd "$TARGET" || exit 1

HAS_YQ=0
if command -v yq >/dev/null 2>&1; then
  HAS_YQ=1
fi

# Read frontmatter for a file. Returns "type|title|description" with empty
# fields if not present or unparseable.
read_frontmatter() {
  local f="$1"
  local type_val="" title_val="" desc_val=""

  if [ ! -f "$f" ]; then
    echo "||"
    return
  fi

  if [ "$HAS_YQ" -eq 1 ]; then
    type_val=$(yq -r '.type // ""' "$f" 2>/dev/null)
    title_val=$(yq -r '.title // ""' "$f" 2>/dev/null)
    desc_val=$(yq -r '.description // ""' "$f" 2>/dev/null)
  else
    # Fallback: grep frontmatter lines
    local in_fm=0
    while IFS= read -r line; do
      if [ "$line" = "---" ]; then
        if [ "$in_fm" -eq 0 ]; then
          in_fm=1
          continue
        else
          break
        fi
      fi
      if [ "$in_fm" -eq 1 ]; then
        case "$line" in
          type:*)        type_val=$(echo "$line" | sed 's/^type:[[:space:]]*//');;
          title:*)       title_val=$(echo "$line" | sed 's/^title:[[:space:]]*//' | sed 's/^["'"'"']//;s/["'"'"']$//');;
          description:*) desc_val=$(echo "$line" | sed 's/^description:[[:space:]]*//' | sed 's/^["'"'"']//;s/["'"'"']$//');;
        esac
      fi
    done < "$f"
  fi

  echo "${type_val}|${title_val}|${desc_val}"
}

# Collect concepts
declare -A BY_TYPE
ORDER=()

# Map of filename -> "type|title|desc"
declare -A CONCEPTS

for f in *.md; do
  [ -f "$f" ] || continue
  case "$f" in
    index.md|log.md) continue ;;
  esac

  IFS='|' read -r t title desc < <(read_frontmatter "$f")
  CONCEPTS["$f"]="$t|$title|$desc"
  if [ -n "$t" ] && [ -z "${BY_TYPE[$t]:-}" ]; then
    # First time we see this type, note its first appearance for ordering
    ORDER+=("$t")
  fi
done

# Collect subdirectories with index.md
SUBDIRS=()
for d in */; do
  [ -d "$d" ] || continue
  if [ -f "${d}index.md" ]; then
    SUBDIRS+=("$d")
  fi
done

# Output
if [ "$WRITE" -eq 1 ]; then
  OUT="./index.md"
  exec >"$OUT"
fi

# If bundle root, emit frontmatter
if [ -f "./index.md" ] && [ ! -f "../index.md" ]; then
  echo "---"
  echo "okf_version: \"0.1\""
  echo "---"
  echo ""
fi

# Group by type
if [ ${#ORDER[@]} -gt 0 ]; then
  # Sort types alphabetically
  printf '%s\n' "${ORDER[@]}" | sort | while IFS= read -r t; do
    if [ -z "$t" ]; then continue; fi
    echo "# $t"
    echo ""
    # Find all files with this type, sorted
    for f in $(printf '%s\n' "${!CONCEPTS[@]}" | sort); do
      IFS='|' read -r ft title desc <<< "${CONCEPTS[$f]}"
      if [ "$ft" = "$t" ]; then
        if [ -n "$desc" ]; then
          echo "* [$title]($f) — $desc"
        elif [ -n "$title" ]; then
          echo "* [$title]($f)"
        else
          echo "* $f"
        fi
      fi
    done
    echo ""
  done
fi

# Subdirectories
if [ ${#SUBDIRS[@]} -gt 0 ]; then
  echo "# Subdirectories"
  echo ""
  for d in $(printf '%s\n' "${SUBDIRS[@]}" | sort); do
    # Try to read subdir's index.md first descriptive paragraph as description
    # Skip headings, blank lines, and bullet list items
    desc=""
    if [ -f "${d}index.md" ]; then
      desc=$(awk '
        /^#/        { next }
        /^\s*$/     { next }
        /^\s*[-*+]/ { next }
        { print; exit }
      ' "${d}index.md")
    fi
    if [ -n "$desc" ]; then
      echo "* [${d%/}]($d) — $desc"
    else
      echo "* [${d%/}]($d)"
    fi
  done
  echo ""
fi
