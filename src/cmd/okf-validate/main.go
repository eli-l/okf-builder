// Command okf-validate checks a directory against OKF conformance
// requirements (spec §11). It replaces src/scripts/legacy/validate.sh.
//
// Hard requirements (per §11) are unchanged across v0.1 and v0.2:
//
//   - every non-reserved .md has parseable YAML frontmatter
//   - every frontmatter has a non-empty type
//   - index.md / log.md follow §8 / §9 when present
//
// v0.2 bundles additionally receive soft suggestions for missing
// generated / verified / status / sources, and for legacy timestamp and
// body # Citations lists. These never cause a non-zero exit.
//
// Exit codes: 0 = no hard violations, 1 = violations found, 2 = usage error.
package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/eli-l/okf-builder/internal/bundle"
	"github.com/eli-l/okf-builder/internal/frontmatter"
)

// Emoji prefixes (exact byte sequences the bash scripts emitted). ⚠️ and ℹ️
// are followed by TWO spaces; ✅ and ❌ by ONE.
const (
	okEmoji    = "\u2705"       // ✅
	crossEmoji = "\u274c"       // ❌
	warnEmoji  = "\u26a0\uFE0F" // ⚠️
	infoEmoji  = "\u2139\uFE0F" // ℹ️
)

var (
	logHeadingRe = regexp.MustCompile(`^# .*[Uu]pdate [Ll]og`)
	citationsRe  = regexp.MustCompile(`(?m)^\s*#\s*[Cc]itations?\s*$`)
)

func main() {
	os.Exit(run(os.Args))
}

func run(argv []string) int {
	prog := "okf-validate"
	if len(argv) > 0 {
		prog = filepath.Base(argv[0])
	}
	args := argv[1:]

	if len(args) != 1 {
		fmt.Fprintf(os.Stderr, "Usage: %s <bundle-path>\n", prog)
		return 2
	}
	bundlePath := args[0]

	if st, err := os.Stat(bundlePath); err != nil || !st.IsDir() {
		fmt.Fprintf(os.Stderr, "ERROR: %s is not a directory\n", bundlePath)
		return 2
	}

	abs, err := filepath.Abs(bundlePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
		return 2
	}

	b, err := bundle.Walk(abs)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
		return 2
	}

	version := detectVersion(b.RootMeta())
	fmt.Printf("OKF validation (%s): %s\n", version, abs)
	fmt.Println("---")

	if len(b.Files) == 0 {
		fmt.Println(warnEmoji + "  No .md files found.")
		return 0
	}

	hard := 0
	soft := 0
	var types []string

	for _, f := range b.Files {
		switch f.Base {
		case "index.md":
			// Surface parse errors for index.md before the content checks;
			// a malformed root manifest is a real (hard) problem, not a
			// soft suggestion about missing okf_version.
			switch {
			case errors.Is(f.ParseErr, frontmatter.ErrNoFrontmatter):
				// No frontmatter at all is fine for non-root index.md and
				// reported as a soft suggestion below for the root.
				if f.Dir == "" {
					fmt.Println(warnEmoji + "  Root index.md has no okf_version frontmatter (soft suggestion)")
					soft++
				}
			case errors.Is(f.ParseErr, frontmatter.ErrUnterminated):
				hard++
				fmt.Printf("%s Unterminated frontmatter in index.md: %s\n", crossEmoji, f.Path)
			case f.ParseErr != nil:
				hard++
				fmt.Printf("%s Unparseable frontmatter in index.md: %s\n", crossEmoji, f.Path)
			default:
				if f.Dir == "" {
					// Root index.md: okf_version (soft suggestion).
					if f.Meta != nil && f.Meta.OKFVersion != "" {
						fmt.Printf("%s  okf_version: %s\n", infoEmoji, f.Meta.OKFVersion)
					} else {
						fmt.Println(warnEmoji + "  Root index.md has no okf_version frontmatter (soft suggestion)")
						soft++
					}
				} else if f.Meta != nil && f.Meta.HasContent() {
					fmt.Printf("%s  Non-root index.md has frontmatter (soft suggestion, only root should): %s\n", warnEmoji, f.Path)
					soft++
				}
			}
		case "log.md":
			// log.md normally has no frontmatter; only surface real parse
			// errors (not ErrNoFrontmatter) so the soft "missing heading"
			// check still runs when the body is fine.
			switch {
			case errors.Is(f.ParseErr, frontmatter.ErrUnterminated):
				hard++
				fmt.Printf("%s Unterminated frontmatter in log.md: %s\n", crossEmoji, f.Path)
			case f.ParseErr != nil && !errors.Is(f.ParseErr, frontmatter.ErrNoFrontmatter):
				hard++
				fmt.Printf("%s Unparseable frontmatter in log.md: %s\n", crossEmoji, f.Path)
			default:
				if !logHeadingRe.MatchString(firstLine(f.AbsPath)) {
					fmt.Printf("%s  log.md missing '# Directory Update Log' heading: %s\n", warnEmoji, f.Path)
					soft++
				}
			}
		default:
			// Concept file.
			switch {
			case errors.Is(f.ParseErr, frontmatter.ErrNoFrontmatter):
				hard++
				fmt.Printf("%s Missing frontmatter delimiter: %s\n", crossEmoji, f.Path)
			case errors.Is(f.ParseErr, frontmatter.ErrUnterminated):
				hard++
				fmt.Printf("%s Missing closing frontmatter delimiter: %s\n", crossEmoji, f.Path)
			case f.ParseErr != nil:
				// Delimiters present but the block is not valid YAML.
				// (The bash version silently collapsed this into "missing
				// type"; we report it distinctly.)
				hard++
				fmt.Printf("%s Unparseable frontmatter: %s\n", crossEmoji, f.Path)
			case f.Meta == nil || f.Meta.Type == "":
				hard++
				fmt.Printf("%s Missing or empty 'type' field: %s\n", crossEmoji, f.Path)
			default:
				types = append(types, f.Meta.Type)
				if version == "0.2" {
					soft += v02ConceptChecks(f)
				}
			}
		}
	}

	if version != "0.2" {
		fmt.Println(infoEmoji + "  Bundle declares " + version + " (or no version) — consumable by v0.2; consider migrating to v0.2 to use sources/generated/verified/status/Attested Computation.")
	}

	fmt.Println("---")
	fmt.Printf("Concepts: %d\n", len(b.Concepts()))

	if len(types) > 0 {
		fmt.Println()
		fmt.Println("Type distribution:")
		for _, d := range typeDist(types) {
			// "  " + a %7d count field + " " — matches
			// `sort | uniq -c | sort -rn | sed 's/^/  /'`.
			fmt.Printf("  %7d %s\n", d.count, d.name)
		}
	}

	fmt.Println()
	fmt.Printf("Hard violations: %d\n", hard)
	fmt.Printf("Soft suggestions: %d\n", soft)

	if hard > 0 {
		fmt.Println()
		fmt.Println(crossEmoji + " Bundle is NOT conformant to OKF " + version)
		return 1
	}

	fmt.Println()
	fmt.Println(okEmoji + " Bundle is conformant to OKF " + version + " (hard requirements)")
	return 0
}

// detectVersion returns "0.2", "0.1", or "unversioned" based on the root
// index.md's okf_version frontmatter. Anything unrecognized falls through to
// "unversioned" so the validator treats it permissively (spec §11: never
// reject on unknown versions).
func detectVersion(m *frontmatter.Meta) string {
	if m == nil {
		return "unversioned"
	}
	v := m.OKFVersion
	if v == "" {
		return "unversioned"
	}
	// Strip a leading "v" and accept either "0.x" or "0.x.y".
	v = strings.TrimPrefix(v, "v")
	if strings.HasPrefix(v, "0.2") {
		return "0.2"
	}
	if strings.HasPrefix(v, "0.1") {
		return "0.1"
	}
	return "unversioned"
}

// v02ConceptChecks runs the v0.2-specific soft-suggestion checks against
// one concept and returns the number of suggestions reported.
func v02ConceptChecks(f *bundle.File) int {
	n := 0
	m := f.Meta
	if m == nil {
		return 0
	}
	// Missing generated (or legacy timestamp). A bare `generated: {}`
	// mapping parses as a non-nil *ActorEvent but carries no information,
	// so treat it as missing. A partial `generated: { by: x }` (or
	// `generated: { at: y }`) is also incomplete per spec §7 — both fields
	// are required for the event to be meaningful.
	if m.Generated == nil || m.Generated.By == "" || m.Generated.At == "" {
		if _, hasLegacy := m.Extra["timestamp"]; hasLegacy {
			fmt.Printf("%s  Concept has only legacy 'timestamp'; v0.2 wants 'generated: { by, at }': %s\n", warnEmoji, f.Path)
			n++
		} else {
			fmt.Printf("%s  Concept missing 'generated: { by, at }' (recommended in v0.2): %s\n", warnEmoji, f.Path)
			n++
		}
	}
	// Missing status.
	if m.Status == "" {
		fmt.Printf("%s  Concept missing 'status' (v0.2 recommends 'stable' | 'draft' | 'deprecated'): %s\n", warnEmoji, f.Path)
		n++
	}
	// Attested Computation missing runtime.
	if m.Type == "Attested Computation" {
		// We don't hoist runtime yet; peek into Extra so the suggestion is
		// useful even before the parser is extended.
		if _, ok := m.Extra["runtime"]; !ok {
			fmt.Printf("%s  Attested Computation concept missing 'runtime': %s\n", warnEmoji, f.Path)
			n++
		}
	}
	// Body # Citations list.
	body := readBody(f.AbsPath)
	if body != "" && citationsRe.MatchString(body) {
		fmt.Printf("%s  Concept has legacy '# Citations' body list; v0.2 wants 'sources:' frontmatter: %s\n", warnEmoji, f.Path)
		n++
	}
	return n
}

// readBody returns the markdown body (everything after the closing `---` of
// the frontmatter), or "" if the file has no frontmatter or the closing
// delimiter wasn't found. Used only to probe for legacy "# Citations"
// headings.
func readBody(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	lines := strings.Split(string(data), "\n")
	if len(lines) == 0 || strings.TrimRight(lines[0], "\r") != "---" {
		return ""
	}
	for i := 1; i < len(lines); i++ {
		if strings.TrimRight(lines[i], "\r") == "---" {
			return strings.Join(lines[i+1:], "\n")
		}
	}
	return ""
}

type dist struct {
	name  string
	count int
}

// typeDist tallies types, sorted by count descending. Ties are broken by
// reverse-alphabetical type order, reproducing GNU `sort -rn`'s reversed
// last-resort whole-line comparison.
func typeDist(types []string) []dist {
	counts := map[string]int{}
	for _, t := range types {
		counts[t]++
	}
	out := make([]dist, 0, len(counts))
	for name, c := range counts {
		out = append(out, dist{name, c})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].count != out[j].count {
			return out[i].count > out[j].count
		}
		return out[i].name > out[j].name
	})
	return out
}

func firstLine(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	if sc.Scan() {
		return sc.Text()
	}
	return ""
}
