// Package folder implements Violet's filesystem-native Markdown workspace:
// directory scanning, atomic .md I/O, ./<filename>_assets/ image storage,
// reversible OS-trash operations, external file watching, and workspace search.
package folder

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/TOKAMAK9000/violet/internal/app/markdown"
)

// Entry represents a file or directory inside a workspace folder.
type Entry struct {
	Path     string
	RelPath  string
	Name     string
	IsDir    bool
	ModTime  time.Time
	Size     int64
	Children []*Entry
}

// DisplayName returns the user-facing label (stripping .md/.markdown extensions
// for Markdown files while preserving directory names and other extensions).
func (e *Entry) DisplayName() string {
	if e.IsDir {
		return e.Name
	}
	lower := strings.ToLower(e.Name)
	switch {
	case strings.HasSuffix(lower, ".markdown"):
		return e.Name[:len(e.Name)-len(".markdown")]
	case strings.HasSuffix(lower, ".md"):
		return e.Name[:len(e.Name)-len(".md")]
	default:
		return e.Name
	}
}

// IsMarkdownFile reports whether name has a supported Markdown/text extension.
func IsMarkdownFile(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".md", ".markdown", ".mdown", ".mkd", ".txt":
		return true
	default:
		return false
	}
}

// Scan recursively reads root into a sorted tree, hiding dotfiles and sibling
// `<stem>_assets` folders that belong to a Markdown file in the same directory.
func Scan(root string) (*Entry, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(absRoot)
	if err != nil {
		return nil, err
	}
	node := &Entry{
		Path:    absRoot,
		RelPath: "",
		Name:    filepath.Base(absRoot),
		IsDir:   true,
		ModTime: info.ModTime(),
	}
	if err := scanDir(absRoot, absRoot, node); err != nil {
		return nil, err
	}
	return node, nil
}

func scanDir(root, dir string, parent *Entry) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	assetDirs := map[string]bool{}
	for _, de := range entries {
		if !de.IsDir() && IsMarkdownFile(de.Name()) {
			assetDirs[strings.ToLower(markdown.AssetsDirName(de.Name()))] = true
		}
	}
	var children []*Entry
	for _, de := range entries {
		name := de.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		if de.IsDir() {
			if assetDirs[strings.ToLower(name)] {
				continue
			}
			full := filepath.Join(dir, name)
			rel, _ := filepath.Rel(root, full)
			info, _ := de.Info()
			var mod time.Time
			if info != nil {
				mod = info.ModTime()
			}
			sub := &Entry{
				Path:    full,
				RelPath: filepath.ToSlash(rel),
				Name:    name,
				IsDir:   true,
				ModTime: mod,
			}
			if err := scanDir(root, full, sub); err == nil {
				children = append(children, sub)
			}
			continue
		}
		if !IsMarkdownFile(name) {
			continue
		}
		full := filepath.Join(dir, name)
		rel, _ := filepath.Rel(root, full)
		info, _ := de.Info()
		var mod time.Time
		var size int64
		if info != nil {
			mod = info.ModTime()
			size = info.Size()
		}
		children = append(children, &Entry{
			Path:    full,
			RelPath: filepath.ToSlash(rel),
			Name:    name,
			IsDir:   false,
			ModTime: mod,
			Size:    size,
		})
	}
	slices.SortFunc(children, compareEntries)
	parent.Children = children
	return nil
}

func compareEntries(a, b *Entry) int {
	if a.IsDir != b.IsDir {
		if a.IsDir {
			return -1
		}
		return 1
	}
	return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
}

// FlatRow is one visible row in a flattened sidebar tree.
type FlatRow struct {
	Entry *Entry
	Depth int
}

// FlattenVisible returns visible tree rows in display order given expanded
// directory paths.
func FlattenVisible(root *Entry, expanded map[string]bool) []FlatRow {
	if root == nil {
		return nil
	}
	var out []FlatRow
	var walk func(children []*Entry, depth int)
	walk = func(children []*Entry, depth int) {
		for _, child := range children {
			out = append(out, FlatRow{Entry: child, Depth: depth})
			if child.IsDir && expanded[child.Path] {
				walk(child.Children, depth+1)
			}
		}
	}
	walk(root.Children, 0)
	return out
}

// CollectFiles returns all Markdown file entries in depth-first order.
func CollectFiles(root *Entry) []*Entry {
	if root == nil {
		return nil
	}
	var out []*Entry
	var walk func(*Entry)
	walk = func(e *Entry) {
		for _, ch := range e.Children {
			if ch.IsDir {
				walk(ch)
			} else {
				out = append(out, ch)
			}
		}
	}
	walk(root)
	return out
}
