---
type: Process
title: Contributing and review process
description: How to make a change to okf-builder — branch naming, commit messages, PR review, and merge policy.
status: stable
generated:
  by: agent:dave
  at: 2026-08-24T11:18:00Z
verified:
  - by: agent:dave
    at: 2026-08-24T11:18:00Z
    note: Initial authoring
tags: [contributing, pr, branches, commits, review]
sources:
  - id: conventional-commits
    resource: https://www.conventionalcommits.org/
    title: Conventional Commits
---

# Contributing and review process

The repo is small and moves fast. The bar is "tests pass, lint passes, the diff is minimal, the commit message explains the why."

## Branches

The default branch is `main`. Working branches follow `<type>/<scope>`:

| Pattern | Used for |
|---|---|
| `feat/<scope>` | New functionality |
| `fix/<scope>` | Bug fixes |
| `refactor/<scope>` | Code reorganization with no behavior change |
| `docs/<scope>` | Documentation only |
| `ci/<scope>` | CI / workflow changes |

`<scope>` is short and lowercase, optionally hyphenated. Examples: `feat/check-links-frontmatter-paths`, `fix/migrate-actor-default`.

CI runs on pushes to `main`, `feat/**`, and `fix/**` (`ci.yml` triggers). If your branch doesn't match, push a draft PR instead and CI will run on the PR.

## Commits

Use a type prefix and imperative mood. Match the existing log style:

```
fix: address second-round Copilot review feedback on PR #2
feat(check-links): scan frontmatter path fields
refactor: move scripts/ to src/scripts/
ci: pin Go toolchain to 1.26.6 (matches src/go.mod)
docs: SKILL.md and README updated for OKF v0.2
```

The body (after the subject line, separated by a blank line) explains *why*. The subject line should fit in ~70 characters; the body wraps at ~72. Reference issues and PRs by number (`PR #2`, `closes #7`).

Don't mix concerns in one commit. If you find yourself writing "and also…" in the body, split the commit.

## Pull requests

Open PRs against `main`. The PR template (when present) is in `.github/pull_request_template.md` — keep it short.

CI runs `go vet ./...`, `go test ./...`, and the cross-build matrix on every PR. All three must pass before merge.

Copilot auto-reviews every PR. Comments it leaves are typically specific (a function name and line number) and often actionable. Address them in the same PR if the fix is small; defer with a tracked issue if the fix is larger than the change.

## What gets reviewed

A reviewer (human or Copilot) checks:

1. **Tests pass.** CI runs the suite. If you add a feature, add a test. If you fix a bug, add a test that fails on the old code.
2. **Lint passes.** `go vet` must be clean. `gofmt` should be run on edited files (`make fmt`).
3. **Diff is minimal.** Don't smuggle in unrelated cleanups. If you spot something else, file an issue or a follow-up PR.
4. **Commit message explains the why.** The subject line says what changed; the body says why this approach, what alternatives were considered, and any trade-offs.
5. **No half-done features.** Production-grade or it doesn't ship. No `TODO: real auth` stubs.

## Merge policy

- The PR author does not merge their own PR. Wait for a review.
- The merge strategy is **merge** (not rebase or squash) — see the GitHub repo default settings.
- The default branch is `main`. Don't merge into anything else.
- After merge, the branch can be deleted; tag any release-worthy state with `git tag -a` per [release.md](/release.md).

## When to update docs

| Change | Update |
|---|---|
| New binary | `docs/architecture.md` (cmd table) + `docs/building.md` + `docs/release.md` (matrix) |
| New v0.2 frontmatter field | `docs/architecture.md` (frontmatter section) + `SKILL.md` (validator behavior) |
| New validator rule | `docs/testing.md` (if it introduces a new test pattern) |
| Archive layout change | `docs/release.md` (the layout section) — this is API, call it out |
| Build flag change | `docs/building.md` (build flags section) + `docs/release.md` (build flags) |

When in doubt, update the docs in the same commit as the code change. Stale docs are worse than no docs.

## See also

- [architecture.md](/architecture.md) — where new code goes
- [building.md](/building.md) — local dev loop
- [testing.md](/testing.md) — what good tests look like
- [release.md](/release.md) — how to ship what you built
