package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/eli-l/okf-builder/internal/bundle"
	"github.com/eli-l/okf-builder/internal/frontmatter"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestDetectVersion(t *testing.T) {
	cases := []struct {
		name string
		meta *frontmatter.Meta
		want string
	}{
		{"nil meta", nil, "unversioned"},
		{"empty meta", &frontmatter.Meta{}, "unversioned"},
		{"v0.1", &frontmatter.Meta{OKFVersion: "0.1"}, "0.1"},
		{"v0.1.5", &frontmatter.Meta{OKFVersion: "0.1.5"}, "0.1"},
		{"v0.2", &frontmatter.Meta{OKFVersion: "0.2"}, "0.2"},
		{"v0.2.0", &frontmatter.Meta{OKFVersion: "0.2.0"}, "0.2"},
		{"v-prefixed v0.2", &frontmatter.Meta{OKFVersion: "v0.2"}, "0.2"},
		{"unknown future", &frontmatter.Meta{OKFVersion: "1.0"}, "unversioned"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := detectVersion(c.meta); got != c.want {
				t.Errorf("detectVersion() = %q, want %q", got, c.want)
			}
		})
	}
}

func TestV02SoftSuggestionForMissingGenerated(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "index.md"), "---\nokf_version: \"0.2\"\n---\n# Bundle\n")
	// Concept with no `generated` (and no legacy `timestamp`).
	writeFile(t, filepath.Join(dir, "concepts", "a.md"), "---\ntype: Metric\ntitle: A\ndescription: test\n---\n# A\n")
	b, err := bundle.Walk(dir)
	if err != nil {
		t.Fatalf("Walk: %v", err)
	}
	concepts := b.Concepts()
	if len(concepts) != 1 {
		t.Fatalf("got %d concepts, want 1", len(concepts))
	}
	got := v02ConceptChecks(concepts[0])
	if got < 2 {
		// Expect at least: missing generated + missing status.
		t.Errorf("v02ConceptChecks() = %d, want >= 2 (missing generated, missing status)", got)
	}
}

func TestV02SoftSuggestionForLegacyTimestamp(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "index.md"), "---\nokf_version: \"0.2\"\n---\n# Bundle\n")
	// Concept with legacy `timestamp` instead of `generated`.
	body := "---\ntype: Metric\ntitle: B\nstatus: stable\ntimestamp: 2026-01-01T00:00:00Z\n---\n# B\n"
	writeFile(t, filepath.Join(dir, "concepts", "b.md"), body)
	b, err := bundle.Walk(dir)
	if err != nil {
		t.Fatalf("Walk: %v", err)
	}
	concepts := b.Concepts()
	got := v02ConceptChecks(concepts[0])
	// Should report 1 (legacy timestamp). status is set, so missing-status shouldn't fire.
	if got != 1 {
		t.Errorf("v02ConceptChecks() = %d, want 1 (only legacy timestamp)", got)
	}
}

func TestV02SoftSuggestionForCitationsBodyList(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "index.md"), "---\nokf_version: \"0.2\"\n---\n# Bundle\n")
	body := "---\ntype: Metric\ntitle: C\nstatus: stable\ngenerated: { by: human:test, at: 2026-01-01T00:00:00Z }\n---\n# C\n\n# Citations\n\n* https://example.com/a\n* https://example.com/b\n"
	writeFile(t, filepath.Join(dir, "concepts", "c.md"), body)
	b, err := bundle.Walk(dir)
	if err != nil {
		t.Fatalf("Walk: %v", err)
	}
	concepts := b.Concepts()
	got := v02ConceptChecks(concepts[0])
	if got != 1 {
		t.Errorf("v02ConceptChecks() = %d, want 1 (only citations body)", got)
	}
}

func TestV02SoftSuggestionAttestedComputationMissingRuntime(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "index.md"), "---\nokf_version: \"0.2\"\n---\n# Bundle\n")
	body := "---\ntype: Attested Computation\ntitle: Rev\nstatus: stable\ngenerated: { by: human:test, at: 2026-01-01T00:00:00Z }\n---\n# Computation\nSELECT 1\n"
	writeFile(t, filepath.Join(dir, "computations", "rev.md"), body)
	b, err := bundle.Walk(dir)
	if err != nil {
		t.Fatalf("Walk: %v", err)
	}
	concepts := b.Concepts()
	got := v02ConceptChecks(concepts[0])
	// missing runtime = 1
	if got != 1 {
		t.Errorf("v02ConceptChecks() = %d, want 1 (missing runtime)", got)
	}
}

func TestV02AllFieldsPresentNoSuggestions(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "index.md"), "---\nokf_version: \"0.2\"\n---\n# Bundle\n")
	body := "---\ntype: Metric\ntitle: D\ndescription: ok\nstatus: stable\ngenerated: { by: human:test, at: 2026-01-01T00:00:00Z }\nsources:\n  - id: a\n    resource: https://example.com\n---\n# D\n"
	writeFile(t, filepath.Join(dir, "concepts", "d.md"), body)
	b, err := bundle.Walk(dir)
	if err != nil {
		t.Fatalf("Walk: %v", err)
	}
	concepts := b.Concepts()
	got := v02ConceptChecks(concepts[0])
	if got != 0 {
		t.Errorf("v02ConceptChecks() = %d, want 0", got)
	}
}

func TestReadBody(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "x.md")
	cases := []struct {
		name, content, want string
	}{
		{
			"with frontmatter",
			"---\ntype: Metric\n---\n# Title\n\nbody line\n",
			"# Title\n\nbody line\n",
		},
		{
			"no frontmatter",
			"# Title\n\nbody\n",
			"",
		},
		{
			"unterminated frontmatter",
			"---\ntype: Metric\nbody\n",
			"",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := os.WriteFile(path, []byte(c.content), 0o644); err != nil {
				t.Fatal(err)
			}
			got := readBody(path)
			// Trim trailing whitespace differences from newline handling.
			if strings.TrimRight(got, "\n") != strings.TrimRight(c.want, "\n") {
				t.Errorf("readBody() = %q, want %q", got, c.want)
			}
		})
	}
}

// TestRunIndexMDUnparseableFrontmatter pins the bug fix for the Copilot
// review: the previous code only checked index.md's okf_version presence,
// so an unterminated / invalid YAML block in the bundle manifest was
// silently collapsed into the soft "no okf_version" suggestion rather
// than reported as a hard violation.
func TestRunIndexMDUnparseableFrontmatter(t *testing.T) {
	dir := t.TempDir()
	// Opening "---" but no closing line: ErrUnterminated.
	bad := "---\nokf_version: \"0.2\"\n# missing close\n"
	if err := os.WriteFile(filepath.Join(dir, "index.md"), []byte(bad), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := run([]string{"okf-validate", dir}); got != 1 {
		t.Errorf("run() with unterminated root index.md = %d, want 1 (hard violation)", got)
	}

	// Recover: invalid YAML (parse error).
	if err := os.WriteFile(filepath.Join(dir, "index.md"), []byte("---\nokf_version: [broken\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := run([]string{"okf-validate", dir}); got != 1 {
		t.Errorf("run() with malformed root index.md = %d, want 1 (hard violation)", got)
	}
}

// TestRunLogMDNoFrontmatterOK ensures the log.md case does not regress:
// log.md normally has no frontmatter (it's a log, not a concept), and
// ErrNoFrontmatter must not be reported as a hard violation.
func TestRunLogMDNoFrontmatterOK(t *testing.T) {
	dir := t.TempDir()
	// Bundle root with okf_version and a concept.
	writeFile(t, filepath.Join(dir, "index.md"), "---\nokf_version: \"0.2\"\n---\n# Bundle\n")
	writeFile(t, filepath.Join(dir, "concept.md"), "---\ntype: Concept\n---\n# c\n")
	// log.md: no frontmatter, just a heading + body.
	writeFile(t, filepath.Join(dir, "log.md"), "# Directory Update Log\n\n## 2026-01-01\n\n* hi\n")
	if got := run([]string{"okf-validate", dir}); got != 0 {
		t.Errorf("run() with frontmatter-less log.md = %d, want 0 (no hard violation)", got)
	}
}

// TestRunEmptyGeneratedWarns pins the bug fix for the Copilot review:
// `generated: {}` parses as a non-nil *ActorEvent with empty By/At,
// which the previous validator code treated as "generated present" and
// skipped the soft suggestion. The validator must now also flag empty
// mappings so producers don't accidentally ship concepts whose
// generated: key carries no actor or timestamp.
func TestRunEmptyGeneratedWarns(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "index.md"), "---\nokf_version: \"0.2\"\n---\n# Bundle\n")
	// Concept with `generated: {}` (empty mapping).
	writeFile(t, filepath.Join(dir, "concept.md"), "---\ntype: Service\ngenerated: {}\nstatus: stable\n---\n# c\n")
	captureStdout(t, func() {
		if got := run([]string{"okf-validate", dir}); got != 0 {
			t.Errorf("run() = %d, want 0 (empty generated is a soft suggestion, not a hard violation)", got)
		}
	})
	if !strings.Contains(capturedOutput(), "missing 'generated: { by, at }'") {
		t.Errorf("expected soft suggestion about missing generated; got:\n%s", capturedOutput())
	}
}

// TestRunPartialGeneratedWarns pins the same fix for the partial case:
// `generated: { by: alice }` (no `at`) is also incomplete and must
// trigger the soft suggestion, not be silently accepted.
func TestRunPartialGeneratedWarns(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "index.md"), "---\nokf_version: \"0.2\"\n---\n# Bundle\n")
	writeFile(t, filepath.Join(dir, "concept.md"), "---\ntype: Service\ngenerated:\n  by: human:alice\nstatus: stable\n---\n# c\n")
	captureStdout(t, func() {
		if got := run([]string{"okf-validate", dir}); got != 0 {
			t.Errorf("run() = %d, want 0", got)
		}
	})
	if !strings.Contains(capturedOutput(), "missing 'generated: { by, at }'") {
		t.Errorf("expected soft suggestion for partial generated; got:\n%s", capturedOutput())
	}
}

// captureStdout / capturedOutput helpers for the soft-suggestion tests.
// We need to observe stdout (the validator writes suggestions there) while
// also asserting the exit code.
var capturedBuf bytes.Buffer

func captureStdout(t *testing.T, fn func()) {
	t.Helper()
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	capturedBuf.Reset()
	done := make(chan struct{})
	go func() {
		_, _ = io.Copy(&capturedBuf, r)
		close(done)
	}()
	fn()
	_ = w.Close()
	os.Stdout = old
	<-done
}

func capturedOutput() string { return capturedBuf.String() }
