---
type: Reference
title: Common gotchas
description: Cross-cutting traps when working on okf-builder — Go bootstrap, bwrap sandbox, YAML empty-mapping semantics, release workflow footguns.
status: stable
generated:
  by: agent:dave
  at: 2026-08-24T11:18:00Z
verified:
  - by: agent:dave
    at: 2026-08-24T11:18:00Z
    note: Initial authoring
tags: [gotchas, reference, go, sandbox, yaml, cli]
sources: []
---

# Common gotchas

These are the traps that have already cost time. Add to this doc when you find a new one.

## Go version bootstrap

`src/go.mod` requires Go 1.26.6. If your system `go` is older than 1.24, you cannot source-compile a modern Go toolchain from source — Go refuses to bootstrap from anything earlier than 1.24.6.

**Symptoms:** `gvm install go1.26.6` fails with `building_Go_requires_Go_1_24_6_or_later`.

**Fix (binary install, ~30s):**

```bash
gvm install go1.26.6 -B
```

**Fix (source install):** install one modern Go binary-style first, then use it as the bootstrap:

```bash
gvm install go1.26.5 -B
GOROOT_BOOTSTRAP=$HOME/.gvm/gos/go1.26.5 gvm install go1.26.6
```

See [building.md](/building.md) for the broader toolchain setup.

## The bwrap sandbox (zero exec)

If you're running `make` or `go test` inside an agent harness that uses bubblewrap (e.g. `zero exec` with sandbox enforcement), the sandbox **denies network access by default**. That means `GOTOOLCHAIN=auto` will fail when Go tries to auto-download a toolchain into `/home/openbot/go/pkg/mod/golang.org/toolchain@*`.

**Fix:** pin a gvm-managed Go before launching the harness, or set `GOTOOLCHAIN=local` to disable auto-download. The `zero` sandbox reports this as `[warn] sandbox.backend unavailable: Linux sandbox helper is not available` if the bwrap helper isn't installed; reinstall `~/.local/bin/zero-linux-sandbox` and rerun `zero sandbox setup`.

## YAML empty-mapping bug class

`yaml.Unmarshal` of an empty mapping (`{}`) returns a non-nil pointer to a zero-value struct. A nil check passes; the struct is empty. This bites `generated:` and any other v0.2 frontmatter field that can be `{}`.

```go
var e *ActorEvent
yaml.Unmarshal([]byte("{}"), &e)
fmt.Println(e == nil)        // false
fmt.Println(e.By, e.At)      // "" ""
fmt.Println(e.IsEmpty())     // true  ← use this
```

**Always use `IsEmpty()`** (or equivalent — a check that both fields are non-empty) before gating behavior on `generated`. The validator does this; if you add a similar field elsewhere, copy the pattern.

## CLI error swallowing

A helper that returns `("", nil)` on error is the worst kind of bug in CLI tooling: the user sees no output, the exit code is 0, and any destructive flag (`--write`) silently destroys state.

Pattern that bit us in `okf-regenerate-index`:

```go
// BAD
func render(dir string) (string, error) {
    files, err := os.ReadDir(dir)
    if err != nil {
        return "", nil  // ← swallowed; run() exits 0 and --write wipes index.md
    }
    // ...
}
```

Always propagate:

```go
// GOOD
func render(dir string) (string, error) {
    files, err := os.ReadDir(dir)
    if err != nil {
        return "", fmt.Errorf("read %s: %w", dir, err)
    }
    // ...
}
```

And add a CLI-level test that pins the exit code (`TestRunSurfacesRenderError` in `src/cmd/okf-regenerate-index/regenerate_test.go`).

## `softprops/action-gh-release@v2` filename pattern

The upload step uses `fail_on_unmatched_files: true`. If you change the archive naming scheme in the workflow's `ROOT` env var without updating the `files:` glob, the step fails and the Release is created without assets.

If a release has no assets, the cleanest fix is to delete and re-tag — see [release.md](/release.md).

## Archive layout is API

The directory layout inside the published archive is what consumers script against (e.g. `tar -xzf ... && ~/.openclaw/skills/okf-builder/scripts/okf-validate <bundle>`). Changing it is a breaking change.

The v0.2.0-alpha cycle iterated through three archive layouts in a single day as the design tightened. **Before tagging:**

1. Confirm the layout with `bash src/scripts/build-archive.sh linux amd64 <ver>` and inspect `dist/`.
2. Confirm the install path is what consumers expect (currently `~/.openclaw/workspace/skills/okf-builder/` for OpenClaw).
3. Confirm SKILL.md's references to `./scripts/...` match the actual archive contents.

If any of those is wrong, fix it before pushing the tag.

## `cp -R src/ ... && rm -rf .../build` is fragile

If you ever need to add a new top-level directory that shouldn't be in the archive (test fixtures, build outputs), **don't** add it to a "cleanup" line at the end of the assembly step. List explicitly what should ship. Cleanup-by-delete is the first thing to break when the repo grows a new dir.

The current build-archive.sh lists explicitly: `cp SKILL.md`, `cp -R src/scripts/legacy`, the four binaries. Nothing else ships.

## `gh` release operations need auth

`gh release edit`, `gh release delete`, and `gh release upload` all require the CLI to be authenticated. If you get `gh: Not Found` errors, run `gh auth status` and re-auth with `gh auth login`.

## See also

- [architecture.md](/architecture.md) — where the buggy code lives
- [testing.md](/testing.md) — how to test for the trapdoor cases
- [release.md](/release.md) — the release pipeline specifics
