---
name: okf-builder
description: Authors, reads, and validates OKF (Open Knowledge Format) v0.1 bundles — directories of markdown files with YAML frontmatter used as agent-readable knowledge catalogs. Use when the user creates, edits, traverses, indexes, logs, or validates an OKF bundle, knowledge catalog, or agent-readable wiki, or mentions OKF, knowledge bundles, concepts, index.md, or log.md.
---

# okf-builder

An Agent Skills–compatible procedure for working with **OKF (Open Knowledge Format) v0.1** bundles.

Spec: <https://github.com/GoogleCloudPlatform/knowledge-catalog/blob/main/okf/SPEC.md>

## OKF in 30 seconds

- **Bundle** = directory tree of `.md` files. Unit of distribution.
- **Concept** = one `.md` file. Concept ID = its path minus `.md` (e.g. `tables/users`).
- **Frontmatter** = YAML block delimited by `---` lines.
  - Required: `type` (non-empty string)
  - Recommended: `title`, `description`, `resource`, `tags`, `timestamp` (ISO 8601)
  - Producer-defined extra keys allowed; preserve on round-trip.
- **Body** = free-form markdown after frontmatter. Conventional sections when applicable: `# Schema`, `# Examples`, `# Citations`.
- **Reserved filenames** (any level): `index.md`, `log.md` — never use as concept names.
- **Links**: prefer bundle-relative (`/tables/orders.md`) for move-stability. Relative also OK.
- **Permissive consumption**: never reject on unknown `type`, broken links, missing `index.md`, unknown frontmatter keys.
- **Versioning**: declare `okf_version: "0.1"` in the root `index.md` frontmatter (the only place `index.md` may carry frontmatter).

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

Pick groupings that match the domain: `tables/`, `playbooks/`, `metrics/`, `apis/`, `datasets/`, `services/`, `runbooks/`, `pipelines/`, `dashboards/`.

## Canonical concept template

```markdown
---
type: <Type Name>            # REQUIRED — short, self-explanatory
title: <Display Name>        # RECOMMENDED
description: <One sentence>  # RECOMMENDED — used in index.md, search, previews
resource: <Canonical URI>    # OPTIONAL — link to underlying asset
tags: [<tag>, <tag>]         # OPTIONAL
timestamp: <ISO 8601>        # OPTIONAL — UTC with Z preferred
# ... other producer-defined keys OK
---

# Schema
# Examples
# Citations
```

## Authoring workflow

When the user asks to add a concept to a bundle:

1. **Locate the bundle** (ask if unknown; check workspace, recent repos).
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

When asked to summarize, find, or traverse a bundle:

1. **Find the root**: look for `index.md` with `okf_version` frontmatter, or treat the top-level dir as the bundle.
2. **Read `index.md` first** at each level — progressive disclosure, do not enumerate the tree.
3. **Follow links**. Bundle-relative `/path/to/x.md` resolves to `<bundle_root>/path/to/x.md`.
4. **Tolerate**: unknown `type` values, broken links, missing `index.md`, missing optional fields.
5. **Cite by concept ID** (path without `.md`) in any output.

## Index generation

When asked to (re)generate `index.md` in a directory:

1. List all `.md` files except reserved (`index.md`, `log.md`).
2. Read each file's frontmatter (skip parse errors, log them).
3. List subdirectories containing an `index.md` last, as a grouped section.
4. Group by `type` value (alphabetical).
5. Format per OKF §6:

```markdown
# <Grouping Heading — by type or topic>

* [Title 1](concept-1.md) — description from frontmatter
* [Title 2](concept-2.md) — description from frontmatter

# Subdirectories

* [subdir/](subdir/) — short description
```

6. If generating the **bundle-root** `index.md`, include a frontmatter block with `okf_version: "0.1"` (the only place `index.md` may carry frontmatter).

## Log entry workflow

When asked to update `log.md`:

1. Find the appropriate `log.md` — usually bundle root, but may be a subdir for narrow scope.
2. Use today's date in ISO format (`YYYY-MM-DD`) as the section heading.
3. Append entries **newest first** within the date:

```
* **<Action>**: <prose>. [<concept title>](/path/to/concept.md)
```

4. Common actions: `Creation`, `Update`, `Deprecation`, `Move`, `Rename`.
5. If the file doesn't exist, create with a top `# Directory Update Log` heading.

## Validation workflow

When asked to validate a bundle against OKF v0.1 conformance (§10):

```bash
scripts-bash/validate.sh <bundle>
# or, canonical Go build:
make okf-validate && ./build/okf-validate <bundle>
```

Hard requirements only — everything else is soft guidance:

- [ ] Every non-reserved `.md` file has parseable YAML frontmatter.
- [ ] Every frontmatter has a non-empty `type` field.
- [ ] `index.md` / `log.md` (when present) follow §6 / §7.
- [ ] No concept uses a reserved filename.

**Do NOT reject** for: missing optional fields, unknown `type`, unknown extra frontmatter keys, broken cross-links, missing `index.md`, missing `log.md`.

Report findings as:
- ❌ **Hard violations** (file + reason)
- ⚠️ **Soft suggestions** (count + brief list)

## Common pitfalls

- **Frontmatter delimiters**: must be `---` on its own line, both opening and closing. One missing hyphen breaks YAML parsing.
- **Reserved filenames**: never use `index.md` or `log.md` as concept names.
- **Relative links drift**: use bundle-relative `/path/...` so links survive intra-subdir moves.
- **Timestamps**: ISO 8601 with timezone (UTC `Z` preferred). Strictly formatted if present.
- **Empty `type`**: invalid. Use `Concept` as a safe default for abstract ideas.
- **Frontmatter in body index.md**: forbidden except at bundle root (where `okf_version` is allowed).
- **No central schema**: types are free-form. Pick what fits; don't look them up.

## Tools

The canonical implementation is a set of Go binaries built from `src/` via the repo `Makefile` into `build/`; the legacy bash scripts live in `scripts-bash/` and are kept for reference only.

| Tool | Purpose |
|---|---|
| `make` (all) | Build `build/okf-validate`, `build/okf-regenerate-index`, `build/okf-check-links` |
| `okf-validate <bundle>` | Check hard conformance to OKF §10 |
| `okf-regenerate-index <dir>` | Synthesize `index.md` from frontmatter (parses only the delimited frontmatter block; no `yq` dependency) |
| `okf-check-links <bundle>` | Find broken bundle-relative links |

All binaries exit non-zero on hard violations only.

## Style

- Match the existing bundle's voice and types. Don't impose a new taxonomy.
- If the bundle is messy, suggest cleanup but don't auto-rewrite without asking.
- Always preserve unknown frontmatter keys (round-trip safety).
- When generating, prefer a complete first pass and then refine, not line-by-line.
- OKF is meant to be permissively consumed — when reading, never refuse; degrade gracefully.

## Resources

- **Spec**: <https://github.com/GoogleCloudPlatform/knowledge-catalog/blob/main/okf/SPEC.md>
- **Agent Skills standard**: <https://platform.claude.com/docs/en/agents-and-tools/agent-skills/overview>
- **Authoring best practices**: <https://platform.claude.com/docs/en/agents-and-tools/agent-skills/best-practices>
- **Example bundle**: see `examples/example-bundle/`
