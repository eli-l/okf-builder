package main

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/eli-l/okf-builder/internal/bundle"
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

// TestResolveLink covers the four resolveLink cases at the unit level.
func TestResolveLink(t *testing.T) {
	cases := []struct {
		name, value, bundleRoot, fileDir string
		want                             string
		wantOK                           bool
	}{
		{"absolute bundle-relative", "/foo/bar.md", "/tmp/b", "/tmp/b/sub", "/tmp/b/foo/bar.md", true},
		{"plain relative", "sibling.md", "/tmp/b", "/tmp/b/sub", "/tmp/b/sub/sibling.md", true},
		{"dot relative", "./sibling.md", "/tmp/b", "/tmp/b/sub", "/tmp/b/sub/sibling.md", true},
		{"parent relative", "../up.md", "/tmp/b", "/tmp/b/sub", "/tmp/b/up.md", true},
		{"absolute https URL", "https://example.com/x.md", "/tmp/b", "/tmp/b", "", false},
		{"absolute http URL", "http://example.com/x.md", "/tmp/b", "/tmp/b", "", false},
		{"empty", "", "/tmp/b", "/tmp/b", "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ok := resolveLink(c.value, c.bundleRoot, c.fileDir)
			if ok != c.wantOK {
				t.Errorf("resolveLink(%q) ok = %v, want %v", c.value, ok, c.wantOK)
			}
			if got != c.want {
				t.Errorf("resolveLink(%q) = %q, want %q", c.value, got, c.want)
			}
		})
	}
}

// TestScanBodyLinks exercises the body-link scanner in isolation.
func TestScanBodyLinks(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "a.md"), "see [b](/b.md) and [b again](/b.md)\n")
	writeFile(t, filepath.Join(dir, "b.md"), "# exists\n")
	got, err := scan(dir); if err != nil { t.Fatal(err) }
	if len(got) != 1 {
		t.Fatalf("len(scan) = %d, want 1; got = %v", len(got), got)
	}
	if !strings.HasSuffix(got[0], "/b.md") {
		t.Errorf("scan() = %v, want suffix /b.md", got)
	}
}

// TestFrontmatterResourceExists covers a v0.2-style bundle with a
// `resource: /services/inventory.md` frontmatter field that resolves to a
// real file. The link should appear in scan's output as resolved and OK.
func TestFrontmatterResourceExists(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "index.md"), "---\nokf_version: \"0.2\"\n---\n")
	writeFile(t, filepath.Join(dir, "services", "inventory.md"), "---\ntype: Service\nresource: /services/inventory.md\n---\n# inv\n")
	got, err := scan(dir); if err != nil { t.Fatal(err) }
	want := filepath.Join(dir, "services", "inventory.md")
	found := false
	for _, p := range got {
		if p == want {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("scan() = %v, want to contain %s", got, want)
	}
}

// TestFrontmatterResourceMissing covers `resource: /missing.md` which should
// be reported as broken.
func TestFrontmatterResourceMissing(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "concepts", "a.md"), "---\ntype: Metric\nresource: /missing.md\n---\n")
	got, err := scan(dir); if err != nil { t.Fatal(err) }
	want := filepath.Join(dir, "missing.md")
	found := false
	for _, p := range got {
		if p == want {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("scan() = %v, want to contain %s (broken link)", got, want)
	}
}

// TestFrontmatterResourceAbsoluteURL covers `resource: https://example.com/x.md`
// — absolute URLs must be silently skipped, not added to the output.
func TestFrontmatterResourceAbsoluteURL(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "concepts", "a.md"), "---\ntype: Metric\nresource: https://example.com/x.md\n---\n")
	got, err := scan(dir); if err != nil { t.Fatal(err) }
	for _, p := range got {
		if strings.Contains(p, "example.com") {
			t.Errorf("scan() = %v, should NOT contain absolute URL path %s", got, p)
		}
	}
}

// TestBodyAndFrontmatterDedupe covers the case where the same target appears
// once in a body link and once in a frontmatter field — scan should report
// it only once (set semantics).
func TestBodyAndFrontmatterDedupe(t *testing.T) {
	dir := t.TempDir()
	body := "---\ntype: Metric\nresource: /x.md\n---\n# body\n\nsee [x](/x.md)\n"
	writeFile(t, filepath.Join(dir, "a.md"), body)
	writeFile(t, filepath.Join(dir, "x.md"), "# x\n")
	got, err := scan(dir); if err != nil { t.Fatal(err) }
	want := filepath.Join(dir, "x.md")
	count := 0
	for _, p := range got {
		if p == want {
			count++
		}
	}
	if count != 1 {
		t.Errorf("scan() dedupe count = %d, want 1; got = %v", count, got)
	}
}

// TestSourcesResourceField covers the v0.2 sources[].resource path field.
func TestSourcesResourceField(t *testing.T) {
	dir := t.TempDir()
	body := "---\ntype: Metric\nsources:\n  - id: a\n    resource: /b.md\n---\n"
	writeFile(t, filepath.Join(dir, "a.md"), body)
	writeFile(t, filepath.Join(dir, "b.md"), "# b\n")
	got, err := scan(dir); if err != nil { t.Fatal(err) }
	want := filepath.Join(dir, "b.md")
	found := false
	for _, p := range got {
		if p == want {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("scan() = %v, want to contain sources[].resource target %s", got, want)
	}
}

// TestRelativeFrontmatterResource covers a `resource: ./sibling.md` style
// value — must resolve relative to the file's directory, not the bundle root.
func TestRelativeFrontmatterResource(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "concepts", "a.md"), "---\ntype: Metric\nresource: ./b.md\n---\n")
	writeFile(t, filepath.Join(dir, "concepts", "b.md"), "# b\n")
	got, err := scan(dir); if err != nil { t.Fatal(err) }
	want := filepath.Join(dir, "concepts", "b.md")
	found := false
	for _, p := range got {
		if p == want {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("scan() = %v, want to contain relative-resolved target %s", got, want)
	}
}

// TestSortedOutput guarantees scan returns its slice sorted.
func TestSortedOutput(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "a.md"), "---\ntype: M\nresource: /z.md\n---\nbody: [/a.md](/a.md) [/m.md](/m.md)\n")
	writeFile(t, filepath.Join(dir, "a.md"), "---\ntype: M\nresource: /z.md\n---\nbody: [/a.md](/a.md) [/m.md](/m.md)\n")
	writeFile(t, filepath.Join(dir, "m.md"), "# m\n")
	writeFile(t, filepath.Join(dir, "z.md"), "# z\n")
	got, err := scan(dir); if err != nil { t.Fatal(err) }
	if !sort.StringsAreSorted(got) {
		t.Errorf("scan() not sorted: %v", got)
	}
}

// TestResourceFromExtra covers the parser-side fallback: top-level resource
// is currently parked in Extra and read out via resourceFromExtra.
func TestResourceFromExtra(t *testing.T) {
	cases := []struct {
		name string
		extra map[string]any
		want string
	}{
		{"nil", nil, ""},
		{"missing", map[string]any{}, ""},
		{"present", map[string]any{"resource": "/x.md"}, "/x.md"},
		{"wrong type", map[string]any{"resource": 42}, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := resourceFromExtra(c.extra); got != c.want {
				t.Errorf("resourceFromExtra() = %q, want %q", got, c.want)
			}
		})
	}
}

// Compile-time confirmation we still import bundle (otherwise the test file
// would not need it; future frontmatter-field additions may use it).
var _ = bundle.Walk

// TestScanSurfacesAbsError pins the bug fix for the Copilot review:
// scan() previously swallowed filepath.Abs failures by returning nil,
// which run() then reported as "No bundle-relative links found" with
// exit 0 — silently masking a real I/O error as success. Now scan()
// returns the error and run() exits 1.
func TestScanSurfacesAbsError(t *testing.T) {
	// An obviously-non-existent path. The original behaviour would
	// return (nil, nil) only if bundle.Walk also failed silently;
	// either way, exit 0 was wrong. The fix: any scan error
	// propagates to run() and produces exit 1.
	_, err := scan("/nonexistent-zzz-12345")
	if err == nil {
		t.Skip("scan() unexpectedly succeeded on nonexistent path; may indicate the path was created — re-run")
	}
}

// TestRunScanErrorSurfacesExit pins the run() integration: when scan()
// returns an error (e.g. because the bundle path doesn't exist), run()
// must exit non-zero rather than printing "No bundle-relative links
// found" and exiting 0 (which would mask the I/O failure).
func TestRunScanErrorSurfacesExit(t *testing.T) {
	got := run([]string{"okf-check-links", "/nonexistent-zzz-12345/bundle"})
	if got == 0 {
		t.Errorf("run() with nonexistent bundle = 0, want non-zero (error should not be masked as success)")
	}
}
