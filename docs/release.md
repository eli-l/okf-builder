---
type: Process
title: Release pipeline and tagging
description: How a tag becomes a published archive — the release workflow, archive layout, GitHub Release quirks, and how to republish.
status: stable
generated:
  by: agent:dave
  at: 2026-08-24T11:18:00Z
verified:
  - by: agent:dave
    at: 2026-08-24T11:18:00Z
    note: Initial authoring
tags: [release, ci, github, tagging, archive-layout]
sources:
  - id: github-actions
    resource: https://docs.github.com/en/actions
    title: GitHub Actions documentation
---

# Release pipeline and tagging

Releases are tag-triggered. Pushing a tag that matches `v*` to `main` runs `.github/workflows/release.yml`, which cross-compiles the four binaries for the full matrix, assembles the archive, and uploads it to the GitHub Release for that tag.

## The trigger

```bash
git tag -a v0.2.0-alpha -m "OKF v0.2.0-alpha — ..."
git push origin v0.2.0-alpha
```

That's all it takes. The workflow runs on the runner, and within ~30 seconds the Release page exists with six archives attached.

## The matrix

The release workflow cross-builds for the same matrix as `ci.yml`:

| OS | Arch | Archive |
|---|---|---|
| linux | amd64, arm64 | tar.gz |
| darwin | amd64, arm64 | tar.gz |
| windows | amd64, arm64 | zip |

Each leg runs in parallel (`fail-fast: false`) and produces one archive. The matrix is defined in the workflow's `strategy.matrix.include` block; add a row there if you need a new target.

## Build flags

Cross-compile uses these flags (set in the workflow):

```
go build -trimpath -buildvcs=false -ldflags "-s -w" -o <out> ./cmd/<bin>
GOOS=<os> GOARCH=<arch> CGO_ENABLED=0
```

- `-trimpath` strips local filesystem paths from the binary (reproducible across machines).
- `-buildvcs=false` skips VCS info embedding (we don't have it set up).
- `-ldflags "-s -w"` strips the symbol table and DWARF debug info (smaller binary).
- `CGO_ENABLED=0` because we don't link to any C libraries.

## Archive layout

The archive is a flat tar/zip of the repo's `dist/` directory — no inner wrapper, no versioned root. After extraction, the consumer sees exactly the contents of `dist/`:

```
SKILL.md
scripts/
    ├── okf-validate
    ├── okf-regenerate-index
    ├── okf-check-links
    ├── okf-migrate-v01-to-v02
    └── legacy/         # deprecated bash validators (v0.1 fallback)
```

The packing step is `(cd dist && tar -czf ../<name>.tar.gz .)` for tar.gz or `(cd dist && zip -qr ../<name>.zip .)` for zip. The archive filename is still versioned (e.g. `okf-builder_0.2.0-alpha_linux_amd64.tar.gz`), but the *contents* have no such wrapper.

### Where the archive contents come from

| In the archive | Source in the repo |
|---|---|
| `SKILL.md` | Copied from repo root to `dist/SKILL.md` during archive assembly |
| `scripts/okf-*` | Built into `dist/scripts/` by `make` or by the release workflow's cross-compile step |
| `scripts/legacy/*.sh` | Already in `dist/scripts/legacy/` — committed to the repo, no copy step |

`dist/scripts/legacy/` is the canonical home for the deprecated bash validators. They moved out of `src/scripts/legacy/` because the release archive assembles from `dist/`, not `src/`.

The archive is what an OpenClaw / Claude Code consumer installs into their skills directory. **Archive layout is API** — changing it is a breaking change for consumers who scripted the install path. Think hard before tagging.

## The local mirror

`.github/workflows/release.yml` and `src/scripts/build-archive.sh` do the same work. **Keep them in sync.** The script is the local mirror used for testing without pushing tags; the workflow is the production version. Both build into `dist/scripts/` and pack `(cd dist && archive .)` for the same flat output.

To validate a tag locally before pushing:

```bash
make clean   # remove stale platform binaries
bash src/scripts/build-archive.sh linux amd64 0.2.0-rc1
# Inspect okf-builder_0.2.0-rc1_linux_amd64.tar.gz (flat — SKILL.md + scripts/ at root)
```

If you change the workflow, mirror the change in the script in the same commit.

## GitHub Release quirks

These bit us during the v0.2.0-alpha cycle. They will bite again.

### `fail_on_unmatched_files: true`

The upload step uses `softprops/action-gh-release@v2` with `fail_on_unmatched_files: true`. If the workflow's archive filename pattern doesn't match any file in the runner's working directory, the step fails and the release is created without assets. This happens if you rename the archive naming scheme without updating the pattern in the workflow.

### To republish a release

`gh release edit` does not re-trigger uploads. To republish the artifacts at a tag:

```bash
gh release delete v0.2.0-alpha -y --repo <owner>/<repo>
git tag -d v0.2.0-alpha
git push origin :refs/tags/v0.2.0-alpha
# Fix whatever was wrong, commit, then:
git tag -a v0.2.0-alpha -m "..."
git push origin v0.2.0-alpha
```

The release workflow fires again on the new tag push. This is the cleanest way to "republish" — trying to edit the existing release's assets gets awkward.

### Marking a release as prerelease

The workflow publishes the release as a normal (non-prerelease) release by default. After confirming the artifacts look right:

```bash
gh release edit v0.2.0-alpha --prerelease=true --repo <owner>/<repo>
```

This only works on an existing release — make sure the workflow has finished and the release is published before running the edit.

### Concurrent tag pushes

The release workflow has a `concurrency` group keyed on the tag ref (`group: release-${{ github.ref }}`). If you push the same tag twice in quick succession, the second run is queued, not cancelled. Don't rely on the concurrency lock to prevent double-releases; just don't push the same tag twice.

## Tag conventions

- `vX.Y.Z` — stable release
- `vX.Y.Z-rcN` — release candidate (N = 1, 2, ...)
- `vX.Y.Z-alpha.N` / `vX.Y.Z-beta.N` — pre-release builds

Use annotated tags (`git tag -a`) — the workflow reads the tagger date and message into the Release page. Lightweight tags work but lose the metadata.

## See also

- [building.md](/building.md) — local build that mirrors the release build
- [architecture.md](/architecture.md) — what's actually being packaged
- [gotchas.md](/gotchas.md) — release-related traps
