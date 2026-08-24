package frontmatter

import (
	"errors"
	"testing"
)

func TestParseConcepts(t *testing.T) {
	doc := `---
type: Service
title: Inventory Service
description: Tracks stock levels and reservations for the warehouse.
resource: https://example.com/services/inventory
tags: [inventory, warehouse]
timestamp: 2026-06-14T06:00:00Z
---

# API

| Method | Path | Purpose |
|--------|------|---------|
| GET | /stock/{sku} | Current quantity. |
`
	m, err := Parse(doc)
	if err != nil {
		t.Fatalf("Parse: unexpected error: %v", err)
	}
	if m.Type != "Service" {
		t.Errorf("Type = %q, want %q", m.Type, "Service")
	}
	if m.Title != "Inventory Service" {
		t.Errorf("Title = %q, want %q", m.Title, "Inventory Service")
	}
	if m.Description != "Tracks stock levels and reservations for the warehouse." {
		t.Errorf("Description = %q", m.Description)
	}
	if m.OKFVersion != "" {
		t.Errorf("OKFVersion = %q, want empty", m.OKFVersion)
	}
	// Unknown keys preserved on round-trip.
	for _, k := range []string{"resource", "tags", "timestamp"} {
		if _, ok := m.Extra[k]; !ok {
			t.Errorf("Extra missing preserved key %q", k)
		}
	}
	// The markdown table in the body must NOT leak into the parse.
	for k := range m.Extra {
		if k == "Method" || k == "GET" {
			t.Errorf("body table leaked into frontmatter: key %q", k)
		}
	}
}

func TestParseBodyWithLeadingPipeDoesNotBreak(t *testing.T) {
	// Regression: bash+yq choked on this (block-scalar indicator at start of
	// a body line), silently reporting "missing type". The block-scoped
	// parser must not.
	doc := `---
type: Service
---

# API

| A | B |
|---|---|
| 1 | 2 |
`
	m, err := Parse(doc)
	if err != nil {
		t.Fatalf("Parse: unexpected error: %v", err)
	}
	if m.Type != "Service" {
		t.Errorf("Type = %q, want Service", m.Type)
	}
}

func TestParseRootIndexWithOKFVersion(t *testing.T) {
	doc := `---
okf_version: "0.1"
title: Example Knowledge Bundle
description: A tiny OKF bundle.
---

# Services

* [Inventory Service](services/inventory.md) — Tracks stock levels.
`
	m, err := Parse(doc)
	if err != nil {
		t.Fatalf("Parse: unexpected error: %v", err)
	}
	if m.OKFVersion != "0.1" {
		t.Errorf("OKFVersion = %q, want %q", m.OKFVersion, "0.1")
	}
	if !m.HasContent() {
		t.Error("HasContent() = false, want true")
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		name string
		doc  string
		want error
	}{
		{"no delimiter", "just a paragraph\n", ErrNoFrontmatter},
		{"unterminated", "---\ntype: Service\n", ErrUnterminated},
		{"invalid yaml", "---\n: bad : yaml :(\n---", ErrParse},
		{"not a mapping", "---\n- a\n- b\n---", ErrParse},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(tt.doc)
			if !errors.Is(err, tt.want) {
				t.Errorf("Parse() error = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestEmptyFrontmatterHasNoContent(t *testing.T) {
	m, err := Parse("---\n---\nbody\n")
	if err != nil {
		t.Fatalf("Parse: unexpected error: %v", err)
	}
	if m.HasContent() {
		t.Error("HasContent() = true, want false for empty block")
	}
}

// TestHasContentIncludesV02Fields pins the bug fix for Copilot review:
// a concept carrying only v0.2 fields (status, stale_after, generated,
// verified, sources) is still recognised as having content. Previously
// HasContent() only checked Type / Title / Description / OKFVersion / Extra,
// so a non-root index.md with only `status: stable` would be misreported.
func TestHasContentIncludesV02Fields(t *testing.T) {
	cases := []struct {
		name string
		meta *Meta
	}{
		{"status only", &Meta{Status: "stable"}},
		{"stale_after only", &Meta{StaleAfter: "2027-01-01T00:00:00Z"}},
		{"generated only", &Meta{Generated: &ActorEvent{By: "human:x", At: "2026-01-01T00:00:00Z"}}},
		{"verified only", &Meta{Verified: []ActorEvent{{By: "human:x", At: "2026-01-01T00:00:00Z"}}}},
		{"sources only", &Meta{Sources: []Source{{Id: "a"}}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if !c.meta.HasContent() {
				t.Errorf("HasContent() = false, want true for %s", c.name)
			}
		})
	}
}

func TestScalarType(t *testing.T) {
	// "type:" with no value must yield an empty Type (not "null"), matching
	// the bash check for 'missing or empty type'.
	m, err := Parse("---\ntype:\n---\n")
	if err != nil {
		t.Fatalf("Parse: unexpected error: %v", err)
	}
	if m.Type != "" {
		t.Errorf("Type = %q, want empty", m.Type)
	}
}

func TestParseStatus(t *testing.T) {
	m, err := Parse("---\nstatus: deprecated\n---\n")
	if err != nil {
		t.Fatalf("Parse: unexpected error: %v", err)
	}
	if m.Status != "deprecated" {
		t.Errorf("Status = %q, want %q", m.Status, "deprecated")
	}
	m, err = Parse("---\ntitle: no status\n---\n")
	if err != nil {
		t.Fatalf("Parse: unexpected error: %v", err)
	}
	if m.Status != "" {
		t.Errorf("Status = %q, want empty", m.Status)
	}
}

func TestParseStaleAfter(t *testing.T) {
	m, err := Parse("---\nstale_after: 2026-09-23T00:00:00Z\n---\n")
	if err != nil {
		t.Fatalf("Parse: unexpected error: %v", err)
	}
	if m.StaleAfter != "2026-09-23T00:00:00Z" {
		t.Errorf("StaleAfter = %q, want %q", m.StaleAfter, "2026-09-23T00:00:00Z")
	}
	m, err = Parse("---\ntitle: no stale_after\n---\n")
	if err != nil {
		t.Fatalf("Parse: unexpected error: %v", err)
	}
	if m.StaleAfter != "" {
		t.Errorf("StaleAfter = %q, want empty", m.StaleAfter)
	}
}

func TestParseGenerated(t *testing.T) {
	m, err := Parse("---\ngenerated: { by: reference_agent/gemini-2.5-pro, at: 2026-06-20T22:53:05Z }\n---\n")
	if err != nil {
		t.Fatalf("Parse: unexpected error: %v", err)
	}
	if m.Generated == nil {
		t.Fatal("Generated = nil, want non-nil")
	}
	if m.Generated.By != "reference_agent/gemini-2.5-pro" {
		t.Errorf("Generated.By = %q, want %q", m.Generated.By, "reference_agent/gemini-2.5-pro")
	}
	if m.Generated.At != "2026-06-20T22:53:05Z" {
		t.Errorf("Generated.At = %q, want %q", m.Generated.At, "2026-06-20T22:53:05Z")
	}
	m, err = Parse("---\ntitle: no generated\n---\n")
	if err != nil {
		t.Fatalf("Parse: unexpected error: %v", err)
	}
	if m.Generated != nil {
		t.Errorf("Generated = %+v, want nil", m.Generated)
	}
}

func TestParseVerifiedList(t *testing.T) {
	doc := `---
verified:
  - { by: human:ahormati, at: 2026-06-25T09:00:00Z }
  - { by: process:finance-nightly, at: 2026-06-26T02:00:00Z }
---
`
	m, err := Parse(doc)
	if err != nil {
		t.Fatalf("Parse: unexpected error: %v", err)
	}
	if len(m.Verified) != 2 {
		t.Fatalf("len(Verified) = %d, want 2", len(m.Verified))
	}
	if m.Verified[0].By != "human:ahormati" || m.Verified[0].At != "2026-06-25T09:00:00Z" {
		t.Errorf("Verified[0] = %+v", m.Verified[0])
	}
	if m.Verified[1].By != "process:finance-nightly" || m.Verified[1].At != "2026-06-26T02:00:00Z" {
		t.Errorf("Verified[1] = %+v", m.Verified[1])
	}
}

func TestParseVerifiedBareMapping(t *testing.T) {
	m, err := Parse("---\nverified: { by: human:ahormati, at: 2026-06-25T09:00:00Z }\n---\n")
	if err != nil {
		t.Fatalf("Parse: unexpected error: %v", err)
	}
	if len(m.Verified) != 1 {
		t.Fatalf("len(Verified) = %d, want 1", len(m.Verified))
	}
	if m.Verified[0].By != "human:ahormati" || m.Verified[0].At != "2026-06-25T09:00:00Z" {
		t.Errorf("Verified[0] = %+v", m.Verified[0])
	}
}

func TestParseVerifiedEmpty(t *testing.T) {
	// "verified:" with no value must yield a length-0, non-nil slice.
	m, err := Parse("---\nverified:\n---\n")
	if err != nil {
		t.Fatalf("Parse: unexpected error: %v", err)
	}
	if m.Verified == nil {
		t.Error("Verified = nil, want non-nil empty slice")
	}
	if len(m.Verified) != 0 {
		t.Errorf("len(Verified) = %d, want 0", len(m.Verified))
	}
}

func TestParseSources(t *testing.T) {
	doc := `---
sources:
  - id: ga4-schema
    resource: https://example.com/schemas/ga4
    title: GA4 schema
    author: team:ga4-docs
    usage_count: 5000
    last_modified: 2026-05-30T00:00:00Z
---
`
	m, err := Parse(doc)
	if err != nil {
		t.Fatalf("Parse: unexpected error: %v", err)
	}
	if len(m.Sources) != 1 {
		t.Fatalf("len(Sources) = %d, want 1", len(m.Sources))
	}
	src := m.Sources[0]
	if src.Id != "ga4-schema" {
		t.Errorf("Id = %q, want %q", src.Id, "ga4-schema")
	}
	if src.Resource != "https://example.com/schemas/ga4" {
		t.Errorf("Resource = %q", src.Resource)
	}
	if src.Title != "GA4 schema" {
		t.Errorf("Title = %q", src.Title)
	}
	for _, k := range []string{"author", "usage_count", "last_modified"} {
		if _, ok := src.Raw[k]; !ok {
			t.Errorf("Raw missing preserved key %q", k)
		}
	}
}

func TestParseRoundTripPreservesUnknowns(t *testing.T) {
	doc := `---
type: Report
usage_window:
  daily: true
  since: 2026-06-01
custom_meta: keep me
---
`
	m, err := Parse(doc)
	if err != nil {
		t.Fatalf("Parse: unexpected error: %v", err)
	}
	if m.Type != "Report" {
		t.Errorf("Type = %q, want %q", m.Type, "Report")
	}
	for _, k := range []string{"usage_window", "custom_meta"} {
		if _, ok := m.Extra[k]; !ok {
			t.Errorf("Extra missing preserved key %q", k)
		}
	}
	if uw, ok := m.Extra["usage_window"].(map[string]any); !ok || uw["daily"] != true {
		t.Errorf("Extra[\"usage_window\"] = %v, want mapping with daily=true", m.Extra["usage_window"])
	}
}

// TestActorEventIsEmpty pins the bug fix for the Copilot review: an empty
// mapping `generated: {}` (or `generated:` with no `by`/`at` keys) parses
// as a non-nil *ActorEvent but carries no information. Callers that need
// to detect "the producer declared a generated: key but did not populate
// it" must use IsEmpty() rather than a nil check.
func TestActorEventIsEmpty(t *testing.T) {
	cases := []struct {
		name string
		in   *ActorEvent
		want bool
	}{
		{"nil", nil, true},
		{"zero value", &ActorEvent{}, true},
		{"empty mapping equivalent", &ActorEvent{By: "", At: ""}, true},
		{"only By", &ActorEvent{By: "human:alice"}, false},
		{"only At", &ActorEvent{At: "2026-08-24"}, false},
		{"both", &ActorEvent{By: "human:alice", At: "2026-08-24"}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.in.IsEmpty(); got != c.want {
				t.Errorf("(%+v).IsEmpty() = %v, want %v", c.in, got, c.want)
			}
		})
	}
}

// TestParseGeneratedEmptyMappingIsEmpty confirms the frontmatter parser
// populates Meta.Generated as a non-nil but empty *ActorEvent when the
// YAML carries `generated: {}` (or `generated:` with no inner keys). This
// is the precondition for TestActorEventIsEmpty above and for the
// validator soft-suggestion fix.
func TestParseGeneratedEmptyMappingIsEmpty(t *testing.T) {
	doc := "---\ngenerated: {}\ntype: X\n---\n"
	m, err := Parse(doc)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if m.Generated == nil {
		t.Fatal("Generated is nil; want non-nil *ActorEvent for `generated: {}`")
	}
	if !m.Generated.IsEmpty() {
		t.Errorf("Generated.IsEmpty() = false, want true for empty mapping")
	}
}
