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

// ActorEvent records which actor (human, process, or agent) performed an
// action and when, per the OKF v0.2 "generated"/"verified" fields.
type ActorEvent struct {
	By string
	At string
}

// IsEmpty reports whether the event carries no identifying information
// (no actor and no timestamp). An event decoded from a bare `generated: {}`
// mapping — or a `generated:` with no `by`/`at` keys — is considered empty
// even though the pointer itself is non-nil.
func (e *ActorEvent) IsEmpty() bool {
	return e == nil || (e.By == "" && e.At == "")
}

// Source is one hoisted entry of a "sources:" list. Keys not hoisted into
// fields (author, usage_count, last_modified, ...) are preserved verbatim in
// Raw so producers' metadata survives a round-trip.
type Source struct {
	Id       string
	Resource string
	Title    string
	Raw      map[string]any
}

// Meta is the parsed frontmatter of an OKF .md file. Only the well-known keys
// are hoisted into fields; every other key is preserved verbatim in Extra so
// producers' metadata survives a round-trip.
type Meta struct {
	Type        string
	Title       string
	Description string
	OKFVersion  string
	Status      string
	StaleAfter  string
	Generated   *ActorEvent
	Verified    []ActorEvent
	Sources     []Source
	Extra       map[string]any
}

// HasContent reports whether the frontmatter block declared any keys at all
// (i.e. the mapping was non-empty). An empty block ("---\n---") has none.
// The v0.2 hoisted fields (status, stale_after, generated, verified,
// sources) are part of the check so a concept carrying only those keys is
// still recognised as having content.
func (m *Meta) HasContent() bool {
	if m == nil {
		return false
	}
	return m.Type != "" || m.Title != "" || m.Description != "" ||
		m.OKFVersion != "" || m.Status != "" || m.StaleAfter != "" ||
		m.Generated != nil || len(m.Verified) > 0 || len(m.Sources) > 0 ||
		len(m.Extra) > 0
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
		case "status":
			m.Status = scalar(val)
		case "stale_after":
			m.StaleAfter = scalar(val)
		case "generated":
			m.Generated = decodeActorEvent(val)
		case "verified":
			m.Verified = decodeActorEvents(val)
		case "sources":
			m.Sources = decodeSources(val)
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

// decodeActorEvent converts the mapping node of one "by"/"at" event, or nil
// for anything that is not a mapping (empty value, scalar, null, sequence).
func decodeActorEvent(n *yaml.Node) *ActorEvent {
	if n.Kind != yaml.MappingNode {
		return nil
	}
	e := &ActorEvent{}
	for i := 0; i+1 < len(n.Content); i += 2 {
		switch n.Content[i].Value {
		case "by":
			e.By = scalar(n.Content[i+1])
		case "at":
			e.At = scalar(n.Content[i+1])
		}
	}
	return e
}

// decodeActorEvents parses a "verified:" value under the OKF v0.2 rule that a
// bare mapping counts as a one-element list. A sequence node walks each
// element; anything else (empty value, null) yields an empty, non-nil slice.
func decodeActorEvents(n *yaml.Node) []ActorEvent {
	out := []ActorEvent{}
	switch n.Kind {
	case yaml.MappingNode:
		if e := decodeActorEvent(n); e != nil {
			out = append(out, *e)
		}
	case yaml.SequenceNode:
		for _, item := range n.Content {
			if e := decodeActorEvent(item); e != nil {
				out = append(out, *e)
			}
		}
	}
	return out
}

// decodeSources parses a "sources:" list. Each mapping entry hoists the
// well-known id/resource/title keys and preserves every other sub-key in Raw.
func decodeSources(n *yaml.Node) []Source {
	var out []Source
	if n.Kind != yaml.SequenceNode {
		return out
	}
	for _, item := range n.Content {
		if item.Kind != yaml.MappingNode {
			continue
		}
		src := Source{Raw: map[string]any{}}
		for i := 0; i+1 < len(item.Content); i += 2 {
			key := item.Content[i].Value
			val := item.Content[i+1]
			switch key {
			case "id":
				src.Id = scalar(val)
			case "resource":
				src.Resource = scalar(val)
			case "title":
				src.Title = scalar(val)
			default:
				var v any
				_ = val.Decode(&v)
				src.Raw[key] = v
			}
		}
		out = append(out, src)
	}
	return out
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

// Marshal serializes a Meta to YAML suitable for writing between "---"
// delimiters. Keys are emitted in alphabetical order (the default for
// gopkg.in/yaml.v3); YAML key order is not significant for parsing or
// round-trip semantics, and this stable ordering keeps test fixtures
// diff-friendly. Empty optional fields are omitted so the rendered YAML
// stays minimal.
//
// Source.Raw maps are merged into the top-level entry of each source, so
// preserved producer metadata (author, usage_count, last_modified, ...)
// survives the round trip alongside the hoisted id / resource / title.
//
// A nil Meta returns "type: \"\"" as a safe default.
func Marshal(m *Meta) (string, error) {
	if m == nil {
		return "type: \"\"\n", nil
	}
	out := map[string]any{}

	if m.Type != "" {
		out["type"] = m.Type
	}
	if m.Title != "" {
		out["title"] = m.Title
	}
	if m.Description != "" {
		out["description"] = m.Description
	}
	if m.OKFVersion != "" {
		out["okf_version"] = m.OKFVersion
	}
	if m.Status != "" {
		out["status"] = m.Status
	}
	if m.StaleAfter != "" {
		out["stale_after"] = m.StaleAfter
	}
	if m.Generated != nil {
		out["generated"] = actorEventMap(m.Generated)
	}
	if len(m.Verified) > 0 {
		vs := make([]map[string]string, 0, len(m.Verified))
		for _, v := range m.Verified {
			vs = append(vs, actorEventMap(&v))
		}
		out["verified"] = vs
	}
	if len(m.Sources) > 0 {
		srcs := make([]map[string]any, 0, len(m.Sources))
		for _, s := range m.Sources {
			entry := map[string]any{}
			if s.Id != "" {
				entry["id"] = s.Id
			}
			if s.Resource != "" {
				entry["resource"] = s.Resource
			}
			if s.Title != "" {
				entry["title"] = s.Title
			}
			for k, v := range s.Raw {
				if _, taken := entry[k]; !taken {
					entry[k] = v
				}
			}
			srcs = append(srcs, entry)
		}
		out["sources"] = srcs
	}
	for k, v := range m.Extra {
		if _, taken := out[k]; !taken {
			out[k] = v
		}
	}

	b, err := yaml.Marshal(out)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func actorEventMap(a *ActorEvent) map[string]string {
	if a == nil {
		return map[string]string{}
	}
	return map[string]string{"by": a.By, "at": a.At}
}
