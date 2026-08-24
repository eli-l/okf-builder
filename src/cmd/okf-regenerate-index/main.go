// Command okf-regenerate-index synthesizes an index.md for a directory by
// grouping its concepts by 'type' frontmatter field and listing subdirectories
// last. It replaces src/scripts/legacy/regenerate-index.sh.
//
// Unlike the legacy script, frontmatter is parsed from the delimited block
// only (via internal/frontmatter), so markdown tables in concept bodies can
// never corrupt the YAML parse and silently drop concepts from the index.
//
// Usage: okf-regenerate-index <directory> [--write] [--okf-version <v>]
//
//	--write              Write to <directory>/index.md (default: stdout)
//	--okf-version <v>    okf_version to emit in bundle-root frontmatter
//	                     (default "0.2")
//
// Exit: 0 = ok, 1 = error (usage or target is not a directory).
package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/eli-l/okf-builder/internal/frontmatter"
)

const defaultOKFVersion = "0.2"

var bulletRe = regexp.MustCompile(`^\s*[-*+]`)

func main() {
	os.Exit(run(os.Args))
}

func run(argv []string) int {
	prog := "okf-regenerate-index"
	if len(argv) > 0 {
		prog = filepath.Base(argv[0])
	}
	args := argv[1:]

	write := false
	okfVersion := defaultOKFVersion
	var target string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--write":
			write = true
		case a == "--okf-version":
			if i+1 >= len(args) {
				fmt.Fprintf(os.Stderr, "ERROR: --okf-version requires a value\n")
				return 1
			}
			okfVersion = args[i+1]
			i++
		case a == "-h" || a == "--help":
			fmt.Printf("Usage: %s <directory> [--write] [--okf-version <v>]\n\n", prog)
			fmt.Println("Regenerate index.md for a directory by grouping concepts")
			fmt.Println("in <directory> by their 'type' frontmatter field.")
			fmt.Println()
			fmt.Println("Options:")
			fmt.Println("  --write              Write to <directory>/index.md (default: stdout)")
			fmt.Printf("  --okf-version <v>    okf_version to emit in bundle-root frontmatter (default %q)\n", defaultOKFVersion)
			fmt.Println("  -h                   Show this help")
			return 0
		case strings.HasPrefix(a, "-"):
			fmt.Fprintf(os.Stderr, "Unknown flag: %s\n", a)
			return 1
		default:
			target = a
		}
	}

	if target == "" {
		fmt.Fprintf(os.Stderr, "Usage: %s <directory> [--write] [--okf-version <v>]\n", prog)
		return 1
	}

	if okfVersion == "" {
		fmt.Fprintln(os.Stderr, "ERROR: --okf-version cannot be empty")
		return 1
	}

	if st, err := os.Stat(target); err != nil || !st.IsDir() {
		fmt.Fprintf(os.Stderr, "ERROR: %s is not a directory\n", target)
		return 1
	}

	out, err := render(target, okfVersion)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
		return 1
	}

	if write {
		if err := os.WriteFile(filepath.Join(target, "index.md"), []byte(out), 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
			return 1
		}
		return 0
	}
	fmt.Print(out)
	return 0
}

// render builds the synthesized index for dir. okfVersion is emitted into
// bundle-root index.md frontmatter.
func render(dir, okfVersion string) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		// Surfacing the error here is critical when called with --write:
		// returning "" would silently overwrite <dir>/index.md with empty
		// content, destroying the previous index.
		return "", fmt.Errorf("read %s: %w", dir, err)
	}

	type concept struct {
		file, title, desc, typ string
	}
	var concepts []concept
	seenType := map[string]bool{}
	var typeOrder []string

	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if name == "index.md" || name == "log.md" {
			continue
		}
		if !strings.HasSuffix(name, ".md") {
			continue
		}
		m, perr := frontmatter.Read(filepath.Join(dir, name))
		if perr != nil || m == nil {
			continue
		}
		c := concept{file: name, title: m.Title, desc: m.Description, typ: m.Type}
		concepts = append(concepts, c)
		if c.typ != "" && !seenType[c.typ] {
			seenType[c.typ] = true
			typeOrder = append(typeOrder, c.typ)
		}
	}
	sort.Slice(concepts, func(i, j int) bool { return concepts[i].file < concepts[j].file })
	sort.Strings(typeOrder)

	var subdirs []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if _, err := os.Stat(filepath.Join(dir, e.Name(), "index.md")); err == nil {
			subdirs = append(subdirs, e.Name()+"/")
		}
	}
	sort.Strings(subdirs)

	var sb strings.Builder

	// Bundle root: emit okf_version frontmatter only when this directory has
	// an index.md and its parent does not.
	if _, err := os.Stat(filepath.Join(dir, "index.md")); err == nil {
		parentIndex := filepath.Join(dir, "..", "index.md")
		if _, err := os.Stat(parentIndex); err != nil {
			sb.WriteString("---\n")
			sb.WriteString(fmt.Sprintf("okf_version: %q\n", okfVersion))
			sb.WriteString("---\n")
			sb.WriteString("\n")
		}
	}

	for _, t := range typeOrder {
		if t == "" {
			continue
		}
		sb.WriteString(fmt.Sprintf("# %s\n", t))
		sb.WriteString("\n")
		for _, c := range concepts {
			if c.typ != t {
				continue
			}
			// OKF v0.2 §8: bullet separator is the ASCII hyphen "-", not
			// the em-dash "—" the v0.1 indexer emitted.
			if c.desc != "" {
				sb.WriteString(fmt.Sprintf("* [%s](%s) - %s\n", c.title, c.file, c.desc))
			} else if c.title != "" {
				sb.WriteString(fmt.Sprintf("* [%s](%s)\n", c.title, c.file))
			} else {
				sb.WriteString(fmt.Sprintf("* %s\n", c.file))
			}
		}
		sb.WriteString("\n")
	}

	if len(subdirs) > 0 {
		sb.WriteString("# Subdirectories\n")
		sb.WriteString("\n")
		for _, d := range subdirs {
			dirName := strings.TrimSuffix(d, "/")
			desc := firstParagraph(filepath.Join(dir, d, "index.md"))
			if desc != "" {
				sb.WriteString(fmt.Sprintf("* [%s](%s) - %s\n", dirName, d, desc))
			} else {
				sb.WriteString(fmt.Sprintf("* [%s](%s)\n", dirName, d))
			}
		}
		sb.WriteString("\n")
	}

	return sb.String(), nil
}

// firstParagraph returns the first non-heading, non-blank, non-bullet line of
// the file — the same probe the bash script used for subdir descriptions.
func firstParagraph(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "#") {
			continue
		}
		if strings.TrimSpace(line) == "" {
			continue
		}
		if bulletRe.MatchString(line) {
			continue
		}
		return line
	}
	return ""
}
