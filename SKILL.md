---
name: okf-builder
description: Authors, reads, and validates OKF (Open Knowledge Format) v0.2 bundles — directories of markdown files with YAML frontmatter used as agent-readable knowledge catalogs. Use when the user creates, edits, traverses, indexes, logs, migrates, or validates an OKF bundle, knowledge catalog, or agent-readable wiki, or mentions OKF, knowledge bundles, concepts, index.md, log.md, sources, generated, verified, Attested Computation, or v0.1→v0.2 migration.
---

# okf-builder

An Agent Skills–compatible procedure for working with **OKF (Open Knowledge Format) v0.2** bundles.

Spec: <https://github.com/GoogleCloudPlatform/knowledge-catalog/blob/main/okf/SPEC.md>

## OKF in 30 seconds

- **Bundle** = directory tree of `.md` files. Unit of distribution.
- **Concept** = one `.md` file. Concept ID = its path minus `.md` (e.g. `tables/users`).
- **Frontmatter** = YAML block delimited by `---` lines.
  - Required: `type` (non-empty string).
  - Recommended: `title`, `description`, `status`, `generated`, `tags`.
  - Optional: `resource`, `stale_after`, `verified`, `sources`, plus any producer-defined keys (preserved on round-trip).
  - **v0.2 additions** over v0.1:
    - `status: stable | draft | deprecated` (defaults to `stable` when absent; §5.4)
    - `generated: { by: <actor>, at: <iso8601> }` replaces legacy `timestamp:` extra (§5.1)
    - `verified: [{ by, at }, ...]` audit trail (§5.2)
    - `sources: [{ id?, resource?, title?, ... }, ...]` frontmatter list replaces body `# Citations` (§5.3)
    - `stale_after: <iso8601>` shelf-life hint (§5.4)
    - `Attested Computation` concept type with `runtime`, `parameters`, `computation`, `executor`, `attester` (§10)
- **Body** = free-form markdown after frontmatter. Conventional sections when applicable: `# Schema`, `# Examples`, `# Source`.
- **Reserved filenames** (any level): `index.md`, `log.md` — never use as concept names.
- **Links**: prefer bundle-relative (`/tables/orders.md`) for move-stability. Relative also OK. Frontmatter path fields (`resource:`, `sources[].resource:`) follow the same resolution rules.
- **Permissive consumption**: never reject on unknown `type`, broken links, missing `index.md`, unknown frontmatter keys, missing optional v0.2 fields.
- **Versioning**: declare `okf_version: "0.2"` in the root `index.md` frontmatter (the only place `index.md` may carry frontmatter, and the only field allowed there — §8).

## Actor convention (§7)

The `by` field of `generated` and each `verified` entry uses a three-shape convention:

| Shape | Example | Meaning |
|---|---|---|
| `human:<id>` | `human:alice`, `human:unknown` | A human contributor. |
| `process:<name>[/<version>]` | `process:etl/1.4` | A pipeline / job. |
| `<vendor>/<model>[/<version>]` | `anthropic/claude-sonnet-4.5` | A model-assisted contribution. |

When the migrator upgrades a v0.1 bundle that lacks verification history it stamps `generated.by = human:unknown`; concepts that already had a `verified:` list are stamped `human:migrated-from-v01` so the migration is auditable.

## Trust tiers (§5.3)

A concept's trust level is derived from its frontmatter, not declared:

- **Unverified** (default) — no `verified:` entries.
- **Verified** — at least one `verified` entry by a human or named process.
- **Reproducible** — the concept is `Attested Computation` with a `computation:` body, `executor.receipt` present, and `attester.resource` referencing the receipt.

## Default bundle layout

```
<bundle>/
├── index.md              # Bundle manifest (frontmatter allowed only at root, okf_version only)
├── log.md                # Update history, newest first
├── <topic>/
│   ├── index.md          # Optional subdirectory listing (NO frontmatter)
│   └── <concept>.md
└── ...
```

Pick groupings that match the domain: `tables/`, `playbooks/`, `metrics/`, `apis/`, `datasets/`, `services/`, `runbooks/`, `pipelines/`, `dashboards/`, `computations/`.

## Canonical concept template

```markdown
---
type: <Type Name>            # REQUIRED — short, self-explanatory
title: <Display Name>        # RECOMMENDED
description: <One sentence>  # RECOMMENDED — used in index.md, search, previews
status: stable               # RECOMMENDED — defaults to "stable" when omitted
generated:                   # RECOMMENDED — provenance (replaces v0.1 timestamp:)
  by: <actor>                #   human:<id> | process:<name> | <vendor>/<model>
  at: <iso8601 UTC>          #   e.g. 2026-08-24T09:30:00Z
resource: <Canonical URI>    # OPTIONAL — link to underlying asset (bundle-relative or URL)
tags: [<tag>, <tag>]         # OPTIONAL
stale_after: <iso8601>       # OPTIONAL — hint that the concept needs refresh after this date
verified:                    # OPTIONAL — audit trail
  - by: human:alice
    at: 2026-08-15T11:00:00Z
sources:                     # OPTIONAL — citations frontmatter (replaces v0.1 body # Citations)
  - id: ga
    resource: https://analytics.example.com
    title: GA dashboard
# ... other producer-defined keys OK
---

# Schema
# Examples
# Source
```

`status: deprecated` concepts are still part of the bundle — never delete them; the `deprecated` flag tells readers why and when.

## Authoring workflow

When the user asks to add a concept to a bundle:

1. **Locate the bundle** (ask if unknown; check workspace, recent repos).
2. **Pick a `type`** that matches the kind. Use self-explanatory values:
   - `BigQuery Table`, `BigQuery Dataset`, `API Endpoint`, `Playbook`, `Metric`, `Reference`, `Service`, `Pipeline`, `Dashboard`, `Runbook`, `Schema`, `Concept`, `Attested Computation`
   - If nothing fits, **invent one** — consumers tolerate unknown types.
3. **Decide the path** under the bundle. Concept ID = path without `.md`.
4. **Write the file** with the template above. Include `title`, `description`, `status`, and `generated` at minimum.
5. **Add cross-links** using bundle-relative paths (`/tables/orders.md`).
6. **For `Attested Computation`**: include `runtime`, `parameters`, the `computation` body (one fenced code block), and ideally `executor` + `attester` (§10).
7. **Add conventional sections** (`# Schema`, `# Examples`, `# Source`) when applicable.
8. **Refresh `index.md`** for the directory and any parent dirs (see below).
9. **Append to `log.md`** at the appropriate scope (usually bundle root).

## Reading workflow

When asked to summarize, find, or traverse a bundle:

1. **Find the root**: look for `index.md` with `okf_version` frontmatter, or treat the top-level dir as the bundle.
2. **Read `index.md` first** at each level — progressive disclosure, do not enumerate the tree.
3. **Follow links**. Bundle-relative `/path/to/x.md` resolves to `<bundle_root>/path/to/x.md`. Frontmatter `resource:` and `sources[].resource:` follow the same rules.
4. **Tolerate**: unknown `type` values, broken links, missing `index.md`, missing optional fields, missing `verified` (treat as unverified).
5. **Surface trust**: include the concept's trust tier in any summary, not just the content.
6. **Cite by concept ID** (path without `.md`) in any output.

## Index generation

When asked to (re)generate `index.md` in a directory:

1. List all `.md` files except reserved (`index.md`, `log.md`).
2. Read each file's frontmatter (skip parse errors, log them).
3. List subdirectories containing an `index.md` last, as a grouped section.
4. Group by `type` value (alphabetical). When a concept's type is `Attested Computation`, use the literal heading `# Attested Computation`.
5. Format per OKF §8:

```markdown
# <Grouping Heading — by type or topic>

* [Title 1](concept-1.md) - description from frontmatter
* [Title 2](concept-2.md) - description from frontmatter

# Subdirectories

* [subdir/](subdir/) - short description
```

6. If generating the **bundle-root** `index.md`, include a frontmatter block with **only** `okf_version: "0.2"` (the only key allowed at root per §8).

The bullet separator is the ASCII hyphen `-` (not em-dash `—`) per §8.

## Log entry workflow

When asked to update `log.md`:

1. Find the appropriate `log.md` — usually bundle root, but may be a subdir for narrow scope.
2. Use today's date in ISO format (`YYYY-MM-DD`) as the section heading (§9).
3. Append entries **newest first** within the date:

```
* **<Action>**: <prose>. [<concept title>](/path/to/concept.md)
```

4. Common actions: `Creation`, `Update`, `Deprecation`, `Move`, `Rename`, `Migration` (use when migrating a v0.1 → v0.2 bundle).
5. If the file doesn't exist, create with a top `# Directory Update Log` heading.

## Validation workflow

When asked to validate a bundle against OKF v0.2 conformance (§11):

```bash
make okf-validate && ./build/okf-validate <bundle>
```

**Hard requirements** (§11):

- Every non-reserved `.md` file has parseable YAML frontmatter.
- Every frontmatter has a non-empty `type` field.
- `index.md` / `log.md` (when present) follow §8 / §9.
- No concept uses a reserved filename.

**Soft suggestions** (v0.2 only — printed but never fatal):

- Concept missing `generated:` (or still carrying legacy `timestamp:` in Extra).
- Concept missing `status` (defaults to `stable` if absent; the suggestion encourages an explicit declaration).
- Concept body contains a legacy `# Citations` list (should move to `sources:` frontmatter per §5.3).
- `Attested Computation` concept missing `runtime`.

**Do NOT reject** for: missing optional fields, unknown `type`, unknown extra frontmatter keys, broken cross-links, missing `index.md`, missing `log.md`, unverified trust tier.

Exit codes: `0` = no hard violations, `1` = hard violations found, `2` = usage error.

## Migration workflow (v0.1 → v0.2)

When the user asks to upgrade a v0.1 bundle, or when validation flags `okf_version: "0.1"` with `unversioned` / `0.1` info:

```bash
# Dry-run first — see planned changes without touching disk.
./build/okf-migrate-v01-to-v02 <bundle>

# Apply.
./build/okf-migrate-v01-to-v02 <bundle> --write
```

The migrator applies four transforms per file:

| v0.1 pattern | v0.2 form |
|---|---|
| `timestamp: <iso8601>` (Extra) | `generated: { by: human:unknown, at: ... }` (§5.1) |
| Body `# Citations` list | `sources:` frontmatter entry list (§5.3) |
| (no `status`) | `status: stable` (§5.4) |
| Root `index.md` `okf_version: "0.1"` | `okf_version: "0.2"` |

Actor override: if the concept already has a `verified:` list, the migrator stamps `human:migrated-from-v01` instead of `human:unknown` so the upgrade is auditable. Override the default with `--actor-default=<actor>`.

**The transform is idempotent**: running the migrator twice on the same bundle produces the same output as running it once. After migration, run `./build/okf-validate <bundle>` to confirm zero soft suggestions remain.

Migration does NOT regenerate `index.md` — re-run `./build/okf-regenerate-index <dir> [--write]` after migration if you want ASCII-hyphen bullets (§8) at every level.

## Common pitfalls

- **Frontmatter delimiters**: must be `---` on its own line, both opening and closing. One missing hyphen breaks YAML parsing.
- **Reserved filenames**: never use `index.md` or `log.md` as concept names.
- **Relative links drift**: use bundle-relative `/path/...` so links survive intra-subdir moves.
- **Timestamps**: ISO 8601 with timezone (UTC `Z` preferred). Use the `generated.at` field, not the legacy `timestamp` extra.
- **Empty `type`**: invalid. Use `Concept` as a safe default for abstract ideas.
- **Frontmatter in body index.md**: forbidden except at bundle root (where `okf_version` is the only allowed key — §8).
- **No central schema**: types are free-form. Pick what fits; don't look them up.
- **`# Citations` body lists**: legacy v0.1 shape. Move to `sources:` frontmatter so the validator and the migrator can pick them up.
- **Destructive regen**: `okf-regenerate-index --write` overwrites an existing `index.md`. Read first or back up if it has hand-curated content.
- **Trust drift**: a concept with `verified:` entries that gets edited should add a new `verified:` entry rather than overwriting history (audit trail).

## Tools

The canonical implementation is a set of Go binaries built from `src/` via the repo `Makefile` into `build/`. The legacy bash scripts in `srv/scripts/legacy/` are kept for reference only.

| Tool | Purpose |
|---|---|
| `make` (all) | Build all four binaries |
| `okf-validate <bundle>` | Check hard conformance to OKF §11, plus v0.2 soft suggestions |
| `okf-regenerate-index <dir>` | Synthesize `index.md` from frontmatter. `--write` to persist; `--okf-version <v>` to override the emitted version (default `0.2`) |
| `okf-check-links <bundle>` | Find broken bundle-relative links (body + frontmatter `resource:` / `sources[].resource:`) |
| `okf-migrate-v01-to-v02 <bundle>` | Upgrade a v0.1 bundle to v0.2 in place. `--write` to persist; `--actor-default=<a>` to override the default `generated.by` |

All binaries exit non-zero on hard violations only; soft suggestions never block.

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
- **Example bundle**: see `examples/example-bundle/` (a v0.2-conformant three-concept catalog spanning `services/`, `metrics/`, and `finance/`).
