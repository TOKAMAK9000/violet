package markdown

import (
	"testing"

	"github.com/TOKAMAK9000/violet/internal/editor/doc"
	"github.com/TOKAMAK9000/violet/internal/editor/profile"
)

func TestDocumentRoundTripFidelity(t *testing.T) {
	input := `---
title: Violet Evergarden
tags: [letters, notes]
---

# Chapter 1

Hello **bold**, *italic*, ~~strike~~, and ` + "`code`" + `.

Visit [Auto Memories Doll](https://example.com/violet) or <https://violet.local>.

$$typst
sum_(i=1)^n i = (n(n+1))/2
$$

- [ ] Write letter
- [x] Deliver letter

![Emerald Brooch](./chapter1_assets/brooch.png)

| Name | Note |
| --- | ---: |
| Violet | Line 1<br>Line 2 |

<!-- keep html comment -->
`
	opt := Options{
		Picture: func(source string) (profile.Picture, bool) {
			return profile.Picture{Media: source, Width: 320, Height: 240}, true
		},
	}
	snap, meta, err := LoadDocument(1, 42, doc.NewInterner(), input, opt)
	if err != nil {
		t.Fatalf("LoadDocument: %v", err)
	}
	if meta.Frontmatter == "" {
		t.Fatalf("expected frontmatter to be preserved")
	}
	got := FormatDocument(snap.Root(), meta, nil)
	if got != input {
		t.Fatalf("round-trip mismatch:\n--- GOT ---\n%s\n--- WANT ---\n%s", got, input)
	}
}

func TestDocumentEmptyAndPlain(t *testing.T) {
	snap, meta, err := LoadDocument(1, 1, doc.NewInterner(), "", Options{})
	if err != nil {
		t.Fatalf("empty LoadDocument: %v", err)
	}
	if got := FormatDocument(snap.Root(), meta, nil); got != "" {
		t.Fatalf("empty format = %q, want empty", got)
	}

	plain := "Just a quiet paragraph without formatting.\n"
	snap, meta, err = LoadDocument(1, 2, doc.NewInterner(), plain, Options{})
	if err != nil {
		t.Fatalf("plain LoadDocument: %v", err)
	}
	if got := FormatDocument(snap.Root(), meta, nil); got != plain {
		t.Fatalf("plain format = %q, want %q", got, plain)
	}
}

func TestAssetsDirAndRelativeRef(t *testing.T) {
	if got := AssetsDirName("/notes/Letter 01.md"); got != "Letter 01_assets" {
		t.Fatalf("AssetsDirName = %q", got)
	}
	if got := RelativeAssetRef("/notes/chapter1.md", "photo.png"); got != "./chapter1_assets/photo.png" {
		t.Fatalf("RelativeAssetRef = %q", got)
	}
}
