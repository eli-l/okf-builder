---
type: Process
title: Building and testing locally
description: How to compile the four Go binaries, run the test suite, and vet the code from a working checkout of okf-builder.
status: stable
generated:
  by: agent:dave
  at: 2026-08-24T11:18:00Z
verified:
  - by: agent:dave
    at: 2026-08-24T11:18:00Z
    note: Initial authoring
tags: [build, make, go, dev-workflow]
sources:
  - id: go-modules
    resource: https://go.dev/ref/mod
    title: Go modules reference
---

# Building and testing locally

This is the day-to-day dev loop. The release pipeline is documented separately in [release.md](/release.md); this page is just for working in a checkout.

## Prerequisites

- **Go 1.26.6** (matches `src/go.mod`). Use `gvm` or `asdf` if your system Go is older — see [gotchas.md](/gotchas.md) for the bootstrap gotcha.
- **`make`** (any POSIX make). The Makefile is a thin wrapper around `go build` / `go test` / `go vet`.
- A POSIX shell. The legacy bash scripts under `src/scripts/legacy/` require bash; everything else is shell-agnostic.

The CI workflow pins the same Go version via `actions/setup-go@v5` with `go-version: "1.26"`.

## Targets

```
make                # build all four binaries into dist/scripts/
make okf-validate   # build just one binary
make test           # go test ./... from src/
make vet            # go vet ./... from src/
make fmt            # gofmt -w on all *.go in src/
make clean          # remove built binaries (preserves dist/scripts/legacy/)
```

`make` defaults to building all four. The per-binary targets are useful when iterating on one: `make okf-validate && ./dist/scripts/okf-validate examples/example-bundle`.

## Where things land

- `dist/scripts/okf-{validate,regenerate-index,check-links,migrate-v01-to-v02}` — the built binaries (gitignored — platform-specific).
- `dist/scripts/legacy/` — the deprecated bash validators (committed — they ship alongside the binaries in the archive).
- `dist/SKILL.md` — only created during the release archive flow (see [release.md](/release.md)); not present after a plain `make`.
- `src/` is the module root for `go` commands. The Makefile already `cd src`s before running `go` so you don't have to.
- `DIST` defaults to `dist` and can be overridden: `make DIST=out`.

## Test workflow

```bash
make test                # all packages
cd src && go test ./internal/bundle/... -run TestWalk -v   # one package, one test
```

Tests live next to the code (`*_test.go` in the same package). Two patterns to keep in mind:

- **Unit tests** are table-driven where the input space is enumerable (see `frontmatter_test.go`, `bundle_test.go`).
- **CLI integration tests** call the binary's exported `run()` function (not `main()`) with `os.Args` and check both the exit code and the stdout/stderr content. See `TestRunSurfacesRenderError` in `src/cmd/okf-regenerate-index/regenerate_test.go` for the canonical example.

When you add a new test that touches the error path, **always** confirm the exit code surfaces correctly — it's the easiest thing to miss.

## Lint and formatting

```bash
make vet
make fmt
```

`go vet` runs as part of CI (`ci.yml`). `gofmt` is not enforced automatically; run `make fmt` before committing if you've edited Go files.

## Building a single binary for a different OS/arch

```bash
cd src
GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 \
  go build -trimpath -buildvcs=false -ldflags "-s -w" \
  -o ../dist/scripts/okf-validate ./cmd/okf-validate
```

This is what `src/scripts/build-archive.sh` does for the full matrix. Use the script if you want to validate the exact release build flags; use the inline form if you're iterating on a one-off target.

## Iterating against the example bundle

```bash
make okf-validate
./dist/scripts/okf-validate examples/example-bundle
./dist/scripts/okf-check-links examples/example-bundle
./dist/scripts/okf-regenerate-index examples/example-bundle    # dry-run, prints to stdout
./dist/scripts/okf-regenerate-index examples/example-bundle --write
```

The example bundle is a small three-concept v0.2 catalog spanning `services/`, `metrics/`, and `finance/`. It's the fastest sanity check that your change didn't break the conformant-bundle path.

## See also

- [testing.md](/testing.md) — patterns for writing new tests
- [release.md](/release.md) — how the local build gets packaged for distribution
- [architecture.md](/architecture.md) — where new code should go
- [gotchas.md](/gotchas.md) — Go version bootstrap and bwrap sandbox issues
