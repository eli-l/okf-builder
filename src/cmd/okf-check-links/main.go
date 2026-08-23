// Command okf-check-links finds broken bundle-relative links in an OKF
// bundle. It replaces scripts-bash/check-links.sh.
//
// A link is "bundle-relative" when it has the markdown form `](/path/to/x.md)`
// (leading "/"). Each such path is resolved against the bundle root and must
// exist as a file.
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
	bundle := args[0]

	if st, err := os.Stat(bundle); err != nil || !st.IsDir() {
		fmt.Fprintf(os.Stderr, "ERROR: %s is not a directory\n", bundle)
		return 2
	}

	links := scan(bundle)
	if len(links) == 0 {
		fmt.Printf("No bundle-relative links found in %s\n", bundle)
		return 0
	}

	broken := 0
	total := 0
	for _, p := range links {
		total++
		if _, err := os.Stat(filepath.Join(bundle, p)); err == nil {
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

// scan collects the set of unique bundle-relative link targets (leading "/",
// after stripping the markdown `](` and `)` punctuation) across every file in
// root, sorted.
func scan(root string) []string {
	set := map[string]bool{}
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil // ignore errors, matching `grep ... 2>/dev/null`
		}
		f, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer f.Close()
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 1024*1024), 1024*1024)
		for sc.Scan() {
			for _, m := range linkRe.FindAllString(sc.Text(), -1) {
				// m looks like `](/path/x.md)` → strip `](` and `)`.
				target := strings.TrimSuffix(strings.TrimPrefix(m, "]("), ")")
				set[target] = true
			}
		}
		return nil
	})
	if err != nil {
		return nil
	}
	out := make([]string, 0, len(set))
	for p := range set {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}
