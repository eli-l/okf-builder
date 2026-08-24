---
type: Architecture
title: Repository architecture
description: How the okf-builder Go source is organized — package layout, layering, and the cmd/internal split.
status: stable
generated:
  by: agent:dave
  at: 2026-08-24T11:18:00Z
verified:
  - by: agent:dave
    at: 2026-08-24T11:18:00Z
    note: Initial authoring
tags: [architecture, go, internal, cmd]
sources:
  - id: okf-spec
    resource: https://github.com/GoogleCloudPlatform/knowledge-catalog/blob/main/okf/SPEC.md
    title: OKF specification
---

# Repository architecture

The repo is laid out for one purpose: produce four pre-compiled binaries that operate on OKF v0.2 bundles, plus the SKILL.md + `scripts/` archive that ships them to consumers. Everything else exists to support that.

## Top-level layout

```
okf-builder/
├── SKILL.md                     # Skill consumer doc (shipped in archive)
├── README.md                    # This repo's contributor front page
├── LICENSE                      # MIT
├── Makefile                     # Local dev: build/test/vet/fmt/clean
├── docs/                        # Contributor docs (this bundle)
├── examples/example-bundle/     # v0.2-conformant sample for manual testing
├── dist/                        # Build artifacts + archive staging (committed in part)
│   ├── SKILL.md                 #   copy of root SKILL.md (staged at build time)
│   └── scripts/
│       ├── okf-validate         #   built (per-platform, gitignored)
│       ├── okf-regenerate-index #   built (per-platform, gitignored)
│       ├── okf-check-links      #   built (per-platform, gitignored)
│       ├── okf-migrate-v01-to-v02 #  built (per-platform, gitignored)
│       └── legacy/              #   deprecated bash validators (committed)
├── src/
│   ├── go.mod / go.sum          # Module: github.com/eli-l/okf-builder, Go 1.26.6
│   ├── cmd/                     # Four CLI binaries (one package each)
│   └── internal/                # Shared library code
└── .github/workflows/           # ci.yml + release.yml
```

The `src/` directory is the only Go module. Everything that compiles lives under it. The `dist/` directory is the build artifact dir — the Makefile writes binaries there, the release workflow copies SKILL.md there, and the archive is a flat tar of its contents (see [release.md](/release.md)).

## Package layering

The Go code is split into a thin command layer and a fat shared library:

```
src/cmd/<binary>/main.go      ← thin: flag parsing + run() + exit code
        │
        │ imports
        ▼
src/internal/
    ├── bundle/                ← directory walker + concept-file model
    └── frontmatter/           ← YAML parser + Meta type with v0.2 fields
```

**Why this split.** Each `cmd/` package is a small `main.go` (often < 200 LOC) that does argument parsing, calls into `internal/bundle` and `internal/frontmatter`, and translates errors into exit codes. Putting the substantive logic in `internal/` means:

- The library code is shared across binaries without a public API commitment (`internal/` cannot be imported from outside the module — Go enforces this).
- Tests live next to the code they exercise (`*_test.go` next to the file), so adding a validator rule means adding a test in the same package.
- A new binary is a small lift: copy a `main.go`, wire up the new flags, reuse the shared types.

## `internal/bundle`

The bundle package is the world model. `Walk(root)` recursively reads a directory tree of `.md` files, parses each one's YAML frontmatter, and returns a `*Bundle` with `Concepts()` (all concept files, sorted) and `RootMeta()` (the frontmatter of the root `index.md` if present).

`File.IsReserved()` distinguishes the two reserved filenames (`index.md`, `log.md`) from concept files. The validator, regenerator, and migrator all use this to decide whether a file is "the bundle metadata" or "a concept."

## `internal/frontmatter`

The frontmatter package is the v0.2 vocabulary type. `Read(path)` and `Parse(doc)` return a `*Meta` with strongly-typed accessors for every v0.2 field: `Sources`, `Generated`, `Verified`, `Status`, `StaleAfter`, `Type`, `Title`, `Description`, `Tags`. `Marshal(m)` round-trips a `Meta` back to YAML (alphabetical key order — yaml.v3 does not preserve insertion order).

`ActorEvent.IsEmpty()` is the trapdoor for the empty-mapping bug class: `yaml.Unmarshal` of `generated: {}` returns a non-nil `*ActorEvent` with zero-value fields, so a nil check passes but the event is empty. The validator uses `IsEmpty()` to gate the soft suggestion.

## Adding new code

| If you want to… | Put it in |
|---|---|
| Add a CLI flag to an existing binary | `src/cmd/<binary>/main.go` |
| Add a new validator rule | `src/cmd/okf-validate/main.go` + a unit test in the same package |
| Add a new bundle traversal helper | `src/internal/bundle/bundle.go` (export the function) |
| Add a new v0.2 frontmatter field | `src/internal/frontmatter/frontmatter.go` (struct field + decoder) |
| Add a new binary | New directory `src/cmd/<name>/` with a `main.go` + `Makefile` BINS list + CI matrix |

## See also

- [building.md](/building.md) — how to build and test locally
- [release.md](/release.md) — how the archive gets built and published
- [gotchas.md](/gotchas.md) — common traps when working in this codebase
