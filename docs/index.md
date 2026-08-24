---
okf_version: "0.2"
---

# Architecture

* [Repository architecture](architecture.md) - How the okf-builder Go source is organized — package layout, layering, and the cmd/internal split.

# Process

* [Building and testing locally](building.md) - How to compile the four Go binaries, run the test suite, and vet the code from a working checkout of okf-builder.
* [Contributing and review process](contributing.md) - How to make a change to okf-builder — branch naming, commit messages, PR review, and merge policy.
* [Release pipeline and tagging](release.md) - How a tag becomes a published archive — the release workflow, archive layout, GitHub Release quirks, and how to republish.
* [Testing patterns and conventions](testing.md) - How tests are organized in okf-builder, what patterns to follow, and how to test the error path on a CLI binary.

# Reference

* [Common gotchas](gotchas.md) - Cross-cutting traps when working on okf-builder — Go bootstrap, bwrap sandbox, YAML empty-mapping semantics, release workflow footguns.

