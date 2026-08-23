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
