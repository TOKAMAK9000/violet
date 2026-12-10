package markdown

import (
	"path"
	"path/filepath"
	"strings"

	"github.com/TOKAMAK9000/violet/internal/editor/doc"
	"github.com/TOKAMAK9000/violet/internal/editor/profile"
	"github.com/yuin/goldmark/text"
)

// DocumentMeta carries non-body metadata preserved across Markdown file
// load/save cycles, such as leading YAML frontmatter.
type DocumentMeta struct {
	Frontmatter string
}

// ExtractFrontmatter splits a leading YAML frontmatter block (`---\n...\n---`)
// from raw Markdown text. If no valid frontmatter block opens the file,
// frontmatter is "" and body is raw (with normalized line endings and BOM removed).
func ExtractFrontmatter(raw string) (frontmatter, body string) {
	clean := normalizeLineEndings(raw)
	if !strings.HasPrefix(clean, "---\n") {
		return "", clean
	}
	rest := clean[4:]
	offset := 4
	for len(rest) > 0 {
		line, after, hasNL := strings.Cut(rest, "\n")
		trimmed := strings.TrimRight(line, " \t")
		if trimmed == "---" || trimmed == "..." {
			end := offset + len(line)
			if hasNL {
				end++
			}
			fm := clean[:end]
			rem := strings.TrimLeft(clean[end:], "\n")
			return fm, rem
		}
		if !hasNL {
			break
		}
		offset += len(line) + 1
		rest = after
	}
	return "", clean
}

// LoadDocument parses a Markdown file into a schema-valid editor Snapshot
// rooted at root, preserving links, frontmatter, raw HTML, and Typst math.
func LoadDocument(root doc.ID, seed uint64, marks *doc.Interner, raw string, opt Options) (*doc.Snapshot, DocumentMeta, error) {
	if marks == nil {
		marks = doc.NewInterner()
	}
	fm, body := ExtractFrontmatter(raw)
	body = stripControls(body, true)
	opt.PreserveSyntax = true

	var blocks []*doc.Node
	if body != "" {
		src := []byte(body)
		docNode := mdParser.Parser().Parse(text.NewReader(src))
		c := &mdConverter{
			src:    src,
			schema: profile.Schema(),
			marks:  marks,
			opt:    opt,
		}
		c.convertDocument(docNode)
		blocks = c.blocks
	}
	if len(blocks) == 0 {
		blocks = []*doc.Node{profile.NewParagraph()}
	}

	bare, err := doc.NewSnapshot(profile.Schema(), marks, doc.NewNodeWithID(root, profile.Page, doc.Attrs{}, "", doc.BlockSlot()), seed)
	if err != nil {
		return nil, DocumentMeta{}, err
	}
	tx := bare.Begin(doc.Origin{Class: doc.OriginCommand})
	if err := tx.Apply(doc.Insert{Parent: root, Nodes: blocks}); err != nil {
		return nil, DocumentMeta{}, err
	}
	snap, err := tx.Commit()
	if err != nil {
		return nil, DocumentMeta{}, err
	}
	return snap, DocumentMeta{Frontmatter: fm}, nil
}

// FormatDocument formats root and its preserved metadata back into a UTF-8
// Markdown file string.
func FormatDocument(root *doc.Node, meta DocumentMeta, picture func(media string) string) string {
	body := Document(root, picture)
	if meta.Frontmatter == "" {
		return body
	}
	fm := meta.Frontmatter
	if !strings.HasSuffix(fm, "\n") {
		fm += "\n"
	}
	if body == "" {
		return fm
	}
	return fm + "\n" + body
}

// AssetsDirName returns the sibling asset folder name for a Markdown file:
// e.g. "chapter1.md" -> "chapter1_assets".
func AssetsDirName(mdPath string) string {
	base := filepath.Base(mdPath)
	ext := filepath.Ext(base)
	stem := strings.TrimSuffix(base, ext)
	if stem == "" {
		stem = "untitled"
	}
	return stem + "_assets"
}

// RelativeAssetRef returns the Markdown relative reference for an asset stored
// inside mdPath's sibling ./<filename>_assets/ directory.
func RelativeAssetRef(mdPath, assetFileName string) string {
	return "./" + path.Join(AssetsDirName(mdPath), assetFileName)
}

func normalizeLineEndings(raw string) string {
	raw = strings.TrimPrefix(raw, "\uFEFF")
	raw = strings.ToValidUTF8(raw, "\uFFFD")
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	raw = strings.ReplaceAll(raw, "\r", "\n")
	return raw
}
