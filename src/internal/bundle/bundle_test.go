package bundle

import (
	"os"
	"path/filepath"
	"testing"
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

func TestWalkAndConcepts(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "index.md"), "---\nokf_version: \"0.1\"\n---\n\n# Root\n")
	writeFile(t, filepath.Join(dir, "log.md"), "# Directory Update Log\n")
	writeFile(t, filepath.Join(dir, "services", "index.md"), "# Services\n")
	writeFile(t, filepath.Join(dir, "services", "inventory.md"), "---\ntype: Service\n---\n")
	writeFile(t, filepath.Join(dir, "metrics", "daily-active-users.md"), "---\ntype: Metric\n---\n")

	b, err := Walk(dir)
	if err != nil {
		t.Fatalf("Walk: %v", err)
	}
	if len(b.Files) != 5 {
		t.Fatalf("Files: got %d, want 5", len(b.Files))
	}
	concepts := b.Concepts()
	if len(concepts) != 2 {
		t.Fatalf("Concepts: got %d, want 2", len(concepts))
	}
	paths := []string{concepts[0].Path, concepts[1].Path}
	if paths[0] != "metrics/daily-active-users.md" || paths[1] != "services/inventory.md" {
		t.Errorf("Concept order = %v, want sorted [metrics/... services/...]", paths)
	}
	// Sorted lexicographically, metrics/ precedes services/.
	for _, c := range concepts {
		if c.Meta == nil {
			t.Errorf("concept %s: Meta is nil", c.Path)
		}
	}
	if concepts[1].Meta.Type != "Service" || concepts[0].Meta.Type != "Metric" {
		t.Errorf("types = %q, %q", concepts[1].Meta.Type, concepts[0].Meta.Type)
	}
}

func TestConceptWithoutFrontmatter(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "plain.md"), "# No frontmatter\n")
	b, err := Walk(dir)
	if err != nil {
		t.Fatalf("Walk: %v", err)
	}
	c := b.Concepts()[0]
	if c.Meta != nil {
		t.Error("Meta should be nil for file without frontmatter")
	}
	if c.ParseErr == nil {
		t.Error("ParseErr should be set for file without frontmatter")
	}
}

func TestRootMeta(t *testing.T) {
	dir := t.TempDir()
	// Bundle with root index.md that has okf_version frontmatter.
	writeFile(t, filepath.Join(dir, "index.md"), "---\nokf_version: \"0.2\"\ntitle: Test\n---\n# Bundle\n")
	writeFile(t, filepath.Join(dir, "concepts", "a.md"), "---\ntype: Metric\n---\n")
	b, err := Walk(dir)
	if err != nil {
		t.Fatalf("Walk: %v", err)
	}
	m := b.RootMeta()
	if m == nil {
		t.Fatal("RootMeta() = nil, want non-nil")
	}
	if m.OKFVersion != "0.2" {
		t.Errorf("RootMeta().OKFVersion = %q, want %q", m.OKFVersion, "0.2")
	}
	if m.Title != "Test" {
		t.Errorf("RootMeta().Title = %q, want %q", m.Title, "Test")
	}
}

func TestRootMetaAbsent(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "concepts", "a.md"), "---\ntype: Metric\n---\n")
	b, err := Walk(dir)
	if err != nil {
		t.Fatalf("Walk: %v", err)
	}
	if m := b.RootMeta(); m != nil {
		t.Errorf("RootMeta() = %+v, want nil", m)
	}
}

func TestRootMetaIgnoresSubdirIndex(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "index.md"), "---\nokf_version: \"0.2\"\n---\n")
	writeFile(t, filepath.Join(dir, "sub", "index.md"), "---\ntitle: Sub\n---\n")
	b, err := Walk(dir)
	if err != nil {
		t.Fatalf("Walk: %v", err)
	}
	m := b.RootMeta()
	if m == nil {
		t.Fatal("RootMeta() = nil, want non-nil")
	}
	if m.OKFVersion != "0.2" {
		t.Errorf("RootMeta().OKFVersion = %q, want %q (should ignore subdir index.md)", m.OKFVersion, "0.2")
	}
	if m.Title == "Sub" {
		t.Error("RootMeta() picked up subdir index.md title instead of root")
	}
}
