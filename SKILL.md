---
name: "okf-builder"
description: "Author, read, and validate OKF (Open Knowledge Format) bundles — directories of markdown + YAML frontmatter for agent-readable knowledge."
---

# okf-builder

Author, read, and validate **OKF (Open Knowledge Format) v0.1** bundles — directories of markdown files with YAML frontmatter that capture knowledge (metadata, context, curated insight around data and systems) in a human- and agent-friendly form.

Source spec: https://github.com/GoogleCloudPlatform/knowledge-catalog/blob/main/okf/SPEC.md

## When to use this skill

- User asks to create an OKF bundle, knowledge catalog, or agent-readable wiki
- User asks to add a concept, document a table/API/metric, or capture a playbook/runbook as OKF
- User asks to read, traverse, or summarize an existing OKF bundle
- User asks to (re)generate `index.md` from frontmatter
- User asks to update `log.md` with a change
- User asks to validate a bundle against OKF v0.1 conformance

Skip for: arbitrary README authoring, domain-specific schemas (Avro/Protobuf/OpenAPI — OKF references, doesn't replace).

## OKF at a glance (v0.1)

- **Bundle** = directory tree of `.md` files. Unit of distribution.
- **Concept** = one `.md` file. Concept ID = path without `.md` (e.g. `tables/users`).
- **Frontmatter** = YAML block delimited by `---` lines.
  - **Required**: `type` (non-empty string)
  - **Recommended**: `title`, `description`, `resource`, `tags`, `timestamp` (ISO 8601)
  - Producer-defined extra keys are allowed; consumers preserve them.
- **Body** = free-form markdown after frontmatter.
  - Conventional sections when applicable: `# Schema`, `# Examples`, `# Citations`.
  - Prefer structural markdown (headings, lists, tables, code blocks) over prose.
- **Reserved filenames** (any level): `index.md`, `log.md` — never use as concept names.
- **Links**: prefer bundle-relative (`/tables/orders.md`) for move-stability. Relative also OK.
- **Permissive consumption**: must NOT reject on unknown `type`, broken links, missing `index.md`, unknown frontmatter keys.
- **Versioning**: bundle declares `okf_version: "0.1"` in root `index.md` frontmatter (the only place `index.md` may carry frontmatter).

## Default bundle layout

```
<bundle>/
├── index.md              # Bundle manifest (frontmatter allowed only at root)
├── log.md                # Update history, newest first
├── <topic>/
│   ├── index.md          # Optional subdirectory listing
│   └── <concept>.md
└── ...
```

Pick a directory structure that matches the domain. Common groupings: `tables/`, `playbooks/`, `metrics/`, `apis/`, `datasets/`, `services/`, `runbooks/`, `pipelines/`, `dashboards/`.

## Canonical concept template

```markdown
---
type: <Type Name>            # REQUIRED — short, self-explanatory
title: <Display Name>        # RECOMMENDED
description: <One sentence>  # RECOMMENDED — used in index.md, search, previews
resource: <Canonical URI>    # OPTIONAL — link to underlying asset (skip for abstract ideas)
tags: [<tag>, <tag>]         # OPTIONAL
timestamp: <ISO 8601>        # OPTIONAL — last meaningful change, UTC with Z preferred
# ... other producer-defined keys OK
---

# Schema
# Examples
# Citations
```

## Authoring workflow

When the user asks to add a concept to a bundle:

1. **Locate the bundle** (ask if unknown; check workspace, recent repos, or `~/.openclaw/workspace`).
2. **Pick a `type`** that matches the kind. Use self-explanatory values:
   - `BigQuery Table`, `BigQuery Dataset`, `API Endpoint`, `Playbook`, `Metric`, `Reference`, `Service`, `Pipeline`, `Dashboard`, `Runbook`, `Schema`, `Concept`
   - If nothing fits, **invent one** — consumers tolerate unknown types.
3. **Decide the path** under the bundle. Concept ID = path without `.md`.
4. **Write the file** with the template above. Include `title` and `description` at minimum.
5. **Add cross-links** using bundle-relative paths (`/tables/orders.md`).
6. **Add conventional sections** (`# Schema`, `# Examples`, `# Citations`) when applicable.
7. **Refresh `index.md`** for the directory and any parent dirs.
8. **Append to `log.md`** at the appropriate scope (usually bundle root).

## Reading workflow

When asked to summarize, find, or traverse an OKF bundle:

1. **Find the root**: look for `index.md` with `okf_version` frontmatter, or treat the top-level dir as the bundle.
2. **Read `index.md` first** at each level — progressive disclosure, do not enumerate the tree.
3. **Follow links** in concept bodies. Bundle-relative `/path/to/x.md` resolves to `<bundle_root>/path/to/x.md`.
4. **Tolerate**:
   - Unknown `type` values → render as generic concept, don't fail
   - Broken links → mark as TODO, don't error
   - Missing `index.md` → synthesize on the fly from directory listing + frontmatter descriptions
   - Missing optional frontmatter fields
5. **Cite the concept** by its ID (path without `.md`) in any output.

## Index generation

When asked to (re)generate `index.md` in a directory:

1. List all `.md` files except reserved (`index.md`, `log.md`).
2. Read each file's frontmatter (skip parse errors, log them).
3. For each subdirectory containing an `index.md`, list it as a grouped section.
4. Group by `type` value (alphabetical); subdirectory entries last.
5. Format per OKF §6:

```markdown
# <Grouping Heading — by type or topic>

* [Title 1](concept-1.md) — description from frontmatter
* [Title 2](concept-2.md) — description from frontmatter

# Subdirectories

* [subdir/](subdir/) — short description (synthesize from subdir's index.md or first paragraph)
```

6. If generating the **bundle-root** `index.md`, include a frontmatter block with `okf_version: "0.1"` (the only place `index.md` may carry frontmatter).

## Log entry workflow

When asked to update `log.md`:

1. Find the appropriate `log.md` — usually bundle root, but may be a subdir for narrow scope.
2. Use today's date in ISO format (`YYYY-MM-DD`) as the section heading.
3. Append entries **newest first** within the date. Each entry:

```
* **<Action>**: <prose>. [<concept title>](/path/to/concept.md)
```

4. Common actions: `Creation`, `Update`, `Deprecation`, `Move`, `Rename`.
5. If the file doesn't exist, create with a top `# Directory Update Log` heading.

## Validation workflow

When asked to validate against OKF v0.1 conformance (§10):

Check only the **hard** requirements — everything else is soft guidance:

- [ ] Every non-reserved `.md` file has parseable YAML frontmatter.
- [ ] Every frontmatter has a non-empty `type` field.
- [ ] If `index.md` is present, its structure follows §6 (no body frontmatter except root `okf_version`).
- [ ] If `log.md` is present, its structure follows §7 (ISO date headings, entries newest first).
- [ ] No concept uses a reserved filename.

**Do NOT reject** for: missing optional fields, unknown `type`, unknown extra frontmatter keys, broken cross-links, missing `index.md`, missing `log.md`.

Report findings as:
- ❌ **Hard violations** (list file + reason)
- ⚠️ **Soft suggestions** (count + brief list)

## Common pitfalls

- **Frontmatter delimiters**: must be `---` on its own line, both opening and closing. One missing hyphen breaks YAML parsing.
- **Reserved filenames**: never use `index.md` or `log.md` as concept names.
- **Relative links drift**: use bundle-relative `/path/...` so links survive intra-subdir moves.
- **Timestamps**: ISO 8601 with timezone (UTC `Z` preferred). No `timestamp` is fine — but if present, format strictly.
- **Empty `type`**: invalid. Use `Concept` as a safe default for abstract ideas.
- **Frontmatter in body index.md**: forbidden except at bundle root (where `okf_version` is allowed).
- **No central schema**: types are free-form. Don't look them up — pick what fits.

## Minimum-viable example

```markdown
# <bundle>/services/inventory.md

---
type: Service
title: Inventory Service
description: Tracks stock levels and reservations for the warehouse.
resource: https://example.com/services/inventory
tags: [inventory, warehouse]
timestamp: 2026-06-14T06:00:00Z
---

# API

| Method | Path | Purpose |
|--------|------|---------|
| `GET` | `/stock/{sku}` | Current quantity. |
| `POST` | `/reservations` | Reserve N units. |

# Examples

```bash
curl https://example.com/stock/FLM-petg-black-175
```

# Citations

[1] [Service docs](https://example.com/docs/inventory)
```

## Quick commands

```bash
# Count concepts in a bundle
find <bundle> -name '*.md' ! -name 'index.md' ! -name 'log.md' | wc -l

# List all types in use, with counts
grep -rh '^type:' <bundle> | sort | uniq -c | sort -rn

# Find broken bundle-relative links
grep -rEho '\]\(/[^)]+\.md\)' <bundle> | tr -d ']()' | while read p; do
  [ -f "<bundle>$p" ] || echo "BROKEN: $p"
done

# Validate frontmatter (requires yq)
for f in $(find <bundle> -name '*.md' ! -name 'index.md' ! -name 'log.md'); do
  yq -e '.type' "$f" >/dev/null 2>&1 || echo "MISSING type: $f"
done
```

## Style

- Match the existing bundle's voice and types. Don't impose a new taxonomy.
- If the bundle is messy, suggest cleanup but don't auto-rewrite without asking.
- Always preserve unknown frontmatter keys (round-trip safety).
- When generating, prefer a complete first pass and then refine, not line-by-line.
- OKF is meant to be permissively consumed — when reading, never refuse; degrade gracefully.
