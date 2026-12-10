package folder

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testPNGBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	img.Set(0, 0, color.RGBA{R: 120, G: 80, B: 200, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png.Encode: %v", err)
	}
	return buf.Bytes()
}

func TestScanHidesDotfilesAndSiblingAssets(t *testing.T) {
	root := t.TempDir()
	mustWrite := func(rel, content string) {
		t.Helper()
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mustWrite(".git/HEAD", "ref: refs/heads/main\n")
	mustWrite("note.md", "# Note\n")
	mustWrite("note_assets/pic.png", "fake")
	mustWrite("standalone_assets/keep.md", "# Keep\n")
	mustWrite("sub/chapter.md", "# Chapter\n")

	tree, err := Scan(root)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	var names []string
	for _, ch := range tree.Children {
		names = append(names, ch.Name)
	}
	// Directories first (standalone_assets, sub), then files (note.md).
	// .git and note_assets must be hidden.
	want := "standalone_assets,sub,note.md"
	if got := strings.Join(names, ","); got != want {
		t.Fatalf("top entries = %q, want %q", got, want)
	}
}

func TestSaveAssetRenameAndUndoTrash(t *testing.T) {
	root := t.TempDir()
	trashDir := t.TempDir()
	self := &SelfWrites{}

	mdPath, err := CreateFile(root, "letter")
	if err != nil {
		t.Fatalf("CreateFile: %v", err)
	}
	pic, err := SaveAsset(mdPath, testPNGBytes(t, 16, 12), "brooch.png")
	if err != nil {
		t.Fatalf("SaveAsset: %v", err)
	}
	if pic.Media != "./letter_assets/brooch.png" || pic.Width != 16 || pic.Height != 12 {
		t.Fatalf("unexpected picture: %+v", pic)
	}
	if err := WriteMarkdownAtomic(mdPath, "![Brooch]("+pic.Media+")\n", self); err != nil {
		t.Fatalf("WriteMarkdownAtomic: %v", err)
	}

	// Rename letter.md -> violet.md should move letter_assets -> violet_assets and update ref.
	renamed, err := Rename(mdPath, "violet", self)
	if err != nil {
		t.Fatalf("Rename: %v", err)
	}
	if filepath.Base(renamed) != "violet.md" {
		t.Fatalf("renamed = %q", renamed)
	}
	content, err := ReadMarkdown(renamed)
	if err != nil {
		t.Fatalf("ReadMarkdown: %v", err)
	}
	if !strings.Contains(content, "./violet_assets/brooch.png") {
		t.Fatalf("expected updated asset ref, got %q", content)
	}
	if _, err := os.Stat(filepath.Join(root, "violet_assets", "brooch.png")); err != nil {
		t.Fatalf("expected moved asset file: %v", err)
	}

	// Trash and Undo Restore.
	undo, err := Trash(renamed, trashDir)
	if err != nil {
		t.Fatalf("Trash: %v", err)
	}
	if _, err := os.Stat(renamed); !os.IsNotExist(err) {
		t.Fatalf("expected file to be moved to trash")
	}
	if err := RestoreTrash(undo); err != nil {
		t.Fatalf("RestoreTrash: %v", err)
	}
	if _, err := os.Stat(renamed); err != nil {
		t.Fatalf("expected restored file: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "violet_assets", "brooch.png")); err != nil {
		t.Fatalf("expected restored asset file: %v", err)
	}
}
