# okf-builder

An [Agent Skills](https://platform.claude.com/docs/en/agents-and-tools/agent-skills/overview)–compatible skill for working with **OKF (Open Knowledge Format) v0.2** bundles — directories of markdown files with YAML frontmatter that capture knowledge (metadata, context, and curated insight around data and systems) in a form that is both human- and agent-friendly.

Compatible with: [Claude Code](https://code.claude.com/docs/en/skills), the Claude API Skills API, [OpenClaw](https://github.com/openclaw/openclaw), and any other Agent Skills–compatible runtime.

> 📖 OKF spec: [GoogleCloudPlatform/knowledge-catalog — `okf/SPEC.md`](https://github.com/GoogleCloudPlatform/knowledge-catalog/blob/main/okf/SPEC.md)

## What it does

`okf-builder` is a procedural playbook for an AI agent. It guides authoring, reading, indexing, logging, validating, and **migrating** OKF bundles without imposing a new schema, registry, or toolchain. Concretely it covers:

- **Authoring concepts** — picking a `type`, choosing a path, writing frontmatter (including the v0.2 `generated` / `verified` / `sources` / `status` fields), adding cross-links
- **Reading & traversal** — using `index.md` for progressive disclosure, tolerating unknown types and broken links
- **Index generation** — synthesizing `index.md` from directory contents + frontmatter (ASCII-hyphen bullets per §8)
- **Update logging** — appending chronological entries to `log.md`
- **Validation** — checking the hard conformance requirements from OKF §11, plus v0.2 soft suggestions
- **Migration** — upgrading a v0.1 bundle in place to v0.2 with the `okf-migrate-v01-to-v02` binary

## Repository layout

```
.
├── SKILL.md                            # The skill procedure (loaded by Agent Skills runtimes)
├── README.md                           # This file
├── LICENSE                             # MIT
├── Makefile                            # Builds the canonical Go tools into build/
├── src/                                # Go source for the tools
│   ├── cmd/
│   │   ├── okf-validate/                  # Hard conformance check against OKF §11, + v0.2 soft suggestions
│   │   ├── okf-regenerate-index/          # Synthesize index.md from frontmatter (--okf-version flag)
│   │   ├── okf-check-links/               # Find broken bundle-relative links (body + frontmatter paths)
│   │   └── okf-migrate-v01-to-v02/        # In-place v0.1 -> v0.2 bundle upgrader (idempotent)
│   └── internal/                       # Shared packages (frontmatter, bundle)
├── scripts-bash/                       # Legacy bash scripts (see Makefile for the Go build)
│   ├── validate.sh
│   ├── regenerate-index.sh
│   └── check-links.sh
└── examples/
    └── example-bundle/                 # A v0.2-conformant three-concept catalog
        ├── index.md                   #   okf_version: "0.2"
        ├── log.md
        ├── services/
        │   ├── index.md
        │   └── inventory.md
        ├── metrics/
        │   ├── index.md
        │   └── daily-active-users.md
        └── finance/
            └── income-statement.md    # An Attested Computation example
```

## Quick start (as a skill)

### Claude Code

Drop the repo (or just `SKILL.md` + the Go sources) into `~/.claude/skills/okf-builder/`. Claude Code discovers it automatically.

```bash
git clone https://github.com/eli-l/okf-builder.git ~/.claude/skills/okf-builder
make        # build the four Go tools into build/
```

### Claude API

Upload via the Skills API (`/v1/skills` endpoints). The skill ships in the standard Agent Skills directory format.

### OpenClaw

```bash
# from your openclaw workspace
mkdir -p skills
cp -R /path/to/this/repo skills/okf-builder
```

### Triggers

The `description` frontmatter field lists the phrases that activate the skill. Key triggers:

- "create an OKF bundle" / "add a concept to <bundle>"
- "validate this OKF bundle" / "is this conformant?"
- "regenerate index.md" / "synthesize an index from frontmatter"
- "log this change to log.md"
- "migrate v0.1 to v0.2" / "upgrade an OKF bundle"
- "knowledge catalog", "knowledge base", "agent-readable wiki"

## Quick start (the format, not the skill)

An OKF v0.2 bundle is a directory of `.md` files. The minimum viable concept:

```markdown
---
type: Service
title: Inventory Service
description: Tracks stock levels and reservations for the warehouse.
status: stable
generated:
  by: human:alice
  at: 2026-06-14T06:00:00Z
resource: https://example.com/services/inventory
tags: [inventory, warehouse]
sources:
  - id: ops-doc
    resource: https://internal.example.com/docs/inventory
    title: Inventory service ops doc
---

# API

| Method | Path             | Purpose            |
|--------|------------------|--------------------|
| `GET`  | `/stock/{sku}`   | Current quantity.  |
| `POST` | `/reservations`  | Reserve N units.   |
```

Key rules (full list in `SKILL.md`):

- `type` is the only **required** frontmatter field
- `index.md` and `log.md` are **reserved** filenames at any directory level
- Bundle-root `index.md` may carry **only** `okf_version` frontmatter (§8)
- `generated.by` follows the actor convention `human:<id>` / `process:<name>` / `<vendor>/<model>` (§7)
- Prefer **bundle-relative** links (`/services/inventory.md`) for move-stability
- Consumers **must tolerate** unknown types, broken links, and missing optional fields

See [`SKILL.md`](./SKILL.md) for the full procedure, or [`examples/example-bundle/`](./examples/example-bundle) for a working bundle.

## The example bundle

[`examples/example-bundle/`](./examples/example-bundle) contains a small but fully v0.2-conformant bundle — three concepts spanning `services/`, `metrics/`, and `finance/` (the third is an `Attested Computation` example per §10). You can copy it as a starting point for your own bundle.

## Migrating from v0.1

If you have an existing v0.1 bundle, the `okf-migrate-v01-to-v02` binary upgrades it in place. Dry-run first:

```bash
make                                                            # build the migrator
./build/okf-migrate-v01-to-v02 <bundle>                        # see planned changes
./build/okf-migrate-v01-to-v02 <bundle> --write                # apply
./build/okf-validate <bundle>                                   # confirm zero soft suggestions remain
./build/okf-regenerate-index <bundle> --write                  # optional: re-emit indexes with §8 bullets
```

The migrator handles four v0.1 patterns: legacy `timestamp:` extra → `generated:` (§5.1), body `# Citations` list → `sources:` frontmatter (§5.3), default `status: stable` (§5.4), and bump `okf_version: "0.1"` → `"0.2"` on the root index. The transform is idempotent.

## Spec compliance

### OKF v0.2

`okf-builder` targets OKF **v0.2**. The validation workflow (`make okf-validate` → `build/okf-validate`) enforces only the **hard** requirements from spec §11:

- Every non-reserved `.md` file has parseable YAML frontmatter
- Every frontmatter has a non-empty `type` field
- `index.md` and `log.md`, when present, follow §8 / §9
- No concept uses a reserved filename

For v0.2 bundles the validator additionally prints **soft suggestions** for missing `generated`, missing `status`, legacy body `# Citations`, and `Attested Computation` concepts missing `runtime`. These never block CI.

### Agent Skills standard

This skill conforms to the [Agent Skills](https://platform.claude.com/docs/en/agents-and-tools/agent-skills/overview) format:

- ✅ `name` and `description` in YAML frontmatter, third-person, with trigger phrases
- ✅ Body under 500 lines
- ✅ Concise — assumes the agent is already capable
- ✅ Progressive disclosure: `SKILL.md` is the overview; the Go tools in `build/` (built via `make`) run without entering the context window
- ✅ Consistent terminology throughout
- ✅ No time-sensitive information
- ✅ Concrete examples and copy-paste-runnable scripts

See [Authoring best practices](https://platform.claude.com/docs/en/agents-and-tools/agent-skills/best-practices) for the full standard.

## Why markdown + YAML frontmatter?

OKF is intentionally close to several established patterns — Obsidian vaults, Hugo/Jekyll sites, LLM "wiki" repos, "metadata as code" catalogs. By using widely-supported, diff-friendly, tooling-free formats, OKF bundles stay:

- Readable by humans without tooling
- Parseable by agents without bespoke SDKs
- Diffable in version control
- Portable across tools, organizations, and time

## License

MIT — see [`LICENSE`](./LICENSE).
