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

	got := render(dir, "0.2")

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

	got := render(dir, "0.3")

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

	got := render(dir, "0.2")

	if strings.Contains(got, "okf_version:") {
		t.Errorf("render() output contains okf_version:, got:\n%s", got)
	}
}