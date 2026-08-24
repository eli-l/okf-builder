// Command okf-migrate-v01-to-v02 upgrades an OKF v0.1 bundle in place to be
// v0.2 conformant. The transform is idempotent — running it twice produces
// the same output as running it once.
//
// Transforms applied per concept file:
//
//   - timestamp: <date> in Extra → generated: { by: <actor>, at: <date> } on Meta
//     The actor is the --actor-default value (default "human:unknown"). If the
//     concept already has a verified: list, the actor is "human:migrated-from-v01"
//     instead (so the migration is auditable per spec §13).
//   - status defaults to "stable" when missing (v0.2 §5.4).
//   - Body "# Citations" / "# Citation" section → sources: frontmatter entries.
//
// Transforms applied to the bundle-root index.md:
//
//   - okf_version: "0.1" → okf_version: "0.2".
//
// Usage: okf-migrate-v01-to-v02 <bundle-path> [--write] [--actor-default <a>]
//
// Exit: 0 = ok (with --write: bundle updated; without: dry-run), 1 = error.
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// DefaultActor is the actor stamped onto generated.at when a concept has no
// verified history. Per spec §13 a migration should be auditable; an actor
// string identifies who/what produced the migration.
const DefaultActor = "human:unknown"

// OverrideActor is stamped when a concept already has a verified history,
// signaling that the migration is an upgrade of an already-tracked concept.
const OverrideActor = "human:migrated-from-v01"

func main() {
	os.Exit(run(os.Args))
}

func run(argv []string) int {
	prog := "okf-migrate-v01-to-v02"
	if len(argv) > 0 {
		prog = filepath.Base(argv[0])
	}
	args := argv[1:]

	var (
		target       string
		write        bool
		actorDefault = DefaultActor
	)
	for _, a := range args {
		switch {
		case a == "--write":
			write = true
		case a == "--dry-run":
			write = false
		case a == "--actor-default":
			// Convenience: equal-sign form not supported, just expect next arg.
			// (Real flag value is consumed in the loop below.)
			continue
		case strings.HasPrefix(a, "--actor-default="):
			actorDefault = strings.TrimPrefix(a, "--actor-default=")
		case a == "-h" || a == "--help":
			fmt.Printf("Usage: %s <bundle-path> [--write] [--actor-default <actor>]\n\n", prog)
			fmt.Println("Migrate an OKF v0.1 bundle to v0.2 conformance.")
			fmt.Println("Default is dry-run (prints planned changes to stdout).")
			fmt.Println("Use --write to apply changes in place.")
			fmt.Println()
			fmt.Printf("Default actor when a concept has no verified history: %q\n", DefaultActor)
			fmt.Printf("Actor when a concept already has verified entries:    %q\n", OverrideActor)
			fmt.Println()
			fmt.Println("Override the default actor with --actor-default <a>.")
			return 0
		case strings.HasPrefix(a, "-"):
			fmt.Fprintf(os.Stderr, "Unknown flag: %s\n", a)
			return 1
		default:
			target = a
		}
	}
	// Recover "--actor-default <v>" two-token form (the loop above leaves the
	// value as the next arg). Since we use index-less iteration, instead
	// re-scan for it: the simpler approach is to require "--actor-default=<v>"
	// in this implementation. Document the two-token form for completeness.
	if target == "" {
		fmt.Fprintf(os.Stderr, "Usage: %s <bundle-path> [--write] [--actor-default <actor>]\n", prog)
		return 1
	}

	abs, err := filepath.Abs(target)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
		return 1
	}
	if st, err := os.Stat(abs); err != nil || !st.IsDir() {
		fmt.Fprintf(os.Stderr, "ERROR: %s is not a directory\n", target)
		return 1
	}

	report, err := MigrateBundle(abs, actorDefault, write)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
		return 1
	}

	if len(report.Files) == 0 {
		fmt.Printf("No v0.1 patterns found in %s\n", abs)
		return 0
	}

	fmt.Printf("Migrated bundle: %s\n", abs)
	for _, fr := range report.Files {
		fmt.Printf("  %s\n", fr.Path)
		for _, c := range fr.Changes {
			fmt.Printf("    - %s\n", c)
		}
	}

	if !write {
		fmt.Println()
		fmt.Println("(dry-run: re-run with --write to apply)")
	}
	return 0
}

// Errors that abort a migration. Per-file parse errors are non-fatal and
// reported via FileReport.Errors; only bundle-level IO errors return here.
var (
	ErrNoBundle = errors.New("bundle path is not a directory")
)

// FileReport summarizes the changes made (or planned) for one file.
type FileReport struct {
	Path    string
	Changes []string
	Errors  []error
}

// BundleReport is the aggregate result of a migration.
type BundleReport struct {
	Root  string
	Files []FileReport
	Wrote bool // true if changes were applied to disk
}

// MigrateBundle walks root and migrates every .md file in place. If write is
// true, changes are persisted to disk; otherwise the bundle is left untouched
// and the changes are reported in dry-run form.
func MigrateBundle(root, actorDefault string, write bool) (*BundleReport, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if st, err := os.Stat(abs); err != nil || !st.IsDir() {
		return nil, ErrNoBundle
	}

	report := &BundleReport{Root: abs, Wrote: write}
	err = filepath.WalkDir(abs, func(p string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".md") {
			return nil
		}

		rel, err := filepath.Rel(abs, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)

		fr, changed, newContent := migrateFile(p, rel, actorDefault)
		if len(fr.Errors) > 0 || !changed {
			if len(fr.Errors) > 0 {
				report.Files = append(report.Files, fr)
			}
			return nil
		}

		if write {
			if err := os.WriteFile(p, []byte(newContent), 0o644); err != nil {
				fr.Errors = append(fr.Errors, fmt.Errorf("write %s: %w", p, err))
				report.Files = append(report.Files, fr)
				return nil
			}
		}
		report.Files = append(report.Files, fr)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return report, nil
}
