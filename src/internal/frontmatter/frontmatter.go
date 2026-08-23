// Package frontmatter reads and parses the YAML frontmatter block of an OKF
// .md file. Only the block between the leading "---" and the first subsequent
// "---" line is parsed, so body content (markdown tables, list bullets, fenced
// code) can never leak into the YAML parser — the failure mode that plagued
// the legacy bash/yq port.
package frontmatter

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// Sentinel errors for the three ways frontmatter parsing can fail.
var (
	// ErrNoFrontmatter: the file does not start with a "---" delimiter line.
	ErrNoFrontmatter = errors.New("missing frontmatter delimiter")
	// ErrUnterminated: an opening delimiter exists but no closing "---" line.
	ErrUnterminated = errors.New("missing closing frontmatter delimiter")
	// ErrParse: the block between the delimiters is not valid YAML (or is
	// not a mapping).
	ErrParse = errors.New("invalid YAML frontmatter")
)

// Meta is the parsed frontmatter of an OKF .md file. Only the well-known keys
// are hoisted into fields; every other key is preserved verbatim in Extra so
// producers' metadata survives a round-trip.
type Meta struct {
	Type        string
	Title       string
	Description string
	OKFVersion  string
	Extra       map[string]any
}

// HasContent reports whether the frontmatter block declared any keys at all
// (i.e. the mapping was non-empty). An empty block ("---\n---") has none.
func (m *Meta) HasContent() bool {
	if m == nil {
		return false
	}
	return m.Type != "" || m.Title != "" || m.Description != "" ||
		m.OKFVersion != "" || len(m.Extra) > 0
}

// Read parses the frontmatter block of the markdown file at path.
func Read(path string) (*Meta, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(string(data))
}

// Parse parses the frontmatter block from an in-memory markdown document.
// The opening delimiter must be exactly "---" on the first line, and the
// closing delimiter is the first subsequent "---" line — the same rules the
// legacy bash validator applied, minus the yq whole-file parsing.
func Parse(doc string) (*Meta, error) {
	lines := strings.Split(doc, "\n")
	if len(lines) == 0 || strings.TrimRight(lines[0], "\r") != "---" {
		return nil, ErrNoFrontmatter
	}
	end := -1
	for i := 1; i < len(lines); i++ {
		if strings.TrimRight(lines[i], "\r") == "---" {
			end = i
			break
		}
	}
	if end < 0 {
		return nil, ErrUnterminated
	}

	body := strings.Join(lines[1:end], "\n")
	m := &Meta{Extra: map[string]any{}}
	if len(strings.TrimSpace(body)) == 0 {
		return m, nil
	}

	var docNode yaml.Node
	if err := yaml.Unmarshal([]byte(body), &docNode); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrParse, err)
	}
	root := &docNode
	if len(root.Content) > 0 {
		root = root.Content[0]
	}
	if root.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("%w: expected a mapping, got %s", ErrParse, kindName(root.Kind))
	}

	for i := 0; i+1 < len(root.Content); i += 2 {
		key := root.Content[i].Value
		val := root.Content[i+1]
		switch key {
		case "type":
			m.Type = scalar(val)
		case "title":
			m.Title = scalar(val)
		case "description":
			m.Description = scalar(val)
		case "okf_version":
			m.OKFVersion = scalar(val)
		default:
			var v any
			_ = val.Decode(&v)
			m.Extra[key] = v
		}
	}
	return m, nil
}

// scalar returns the rendered value of a scalar YAML node, or "" for
// non-scalars (mappings, sequences) and explicitly null values.
func scalar(n *yaml.Node) string {
	if n.Kind == yaml.ScalarNode && n.Tag != "!!null" {
		return n.Value
	}
	return ""
}

func kindName(k yaml.Kind) string {
	switch k {
	case yaml.DocumentNode:
		return "document"
	case yaml.SequenceNode:
		return "sequence"
	case yaml.MappingNode:
		return "mapping"
	case yaml.ScalarNode:
		return "scalar"
	case yaml.AliasNode:
		return "alias"
	}
	return "unknown"
}
