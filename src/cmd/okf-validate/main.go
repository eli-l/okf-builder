// Command okf-validate checks a directory against OKF v0.1 hard conformance
// requirements (spec §10). It replaces scripts-bash/validate.sh.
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

var logHeadingRe = regexp.MustCompile(`^# .*[Uu]pdate [Ll]og`)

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

	fmt.Printf("OKF v0.1 validation: %s\n", abs)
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
		case "log.md":
			if !logHeadingRe.MatchString(firstLine(f.AbsPath)) {
				fmt.Printf("%s  log.md missing '# Directory Update Log' heading: %s\n", warnEmoji, f.Path)
				soft++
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
			}
		}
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
		fmt.Println(crossEmoji + " Bundle is NOT conformant to OKF v0.1")
		return 1
	}

	fmt.Println()
	fmt.Println(okEmoji + " Bundle is conformant to OKF v0.1 (hard requirements)")
	return 0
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
