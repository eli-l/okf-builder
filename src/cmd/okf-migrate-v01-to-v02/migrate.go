package main

import (
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/eli-l/okf-builder/internal/frontmatter"
)

// osReadFile is a package-level alias for os.ReadFile to keep the readFileBytes
// wrapper ergonomic. Tests can override this via the same name if needed.
var osReadFile = os.ReadFile

// citationsRe matches a "# Citations" or "# Citation" heading on its own
// line, followed by zero or more blank lines and a list of items. Items can
// be either "- bullet" markdown lists or "[N] [Title](url)" numbered lists.
// The list ends at the next heading or end-of-file.
var citationsRe = regexp.MustCompile(`(?ms)\n#\s*[Cc]itations?\s*\n+((?:- .*?\n|\[\d+\].*?\n)*)`)

// splitFrontmatter returns (yamlBlock, body). The yamlBlock is the verbatim
// text between the leading and trailing "---" delimiters, exclusive. body is
// everything after the closing delimiter.
func splitFrontmatter(doc string) (yamlBlock, body string, ok bool) {
	// Match on \n boundaries so the leading "---" must be on the first line.
	if !strings.HasPrefix(doc, "---") {
		return "", "", false
	}
	rest := doc[3:]
	// Allow exactly one newline after the opening "---".
	if !strings.HasPrefix(rest, "\n") && !strings.HasPrefix(rest, "\r\n") {
		return "", "", false
	}
	if strings.HasPrefix(rest, "\r\n") {
		rest = rest[2:]
	} else {
		rest = rest[1:]
	}
	// Find the closing "---" on its own line.
	lines := strings.Split(rest, "\n")
	for i, line := range lines {
		trimmed := strings.TrimRight(line, "\r")
		if trimmed == "---" {
			yamlBlock = strings.Join(lines[:i], "\n")
			body = strings.Join(lines[i+1:], "\n")
			return yamlBlock, body, true
		}
	}
	return "", "", false
}

// migrateFile applies all per-file transforms to a single .md file.
// Returns the report, a `changed` flag, and the (possibly rewritten) content.
// The report is always populated even when changed is false (errors are
// surfaced).
func migrateFile(path, relPath, actorDefault string) (fr FileReport, changed bool, newContent string) {
	fr = FileReport{Path: relPath}
	data, err := readFileBytes(path)
	if err != nil {
		fr.Errors = append(fr.Errors, err)
		return fr, false, ""
	}
	doc := string(data)
	yaml, body, ok := splitFrontmatter(doc)
	if !ok {
		// No frontmatter — file is not a concept; skip.
		return fr, false, doc
	}
	m, err := frontmatter.Parse(doc)
	if err != nil {
		fr.Errors = append(fr.Errors, err)
		return fr, false, doc
	}

	transformed := m

	// 1. timestamp → generated (only if Generated is not already set).
	transformed, tsMsg := migrateTimestamp(transformed, actorDefault)
	if tsMsg != "" {
		fr.Changes = append(fr.Changes, tsMsg)
	}

	// 2. status defaults to "stable".
	transformed, statMsg := migrateStatus(transformed)
	if statMsg != "" {
		fr.Changes = append(fr.Changes, statMsg)
	}

	// 3. body "# Citations" → sources[].
	transformed, bodyOut, srcMsg := migrateCitations(body, transformed)
	if srcMsg != "" {
		fr.Changes = append(fr.Changes, srcMsg)
	}

	// 4. okf_version bump on bundle-root index.md.
	transformed, verMsg := migrateVersion(transformed, relPath)
	if verMsg != "" {
		fr.Changes = append(fr.Changes, verMsg)
	}

	// Render the migrated document back to a string.
	rendered, err := renderDoc(yaml, bodyOut, transformed)
	if err != nil {
		fr.Errors = append(fr.Errors, err)
		return fr, false, doc
	}

	if len(fr.Changes) == 0 {
		// Nothing changed.
		return fr, false, doc
	}
	return fr, true, rendered
}

// migrateTimestamp copies a legacy `timestamp` Extra key into a Generated
// ActorEvent. If `verified` is non-empty, OverrideActor is used instead of
// actorDefault. The `timestamp` key is always removed from Extra when found,
// even when Generated is already populated, so the migration is idempotent.
func migrateTimestamp(m *frontmatter.Meta, actorDefault string) (*frontmatter.Meta, string) {
	if m == nil {
		return m, ""
	}
	raw, ok := m.Extra["timestamp"]
	if !ok {
		return m, ""
	}
	delete(m.Extra, "timestamp")
	if m.Generated != nil {
		return m, ""
	}
	at := timestampString(raw)
	if at == "" {
		return m, ""
	}
	by := actorDefault
	if len(m.Verified) > 0 {
		by = OverrideActor
	}
	m.Generated = &frontmatter.ActorEvent{By: by, At: at}
	return m, "timestamp → generated.at (actor=" + by + ")"
}

// timestampString coerces a parsed timestamp scalar into the canonical
// RFC3339-ish string form (YYYY-MM-DDTHH:MM:SSZ) for v0.2 generated.at.
// The YAML parser typically decodes bare ISO timestamps as time.Time;
// we accept that, plus a pre-decoded string, and fall back to "" otherwise.
func timestampString(raw any) string {
	switch v := raw.(type) {
	case string:
		return v
	case time.Time:
		// Use a stable, second-precision UTC representation that round-trips
		// through yaml.v3 cleanly (avoid nanosecond and timezone surprises).
		return v.UTC().Format("2006-01-02T15:04:05Z")
	}
	return ""
}

// migrateStatus defaults Status to "stable" when empty.
func migrateStatus(m *frontmatter.Meta) (*frontmatter.Meta, string) {
	if m == nil || m.Status != "" {
		return m, ""
	}
	m.Status = "stable"
	return m, "status: stable (defaulted)"
}

// migrateCitations scans body for a legacy "# Citations" / "# Citation"
// heading followed by list bullets. Each bullet becomes a Source. Returns
// the modified Meta and the body with the citations section stripped.
//
// Bullet parsing intentionally simple:
//
//   - "- id: foo, resource: https://example.com, title: Example"
//   - "- https://example.com"
//   - "- Some Title — https://example.com"
//   - "- [Title](https://example.com)"
//
// Anything we can't cleanly parse is preserved as a Source.Raw entry with
// the original text under the "text" key, so nothing is lost in migration.
func migrateCitations(body string, m *frontmatter.Meta) (*frontmatter.Meta, string, string) {
	if m == nil {
		return m, body, ""
	}
	loc := citationsRe.FindStringIndex("\n" + body)
	if loc == nil {
		return m, body, ""
	}
	// loc is offset into the prefixed string; back out the +1 offset.
	start := loc[0]
	end := loc[1]
	if start > 0 {
		start--
	}
	if end > 0 {
		end--
	}
	match := body[start:end]
	bodyOut := body[:start] + body[end:]
	// Trim leading newlines that would otherwise leave a blank gap.
	bodyOut = strings.TrimLeft(bodyOut, "\n")
	if !strings.HasPrefix(bodyOut, "\n") && bodyOut != "" {
		bodyOut = "\n" + bodyOut
	}

	// Extract citations from match.
	var sources []frontmatter.Source
	for _, line := range strings.Split(match, "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "- ") {
			item := strings.TrimPrefix(t, "- ")
			sources = append(sources, parseCitationItem(item))
			continue
		}
		// Shape: "[1] [Title](URL)" or "[1] https://example.com".
		if strings.HasPrefix(t, "[") {
			if close := strings.Index(t, "]"); close > 0 {
				item := strings.TrimSpace(t[close+1:])
				if item != "" {
					sources = append(sources, parseCitationItem(item))
				}
			}
		}
	}
	if len(sources) == 0 {
		return m, body, ""
	}
	m.Sources = append(m.Sources, sources...)
	return m, bodyOut, fmtCount(len(sources), "source", "sources") + " extracted from '# Citations'"
}

// fmtCount renders "N source(s)" with simple plural agreement.
func fmtCount(n int, sing, plur string) string {
	if n == 1 {
		return "1 " + sing
	}
	return formatInt(n) + " " + plur
}

// formatInt is a tiny strconv-free helper used inside fmtCount so the
// function reads at the callsite without importing strconv into the file
// twice.
func formatInt(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	digits := []byte{}
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	if neg {
		return "-" + string(digits)
	}
	return string(digits)
}

// citationIDRegex matches a leading "id:" / "id :" key in a bullet item.
// The id value is captured up to the first whitespace or comma, so trailing
// punctuation ("id: foo,") does not leak into the id field.
var citationIDRegex = regexp.MustCompile(`^id\s*:\s*([^\s,]+)[,\s]+(.*)$`)

// citationIDOnlyRegex matches a bullet item that consists only of "id: x"
// with no further key-value pairs (common shape in real bundles).
var citationIDOnlyRegex = regexp.MustCompile(`^id\s*:\s*([^\s,]+)\s*$`)

// parseCitationItem converts one "- <text>" citation line into a Source.
// Tries several common shapes; everything else lands in Raw.
func parseCitationItem(item string) frontmatter.Source {
	s := frontmatter.Source{Raw: map[string]any{}}

	// Shape A: "id: foo, resource: ..., title: ..."
	if sm := citationIDRegex.FindStringSubmatch(item); sm != nil {
		s.Id = sm[1]
		rest := sm[2]
		// Greedy parse of remaining "key: value" pairs. Any comma-separated
		// chunk that lacks a colon is treated as free text — we remember it
		// so we can preserve the original line under Source.Raw["text"] and
		// never silently drop information.
		parts := strings.Split(rest, ",")
		leftover := false
		for _, part := range parts {
			p := strings.TrimSpace(part)
			if p == "" {
				continue
			}
			if colon := strings.Index(p, ":"); colon < 0 {
				leftover = true
				continue
			} else {
				for _, pair := range splitKV(p) {
					k, v := pair[0], pair[1]
					switch k {
					case "resource", "url":
						s.Resource = v
					case "title":
						s.Title = v
					default:
						s.Raw[k] = v
					}
				}
			}
		}
		// Preserve the original text under "text" only when free text
		// survived that splitKV did not consume, so we never lose
		// information but we also don't bloat the migration output.
		if leftover {
			s.Raw["text"] = item
		}
		return s
	}

	// Shape A2: "id: foo" with no further pairs.
	if sm := citationIDOnlyRegex.FindStringSubmatch(item); sm != nil {
		s.Id = sm[1]
		return s
	}

	// Shape B: "[Title](https://...)"
	if strings.HasPrefix(item, "[") {
		if open := strings.Index(item, "]("); open > 0 {
			close := strings.Index(item[open+2:], ")")
			if close > 0 {
				s.Title = strings.TrimSpace(item[1:open])
				s.Resource = item[open+2 : open+2+close]
				return s
			}
		}
	}

	// Shape C: "Title — https://..."
	if idx := strings.LastIndex(item, " — "); idx > 0 {
		s.Title = strings.TrimSpace(item[:idx])
		s.Resource = strings.TrimSpace(item[idx+len(" — "):])
		return s
	}
	if idx := strings.LastIndex(item, " - "); idx > 0 {
		s.Title = strings.TrimSpace(item[:idx])
		s.Resource = strings.TrimSpace(item[idx+3:])
		return s
	}

	// Shape D: bare URL.
	if strings.HasPrefix(item, "http://") || strings.HasPrefix(item, "https://") {
		s.Resource = item
		return s
	}

	// Fallback: the line is neither a recognised shape nor a bare URL.
	// Preserve the original text under Raw["text"] so nothing is silently
	// dropped during migration; consumers reading sources[i].Raw will still
	// see the original citation line.
	if item != "" {
		if s.Raw == nil {
			s.Raw = map[string]any{}
		}
		s.Raw["text"] = item
	}
	return s
}

// splitKV splits a string of "k: v, k2: v2" pairs into [][2]string. The split
// is tolerant: any pair without a colon is skipped.
func splitKV(s string) [][2]string {
	out := [][2]string{}
	for _, part := range strings.Split(s, ",") {
		p := strings.TrimSpace(part)
		if p == "" {
			continue
		}
		colon := strings.Index(p, ":")
		if colon < 0 {
			continue
		}
		out = append(out, [2]string{
			strings.TrimSpace(p[:colon]),
			strings.TrimSpace(p[colon+1:]),
		})
	}
	return out
}

// migrateVersion bumps okf_version from "0.1" to "0.2" on the bundle-root
// index.md.
func migrateVersion(m *frontmatter.Meta, relPath string) (*frontmatter.Meta, string) {
	if m == nil {
		return m, ""
	}
	if relPath != "index.md" {
		return m, ""
	}
	if m.OKFVersion == "0.1" || m.OKFVersion == "v0.1" {
		m.OKFVersion = "0.2"
		return m, "okf_version: 0.1 → 0.2"
	}
	return m, ""
}

// renderDoc serializes a migrated Meta back into a markdown document with
// the same frontmatter delimiters as the input. We re-serialize the YAML
// block using yaml.v3 so the transform is idempotent on round-trip.
//
// The body is the post-citations-extraction content from migrateCitations.
func renderDoc(_ string, body string, m *frontmatter.Meta) (string, error) {
	yamlText, err := frontmatter.Marshal(m)
	if err != nil {
		return "", err
	}
	var sb strings.Builder
	sb.WriteString("---\n")
	sb.WriteString(yamlText)
	sb.WriteString("---\n")
	sb.WriteString(body)
	return sb.String(), nil
}

// readFileBytes is a thin wrapper for readability (and to allow mocking in
// future tests if needed).
func readFileBytes(path string) ([]byte, error) {
	return osReadFile(path)
}
