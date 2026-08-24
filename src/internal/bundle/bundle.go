// Package bundle walks an OKF bundle directory tree and exposes the .md files
// it contains. Every file's frontmatter is parsed eagerly during the walk, so
// consumers can distinguish "valid concept" (Meta set) from "concept with
// broken/absent frontmatter" (ParseErr set).
package bundle

import (
	"io/fs"
	"path/filepath"
	"sort"
	"strings"

	"github.com/eli-l/okf-builder/internal/frontmatter"
)

// File is one .md file inside a bundle. Path is bundle-relative
// (slash-separated, no leading "./" or "/"); Dir is the slash-separated
// directory portion of Path ("" for a file at the bundle root).
type File struct {
	Path string
	Dir  string
	Base string
	// AbsPath is the file's location on disk, for use with os/file APIs.
	AbsPath string
	// Meta is the parsed frontmatter, or nil when parsing failed.
	Meta *frontmatter.Meta
	// ParseErr holds the reason Meta is nil (frontmatter.ErrNoFrontmatter,
	// ErrUnterminated, ErrParse, or an I/O error).
	ParseErr error
}

// IsReserved reports whether the file uses a reserved filename (index.md or
// log.md) at any level.
func (f *File) IsReserved() bool {
	return f.Base == "index.md" || f.Base == "log.md"
}

// Bundle is a walked OKF bundle rooted at Root (an absolute path).
type Bundle struct {
	Root  string
	Files []*File // all .md files, sorted by Path
}

// Walk scans root and returns a Bundle containing every .md file beneath it in
// lexicographic path order. root must be a readable directory. Files whose
// frontmatter cannot be parsed are included with ParseErr set rather than
// failing the walk, so validators can report them as violations.
func Walk(root string) (*Bundle, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	b := &Bundle{Root: abs}
	err = filepath.WalkDir(abs, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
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
		f := &File{
			Path:    rel,
			Dir:     filepath.ToSlash(filepath.Dir(rel)),
			Base:    d.Name(),
			AbsPath: p,
		}
		if f.Dir == "." {
			f.Dir = ""
		}
		f.Meta, f.ParseErr = frontmatter.Read(p)
		b.Files = append(b.Files, f)
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(b.Files, func(i, j int) bool { return b.Files[i].Path < b.Files[j].Path })
	return b, nil
}

// Concepts returns all non-reserved .md files (anything that is not index.md
// or log.md), sorted by Path.
func (b *Bundle) Concepts() []*File {
	var out []*File
	for _, f := range b.Files {
		if !f.IsReserved() {
			out = append(out, f)
		}
	}
	return out
}

// RootMeta returns the parsed frontmatter of the bundle-root index.md, or
// nil if the bundle has no index.md or its frontmatter didn't parse. Walks
// the cached file list rather than re-reading from disk.
func (b *Bundle) RootMeta() *frontmatter.Meta {
	for _, f := range b.Files {
		if f.Base == "index.md" && f.Dir == "" {
			return f.Meta
		}
	}
	return nil
}
