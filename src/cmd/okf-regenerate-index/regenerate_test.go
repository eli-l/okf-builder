package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderBulletSeparator(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"metric.md":  "---\ntype: Metric\ntitle: Active Users\ndescription: daily actives\n---\n",
		"service.md": "---\ntype: Service\ntitle: Inventory\ndescription: stock levels\n---\n",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	got, err := render(dir, "0.2"); if err != nil { t.Fatal(err) }

	if !strings.Contains(got, " - ") {
		t.Errorf("render() output missing \" - \" separator (space-hyphen-space), got:\n%s", got)
	}
	if strings.Contains(got, "\u2014") {
		t.Errorf("render() output contains em-dash, got:\n%s", got)
	}
}

func TestRenderOKFVersionFlag(t *testing.T) {
	dir := t.TempDir()
	// Root index.md triggers bundle-root frontmatter emission (no parent index).
	if err := os.WriteFile(filepath.Join(dir, "index.md"), []byte("---\nokf_version: \"0.1\"\n---\n# Bundle\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := render(dir, "0.3"); if err != nil { t.Fatal(err) }

	if !strings.Contains(got, `okf_version: "0.3"`) {
		t.Errorf("render() output missing okf_version: \"0.3\", got:\n%s", got)
	}
}

func TestRenderNoIndex(t *testing.T) {
	dir := t.TempDir()
	// No index.md anywhere, so no bundle-root frontmatter should be emitted.
	if err := os.WriteFile(filepath.Join(dir, "metric.md"), []byte("---\ntype: Metric\ntitle: Active Users\ndescription: daily actives\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := render(dir, "0.2"); if err != nil { t.Fatal(err) }

	if strings.Contains(got, "okf_version:") {
		t.Errorf("render() output contains okf_version:, got:\n%s", got)
	}
}
// TestRenderSurfacesReadDirError pins the bug fix for the Copilot
// review: when render()'s os.ReadDir fails, the previous code returned
// "" which silently overwrote <dir>/index.md with empty content under
// --write. Now render() returns the error to run(), which surfaces it
// to stderr and exits 1 — with NO write performed, so a corrupt --write
// can never destroy the existing index.
//
// We test render() directly because reliably forcing os.ReadDir to fail
// through run() requires filesystem permissions (chmod 000), which the
// test runner (often root in CI) cannot enforce. The render() contract
// is what we care about.
func TestRenderSurfacesReadDirError(t *testing.T) {
	nonexistent := filepath.Join(t.TempDir(), "does-not-exist")
	out, err := render(nonexistent, "0.2")
	if err == nil {
		t.Fatalf("render(%q) error = nil; want ReadDir failure", nonexistent)
	}
	if out != "" {
		t.Errorf("render(%q) output = %q, want empty when error is non-nil", nonexistent, out)
	}
	if !strings.Contains(err.Error(), "read") {
		t.Errorf("error message should mention 'read'; got: %v", err)
	}
}
