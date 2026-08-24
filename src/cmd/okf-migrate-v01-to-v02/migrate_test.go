package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/eli-l/okf-builder/internal/frontmatter"
)

func TestSplitFrontmatter(t *testing.T) {
	cases := []struct {
		name       string
		doc        string
		wantYaml   string
		wantBody   string
		wantOK     bool
	}{
		{
			name:     "simple",
			doc:      "---\ntype: Metric\n---\n# Body\n",
			wantYaml: "type: Metric",
			wantBody: "# Body\n",
			wantOK:   true,
		},
		{
			name:     "no frontmatter",
			doc:      "# Body only\n",
			wantOK:   false,
		},
		{
			name:     "unterminated",
			doc:      "---\ntype: Metric\n# still going\n",
			wantOK:   false,
		},
		{
			name:     "empty body",
			doc:      "---\ntype: Metric\n---\n",
			wantYaml: "type: Metric",
			wantBody: "",
			wantOK:   true,
		},
		{
			name:     "multiline yaml",
			doc:      "---\ntype: Metric\ntitle: T\ndescription: D\n---\n# Body\n",
			wantYaml: "type: Metric\ntitle: T\ndescription: D",
			wantBody: "# Body\n",
			wantOK:   true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			yamlBlock, body, ok := splitFrontmatter(c.doc)
			if ok != c.wantOK {
				t.Fatalf("ok = %v, want %v", ok, c.wantOK)
			}
			if !ok {
				return
			}
			if yamlBlock != c.wantYaml {
				t.Errorf("yaml = %q, want %q", yamlBlock, c.wantYaml)
			}
			if body != c.wantBody {
				t.Errorf("body = %q, want %q", body, c.wantBody)
			}
		})
	}
}

func TestMigrateTimestamp(t *testing.T) {
	cases := []struct {
		name     string
		in       *frontmatter.Meta
		wantGen  *frontmatter.ActorEvent
		wantMsg  string
		wantLeft bool // whether "timestamp" remains in Extra
	}{
		{
			name: "no timestamp",
			in:   &frontmatter.Meta{Extra: map[string]any{}},
			wantMsg: "",
		},
		{
			name: "timestamp present, no verified",
			in: &frontmatter.Meta{
				Extra: map[string]any{"timestamp": "2026-01-15T00:00:00Z"},
			},
			wantGen:  &frontmatter.ActorEvent{By: "human:unknown", At: "2026-01-15T00:00:00Z"},
			wantMsg:  "timestamp \u2192 generated.at (actor=human:unknown)",
		},
		{
			name: "timestamp present, has verified",
			in: &frontmatter.Meta{
				Extra: map[string]any{"timestamp": "2026-01-15T00:00:00Z"},
				Verified: []frontmatter.ActorEvent{
					{By: "human:alice", At: "2025-06-01T00:00:00Z"},
				},
			},
			wantGen:  &frontmatter.ActorEvent{By: "human:migrated-from-v01", At: "2026-01-15T00:00:00Z"},
			wantMsg:  "timestamp \u2192 generated.at (actor=human:migrated-from-v01)",
		},
		{
			name: "already has Generated",
			in: &frontmatter.Meta{
				Generated: &frontmatter.ActorEvent{By: "process:keep", At: "2026-01-01T00:00:00Z"},
				Extra:     map[string]any{"timestamp": "2026-06-01T00:00:00Z"},
			},
			wantGen: &frontmatter.ActorEvent{By: "process:keep", At: "2026-01-01T00:00:00Z"},
			wantMsg: "",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out, msg := migrateTimestamp(c.in, "human:unknown")
			if msg != c.wantMsg {
				t.Errorf("msg = %q, want %q", msg, c.wantMsg)
			}
			if c.wantGen == nil {
				if out.Generated != nil {
					t.Errorf("Generated = %+v, want nil", out.Generated)
				}
				return
			}
			if out.Generated == nil {
				t.Fatalf("Generated = nil, want %+v", c.wantGen)
			}
			if out.Generated.By != c.wantGen.By || out.Generated.At != c.wantGen.At {
				t.Errorf("Generated = %+v, want %+v", out.Generated, c.wantGen)
			}
			if _, left := out.Extra["timestamp"]; left {
				t.Errorf("Extra[timestamp] should be removed")
			}
		})
	}
}

func TestMigrateStatus(t *testing.T) {
	in := &frontmatter.Meta{}
	out, msg := migrateStatus(in)
	if msg != "status: stable (defaulted)" {
		t.Errorf("msg = %q", msg)
	}
	if out.Status != "stable" {
		t.Errorf("Status = %q, want %q", out.Status, "stable")
	}

	// Idempotent: already-set status is left alone.
	in2 := &frontmatter.Meta{Status: "draft"}
	out2, msg2 := migrateStatus(in2)
	if msg2 != "" {
		t.Errorf("expected empty msg, got %q", msg2)
	}
	if out2.Status != "draft" {
		t.Errorf("Status = %q, want %q (unchanged)", out2.Status, "draft")
	}
}

func TestMigrateVersion(t *testing.T) {
	in := &frontmatter.Meta{OKFVersion: "0.1"}
	out, msg := migrateVersion(in, "index.md")
	if msg != "okf_version: 0.1 \u2192 0.2" {
		t.Errorf("msg = %q", msg)
	}
	if out.OKFVersion != "0.2" {
		t.Errorf("OKFVersion = %q, want 0.2", out.OKFVersion)
	}

	// Idempotent.
	in2 := &frontmatter.Meta{OKFVersion: "0.2"}
	out2, msg2 := migrateVersion(in2, "index.md")
	if msg2 != "" {
		t.Errorf("expected empty msg on idempotent run, got %q", msg2)
	}
	if out2.OKFVersion != "0.2" {
		t.Errorf("OKFVersion = %q", out2.OKFVersion)
	}

	// Not the root index → no-op.
	in3 := &frontmatter.Meta{OKFVersion: "0.1"}
	out3, msg3 := migrateVersion(in3, "concepts/a.md")
	if msg3 != "" || out3.OKFVersion != "0.1" {
		t.Errorf("non-root index should be left alone, got msg=%q OKFVersion=%q", msg3, out3.OKFVersion)
	}
}

func TestMigrateCitations(t *testing.T) {
	body := "# Body\n\nSee the data.\n\n# Citations\n\n- id: a, resource: https://example.com/a, title: Source A\n- https://example.com/b\n- [Title C](https://example.com/c)\n"
	in := &frontmatter.Meta{}
	out, bodyOut, msg := migrateCitations(body, in)

	if msg == "" {
		t.Fatalf("expected non-empty msg")
	}
	if len(out.Sources) != 3 {
		t.Fatalf("Sources count = %d, want 3", len(out.Sources))
	}
	if out.Sources[0].Id != "a" || out.Sources[0].Resource != "https://example.com/a" || out.Sources[0].Title != "Source A" {
		t.Errorf("source[0] = %+v", out.Sources[0])
	}
	if out.Sources[1].Resource != "https://example.com/b" {
		t.Errorf("source[1].Resource = %q", out.Sources[1].Resource)
	}
	if out.Sources[2].Title != "Title C" || out.Sources[2].Resource != "https://example.com/c" {
		t.Errorf("source[2] = %+v", out.Sources[2])
	}
	if strings.Contains(bodyOut, "# Citations") {
		t.Errorf("body still contains '# Citations': %q", bodyOut)
	}
	if !strings.Contains(bodyOut, "See the data.") {
		t.Errorf("body should retain other content; got %q", bodyOut)
	}
}

func TestMigrateCitationsNone(t *testing.T) {
	body := "# Body\n\nNo citations here.\n"
	in := &frontmatter.Meta{}
	out, bodyOut, msg := migrateCitations(body, in)
	if msg != "" || len(out.Sources) != 0 || bodyOut != body {
		t.Errorf("no-op transform produced changes: msg=%q body=%q", msg, bodyOut)
	}
}

func TestMigrateCitationsNumberedFormat(t *testing.T) {
	body := "# Body\n\n# Citations\n\n[1] [Internal metrics spec](https://example.com/wiki/metrics/dau)\n[2] https://example.com/docs/inventory\n"
	in := &frontmatter.Meta{}
	out, bodyOut, msg := migrateCitations(body, in)
	if msg == "" {
		t.Fatalf("expected non-empty msg")
	}
	if len(out.Sources) != 2 {
		t.Fatalf("Sources count = %d, want 2; sources=%+v", len(out.Sources), out.Sources)
	}
	if out.Sources[0].Title != "Internal metrics spec" || out.Sources[0].Resource != "https://example.com/wiki/metrics/dau" {
		t.Errorf("source[0] = %+v", out.Sources[0])
	}
	if out.Sources[1].Resource != "https://example.com/docs/inventory" {
		t.Errorf("source[1] = %+v", out.Sources[1])
	}
	if strings.Contains(bodyOut, "# Citations") {
		t.Errorf("body should no longer contain '# Citations'; got %q", bodyOut)
	}
}

func TestParseCitationItem(t *testing.T) {
	cases := []struct {
		name       string
		in         string
		wantRes    string
		wantTitle  string
		wantId     string
	}{
		{"kv pairs", "id: a, resource: https://example.com/x, title: X", "https://example.com/x", "X", "a"},
		{"markdown link", "[Title](https://example.com/y)", "https://example.com/y", "Title", ""},
		{"em-dash separator", "Source Z \u2014 https://example.com/z", "https://example.com/z", "Source Z", ""},
		{"hyphen separator", "Source W - https://example.com/w", "https://example.com/w", "Source W", ""},
		{"bare url", "https://example.com/q", "https://example.com/q", "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := parseCitationItem(c.in)
			if s.Resource != c.wantRes {
				t.Errorf("Resource = %q, want %q", s.Resource, c.wantRes)
			}
			if s.Title != c.wantTitle {
				t.Errorf("Title = %q, want %q", s.Title, c.wantTitle)
			}
			if s.Id != c.wantId {
				t.Errorf("Id = %q, want %q", s.Id, c.wantId)
			}
		})
	}
}

// TestParseCitationItemFallbackPreservesText pins the bug fix for the
// Copilot review: when a line in # Citations is neither a recognised shape
// nor a bare URL, the original text must be preserved under Source.Raw["text"]
// so migration doesn't silently drop content.
func TestParseCitationItemFallbackPreservesText(t *testing.T) {
	in := "see the wiki page for details"
	s := parseCitationItem(in)
	if s.Resource != "" || s.Title != "" || s.Id != "" {
		t.Errorf("expected no structured fields for fallback; got %+v", s)
	}
	if s.Raw["text"] != in {
		t.Errorf("Raw[text] = %v, want %q", s.Raw["text"], in)
	}
}

// TestParseCitationItemKVPairsNoTextBloat pins the second Copilot finding:
// when a citation line of the "id: x, k: v, ..." shape is fully consumed by
// splitKV (i.e. every comma-separated chunk has a colon and was hoisted),
// the original line must NOT be duplicated under Source.Raw["text"].
// The previous code set Raw["text"] whenever `rest != ""`, which was true
// for every kv-pairs line and bloated the migration output by storing every
// line twice.
func TestParseCitationItemKVPairsNoTextBloat(t *testing.T) {
	cases := []string{
		"id: a, resource: https://example.com/x, title: X",
		"id: a, resource: https://example.com/x",
		"id: a, title: A",
	}
	for _, in := range cases {
		t.Run(in, func(t *testing.T) {
			s := parseCitationItem(in)
			if _, ok := s.Raw["text"]; ok {
				t.Errorf("Raw[text] = %v, want absent for fully-hoisted kv-pairs line %q", s.Raw["text"], in)
			}
		})
	}

	// Mixed shape: structured kv pairs PLUS a free-text tail with no colon.
	// splitKV skips the trailing free text; we must preserve the original
	// line under Raw["text"] so nothing is lost.
	mixed := "id: a, resource: https://example.com/x, see issue 123"
	s := parseCitationItem(mixed)
	if s.Id != "a" || s.Resource != "https://example.com/x" {
		t.Errorf("structured fields wrong: %+v", s)
	}
	if s.Raw["text"] != mixed {
		t.Errorf("Raw[text] = %v, want %q (free text tail must be preserved)", s.Raw["text"], mixed)
	}
}

func TestMigrateFileEndToEnd(t *testing.T) {
	dir := t.TempDir()
	src := `---
type: Metric
title: DAU
description: Daily active users
timestamp: 2026-01-15T06:00:00Z
---

# Daily Active Users

See [the dashboard](https://internal/dau).

# Citations

- id: ga, resource: https://analytics.example.com, title: GA dashboard
`
	path := filepath.Join(dir, "dau.md")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	fr, changed, content := migrateFile(path, "dau.md", "human:unknown")
	if !changed {
		t.Fatalf("expected changed=true; changes=%v errors=%v", fr.Changes, fr.Errors)
	}
	// Re-parse the output to verify migration.
	m, err := frontmatter.Parse(content)
	if err != nil {
		t.Fatalf("re-parse: %v\ncontent=%s", err, content)
	}
	if m.Status != "stable" {
		t.Errorf("Status = %q, want stable", m.Status)
	}
	if m.Generated == nil || m.Generated.At != "2026-01-15T06:00:00Z" {
		t.Errorf("Generated = %+v, want at=2026-01-15T06:00:00Z", m.Generated)
	}
	if len(m.Sources) != 1 || m.Sources[0].Resource != "https://analytics.example.com" {
		t.Errorf("Sources = %+v", m.Sources)
	}
	if _, left := m.Extra["timestamp"]; left {
		t.Errorf("timestamp should be removed from Extra")
	}
	if strings.Contains(content, "# Citations") {
		t.Errorf("body should no longer contain '# Citations': %q", content)
	}
}

func TestMigrateFileIdempotent(t *testing.T) {
	dir := t.TempDir()
	src := `---
type: Metric
title: T
timestamp: 2026-01-15T06:00:00Z
---

# T

# Citations

- https://example.com/a
`
	path := filepath.Join(dir, "a.md")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	_, _, first := migrateFile(path, "a.md", "human:unknown")
	if err := os.WriteFile(path, []byte(first), 0o644); err != nil {
		t.Fatal(err)
	}
	fr, changed, second := migrateFile(path, "a.md", "human:unknown")
	if changed {
		t.Errorf("second pass should be a no-op, but reported changed; changes=%v", fr.Changes)
	}
	if second != first {
		t.Errorf("idempotent: second pass differs from first:\n%s\n---\n%s", first, second)
	}
}

// writeFileAll is a test helper that mkdir-p's the parent directory.
func writeFileAll(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestMigrateBundleDryRun(t *testing.T) {
	dir := t.TempDir()
	writeFileAll(t, filepath.Join(dir, "index.md"), "---\nokf_version: \"0.1\"\ntitle: T\ndescription: D\n---\n# Bundle\n")
	writeFileAll(t, filepath.Join(dir, "metrics", "dau.md"), "---\ntype: Metric\ntitle: DAU\ntimestamp: 2026-01-15T06:00:00Z\n---\n")
	writeFileAll(t, filepath.Join(dir, "metrics", "wau.md"), "---\ntype: Metric\ntitle: WAU\n---\n\n# Citations\n\n- https://example.com/x\n")

	rep, err := MigrateBundle(dir, "human:unknown", false)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Wrote {
		t.Errorf("Wrote = true on dry-run")
	}
	if len(rep.Files) < 2 {
		t.Errorf("expected at least 2 file reports, got %d", len(rep.Files))
	}

	// Disk should be untouched.
	data, _ := os.ReadFile(filepath.Join(dir, "index.md"))
	if !strings.Contains(string(data), "okf_version: \"0.1\"") {
		t.Errorf("dry-run modified disk; index.md = %s", data)
	}
}

func TestMigrateBundleWriteAndIdempotent(t *testing.T) {
	dir := t.TempDir()
	writeFileAll(t, filepath.Join(dir, "index.md"), "---\nokf_version: \"0.1\"\ntitle: T\ndescription: D\n---\n# Bundle\n")
	writeFileAll(t, filepath.Join(dir, "metrics", "dau.md"), "---\ntype: Metric\ntitle: DAU\ntimestamp: 2026-01-15T06:00:00Z\n---\n")

	if _, err := MigrateBundle(dir, "human:unknown", true); err != nil {
		t.Fatal(err)
	}
	// First pass should have migrated.
	data, _ := os.ReadFile(filepath.Join(dir, "index.md"))
	if !strings.Contains(string(data), "okf_version: \"0.2\"") {
		t.Errorf("expected okf_version 0.2 in index.md after write, got %s", data)
	}
	dauData, _ := os.ReadFile(filepath.Join(dir, "metrics", "dau.md"))
	if !strings.Contains(string(dauData), "generated:") || strings.Contains(string(dauData), "timestamp:") {
		t.Errorf("expected generated:, no timestamp: in dau.md, got %s", dauData)
	}

	// Second pass should be no-op (no Files reported).
	rep2, err := MigrateBundle(dir, "human:unknown", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep2.Files) != 0 {
		t.Errorf("idempotent: second pass reported %d file changes, want 0; changes=%v", len(rep2.Files), rep2.Files)
	}
}

func TestMigrateBundleNotADirectory(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "x")
	if err := os.WriteFile(file, []byte("hi"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := MigrateBundle(file, "human:unknown", false); err == nil {
		t.Errorf("expected error when path is not a directory")
	}
}

func TestFmtCount(t *testing.T) {
	if got := fmtCount(1, "source", "sources"); got != "1 source" {
		t.Errorf("fmtCount(1) = %q, want %q", got, "1 source")
	}
	if got := fmtCount(2, "source", "sources"); got != "2 sources" {
		t.Errorf("fmtCount(2) = %q, want %q", got, "2 sources")
	}
	if got := fmtCount(0, "source", "sources"); got != "0 sources" {
		t.Errorf("fmtCount(0) = %q, want %q", got, "0 sources")
	}
}

// TestRunParsesActorDefaultTwoToken pins the bug fix for the Copilot
// review: the two-token form "--actor-default <actor>" was advertised in
// the help text but the loop `continue`d past the flag and let the next
// token fall through into the bundle path. We confirm:
//
//   - both --actor-default=<a> and --actor-default <a> are accepted
//   - an --actor-default with no following token errors out cleanly
//   - --help exits 0 without touching the bundle path
func TestRunParsesActorDefaultTwoToken(t *testing.T) {
	dir := t.TempDir()
	// Empty bundle: dry-run, no work to do, but the flags still have to
	// parse correctly and return 0 (no hard violations on an empty dir).

	prog := "okf-migrate-v01-to-v02"
	// Two-token form.
	if got := run([]string{prog, dir, "--actor-default", "human:test"}); got != 0 {
		t.Errorf("run() with two-token --actor-default = %d, want 0", got)
	}
	// Equal-sign form.
	if got := run([]string{prog, dir, "--actor-default=human:test"}); got != 0 {
		t.Errorf("run() with = form --actor-default = %d, want 0", got)
	}
	// --actor-default with no value errors out cleanly.
	if got := run([]string{prog, dir, "--actor-default"}); got == 0 {
		t.Errorf("run() with --actor-default and no value = 0, want non-zero")
	}
	// --help returns 0 without needing a bundle path.
	if got := run([]string{prog, "--help"}); got != 0 {
		t.Errorf("run() --help = %d, want 0", got)
	}
}
