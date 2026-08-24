---
type: Process
title: Testing patterns and conventions
description: How tests are organized in okf-builder, what patterns to follow, and how to test the error path on a CLI binary.
status: stable
generated:
  by: agent:dave
  at: 2026-08-24T11:18:00Z
verified:
  - by: agent:dave
    at: 2026-08-24T11:18:00Z
    note: Initial authoring
tags: [testing, go, cli, conventions]
sources:
  - id: go-testing
    resource: https://pkg.go.dev/testing
    title: Go testing package
---

# Testing patterns and conventions

The test suite is small and fast — all 6 packages complete in under a second on linux/amd64. Coverage is biased toward the error paths because those are the easiest to get wrong in CLI tooling.

## File layout

Tests live next to the code:

```
src/internal/bundle/bundle.go
src/internal/bundle/bundle_test.go         ← same package
src/cmd/okf-validate/main.go
src/cmd/okf-validate/validate_test.go     ← same package, `package main`
```

`cmd/*_test.go` files are in `package main` because they need to call the unexported `run()` function directly. This is intentional — see the CLI testing pattern below.

## Patterns

### Unit tests (table-driven where possible)

For functions over an enumerable input space, table-driven tests are the norm. Example from `src/internal/frontmatter/frontmatter_test.go`:

```go
func TestParseActorEvent(t *testing.T) {
    cases := []struct {
        name, in string
        want     ActorEvent
    }{
        {"both", "by: human:alice\nat: 2026-01-01T00:00:00Z\n", ActorEvent{...}},
        {"only-by", "by: human:alice\n", ActorEvent{By: "human:alice"}},
        {"empty", "{}\n", ActorEvent{}},   // <-- trapdoor case
    }
    for _, tc := range cases { ... }
}
```

The third case is the one that catches the empty-mapping bug class. Always include a "zero/empty input" case in addition to the happy path.

### CLI testing — exercise the exit code

A CLI binary has three layers:

1. **`main()`** — calls `run(os.Args[1:])` and translates the error to an exit code.
2. **`run()`** — parses flags, calls helpers, returns an error.
3. **Helpers** — pure functions that return values or errors.

You want tests at all three layers:

- **Helpers** (unit): "given this input, the function returns this output."
- **`run()`** (integration): "given these args, `run()` returns nil or an error matching `X`."
- **`main()` exit code** (e2e): "given these args, the process exits 0 on success and non-zero on failure."

The `main()` test is the easy one to skip. **Don't skip it.** Errors that propagate up from helpers but get swallowed by `run()` (returning `""` instead of the error, for example) only show up at this layer. The canonical example is `TestRunSurfacesRenderError` in `src/cmd/okf-regenerate-index/regenerate_test.go`:

```go
func TestRunSurfacesRenderError(t *testing.T) {
    // ... set up a directory where render() will fail ...
    var stdout, stderr bytes.Buffer
    code := run([]string{"--write", nonexistent}, &stdout, &stderr)
    if code == 0 {
        t.Fatalf("run() exit code = 0; want non-zero")
    }
}
```

The test doesn't care what the error message says — only that it propagated to the exit code. Pin the message with a separate helper-level test if it matters.

### Filesystem tests use `t.TempDir()`

Every test that touches the filesystem creates a fresh directory via `t.TempDir()` and writes files explicitly. Don't depend on a checked-in fixture; don't reuse a path across tests.

```go
func TestFoo(t *testing.T) {
    dir := t.TempDir()
    if err := os.WriteFile(filepath.Join(dir, "index.md"), []byte(front), 0o644); err != nil {
        t.Fatal(err)
    }
    // ...
}
```

`t.TempDir()` is cleaned up automatically when the test (and its subtests) finish.

## Running tests

```bash
make test                                          # all packages
cd src && go test ./... -v                         # verbose
cd src && go test ./internal/frontmatter/... -run TestMarshal  # filter
cd src && go test ./... -count=1                   # bypass test cache
cd src && go test ./... -cover                     # coverage summary
```

CI runs `go vet ./...` then `go test ./...` on every push and PR (see `ci.yml`). It does not run with `-race`; the tools are single-threaded by design and the test surface doesn't include any concurrency yet. Add `-race` coverage if you introduce a goroutine.

## Adding a new test

1. Find the right file: `cmd/<bin>/<bin>_test.go` for a CLI behavior, `internal/<pkg>/<pkg>_test.go` for a library behavior.
2. Add the test as a top-level `TestXxx(t *testing.T)`. Use `t.Helper()` if you write a setup helper.
3. If it's testing the CLI exit code, write the test against `run()` directly with `bytes.Buffer` for stdout/stderr — don't fork a subprocess.
4. Run `make test` to confirm it passes and nothing else broke.
5. Run `make vet` to confirm it lints clean.

## See also

- [architecture.md](/architecture.md) — where tests live relative to code
- [building.md](/building.md) — how to run the suite locally
- [release.md](/release.md) — CI coverage and the cross-build matrix
