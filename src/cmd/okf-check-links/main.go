// Command okf-check-links finds broken bundle-relative links in an OKF
// bundle. It replaces src/scripts/legacy/check-links.sh.
//
// Two sources of links are scanned:
//
//  1. Markdown body: every `](/path.md)` in any .md file.
//  2. Frontmatter path fields: top-level `resource`, plus each entry of
//     `sources[].resource`.
//
// Link resolution:
//
//   - "/foo/bar.md" → <bundleRoot>/foo/bar.md (bundle-relative).
//   - "../foo.md", "./foo.md", "foo.md" → resolved against the containing file's
//     directory.
//   - "http://...", "https://..." → skipped (not a bundle link).
//   - "" → skipped.
//
// Usage: okf-check-links <bundle-path>
// Exit:  0 = no broken links, 1 = broken links found, 2 = usage error.
package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/eli-l/okf-builder/internal/bundle"
)

// linkRe matches `](/path/to/x.md)` — the bash script scanned for this exact
// shape with `grep -rEho '\]\(/[^)]+\.md\)'`.
var linkRe = regexp.MustCompile(`\]\(/[^)]+\.md\)`)

func main() {
	os.Exit(run(os.Args))
}

func run(argv []string) int {
	prog := "okf-check-links"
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

	links, err := scan(bundlePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: scan %s: %v\n", bundlePath, err)
		return 1
	}
	if len(links) == 0 {
		fmt.Printf("No bundle-relative links found in %s\n", bundlePath)
		return 0
	}

	broken := 0
	total := 0
	for _, p := range links {
		total++
		if _, err := os.Stat(p); err == nil {
			fmt.Printf("\u2705 %s\n", p) // ✅
		} else {
			fmt.Printf("\u274c BROKEN: %s\n", p) // ❌
			broken++
		}
	}

	fmt.Println()
	fmt.Printf("Total links: %d\n", total)
	fmt.Printf("Broken:      %d\n", broken)

	if broken > 0 {
		return 1
	}
	return 0
}

// scan collects the unique set of resolved link targets across every file in
// root, sorted. The values are absolute filesystem paths so the caller can
// os.Stat them directly.
func scan(root string) ([]string, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}

	b, err := bundle.Walk(abs)
	if err != nil {
		return nil, err
	}

	set := map[string]bool{}

	// Body links.
	for _, f := range b.Files {
		collectBodyLinks(f.AbsPath, abs, set)
	}

	// Frontmatter path fields: top-level `resource` (currently in Extra;
	// the parser does not hoist it) and sources[].resource.
	for _, f := range b.Files {
		if f.Meta == nil {
			continue
		}
		if res := resourceFromExtra(f.Meta.Extra); res != "" {
			if p, ok := resolveLink(res, abs, filepath.Dir(f.AbsPath)); ok {
				set[p] = true
			}
		}
		for _, s := range f.Meta.Sources {
			if s.Resource == "" {
				continue
			}
			if p, ok := resolveLink(s.Resource, abs, filepath.Dir(f.AbsPath)); ok {
				set[p] = true
			}
		}
	}

	out := make([]string, 0, len(set))
	for p := range set {
		out = append(out, p)
	}
	sort.Strings(out)
	return out, nil
}

// collectBodyLinks scans a single markdown file for `](/path.md)` markdown
// link patterns and inserts their resolved targets into the set. bundleRoot
// is the bundle's absolute path (used to resolve `/...` links); fileDir is
// the file's directory (used to resolve relative links).
func collectBodyLinks(path, bundleRoot string, set map[string]bool) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	fileDir := filepath.Dir(path)
	for sc.Scan() {
		for _, m := range linkRe.FindAllString(sc.Text(), -1) {
			// m looks like `](/path/x.md)` → strip `](` and `)`.
			target := strings.TrimSuffix(strings.TrimPrefix(m, "]("), ")")
			if resolved, ok := resolveLink(target, bundleRoot, fileDir); ok {
				set[resolved] = true
			}
		}
	}
}

// resolveLink converts a single path-valued link target into an absolute
// filesystem path and reports whether the result is suitable to be checked.
//
//   - "/foo/bar.md" → bundleRoot/foo/bar.md (bundle-relative).
//   - "../foo.md", "./foo.md", "foo.md" → resolved against fileDir.
//   - "http://...", "https://..." → skipped (false).
//   - "" → skipped (false).
func resolveLink(value, bundleRoot, fileDir string) (string, bool) {
	if value == "" {
		return "", false
	}
	if strings.HasPrefix(value, "http://") || strings.HasPrefix(value, "https://") {
		return "", false
	}
	if strings.HasPrefix(value, "/") {
		return filepath.Join(bundleRoot, value), true
	}
	return filepath.Join(fileDir, value), true
}

// resourceFromExtra pulls the top-level `resource` field out of the frontmatter
// Extra map. The v0.2 parser does not hoist `resource` to a typed field on
// Meta, so we read it from Extra where unknown keys land.
func resourceFromExtra(extra map[string]any) string {
	if v, ok := extra["resource"]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}
