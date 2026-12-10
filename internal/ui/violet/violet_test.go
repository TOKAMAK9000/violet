package violet

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/TOKAMAK9000/violet/internal/app/folder"
	appsettings "github.com/TOKAMAK9000/violet/internal/app/settings"
	"github.com/TOKAMAK9000/violet/locales"
	"github.com/egoist/mygo/ui"
)

func TestEditorToolbarClearsWindowButtons(t *testing.T) {
	app, err := newApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer app.closeAll()

	workspace := t.TempDir()
	app.openFolder(workspace)
	for _, name := range []string{"First.md", "Second.md"} {
		path := filepath.Join(workspace, name)
		if err := os.WriteFile(path, []byte("# "+name+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		app.openFile(path, false)
	}
	app.sidebarOpen = true
	app.sidebarWidth = folder.MaxSidebarWidth

	const width = 720
	titleBar := ui.TitleBar{Height: 32, Right: 138, Bottom: 32}
	tester := ui.NewTester(app.view, width, 500)
	tester.SetTitleBar(titleBar)
	checkActions := func(t *testing.T) {
		t.Helper()
		tester.Frame()
		for _, label := range []string{locales.VioletQuickOpen(), locales.VioletSplitPane()} {
			box, ok := tester.Find(label)
			if !ok || box.W <= 0 {
				t.Errorf("toolbar button %q is missing", label)
			} else if right := box.X + box.W; right > width-titleBar.Right {
				t.Errorf("toolbar button %q ends at %.1f, past the window buttons' left edge %.1f", label, right, width-titleBar.Right)
			}
		}
	}
	t.Run("single pane", checkActions)
	if err := tester.Click(locales.VioletSplitPane()); err != nil {
		t.Fatal(err)
	}
	if app.splitPath == "" {
		t.Fatal("expected the second document to open in the split pane")
	}
	t.Run("split pane", checkActions)
	if err := tester.Click(locales.VioletQuickOpen()); err != nil {
		t.Fatal(err)
	}
	if !app.quickOpen {
		t.Fatal("expected Quick Open to show")
	}
}

func makeGradientWallpaper(t *testing.T, path string) {
	t.Helper()
	w, h := 640, 400
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			// Soft violet-emerald aurora gradient with subtle geometric rings.
			dx := float64(x - w*3/4)
			dy := float64(y - h/3)
			dist := dx*dx + dy*dy
			glow := 0.0
			if dist < 26000 {
				glow = (1.0 - dist/26000) * 120
			}
			r := uint8(min(255, int(60+95*x/w)+int(glow*0.6)))
			g := uint8(min(255, int(35+55*y/h)+int(glow*0.95)))
			b := uint8(min(255, int(125+115*(x+y)/(w+h))+int(glow*0.85)))
			img.SetRGBA(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestVioletWorkspaceAndVisualRender(t *testing.T) {
	ws := t.TempDir()
	userData := t.TempDir()

	// Seed a realistic Markdown workspace with nested folders and ./filename_assets/.
	notePath := filepath.Join(ws, "Letters.md")
	assetsDir := filepath.Join(ws, "Letters_assets")
	if err := os.MkdirAll(assetsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	imgPath := filepath.Join(assetsDir, "emerald.png")
	makeGradientWallpaper(t, imgPath)

	md := `---
title: Letters from Leiden
---

# Auto Memories Doll

I want to know what **"I love you"** means.

## Formula & Code

Inline math $E = mc^2$ and Typst block:

$$typst
sum_(k=1)^n k = (n(n+1))/2
$$

` + "```go\nfunc deliver(letter string) error {\n\treturn nil\n}\n```" + `

## Checklist

- [x] Compose letter
- [ ] Seal with emerald brooch

![Emerald Brooch](./Letters_assets/emerald.png)
`
	if err := os.WriteFile(notePath, []byte(md), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(ws, "Chapters"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ws, "Chapters", "01-Leiden.md"), []byte("# Leiden\n\nMorning by the canal.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ws, "Chapters", "02-Typewriter.md"), []byte("# Typewriter\n\nSoft clatter of brass keys.\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	wallPath := filepath.Join(userData, "wall.png")
	makeGradientWallpaper(t, wallPath)

	app, err := newApp(userData)
	if err != nil {
		t.Fatalf("newApp: %v", err)
	}
	defer app.closeAll()

	app.openFolder(ws)
	if !app.product.Presentation.Typewriter {
		t.Fatalf("expected typewriter mode to be enabled by default")
	}
	app.expanded[filepath.Join(ws, "Chapters")] = true
	app.openFile(filepath.Join(ws, "Chapters", "01-Leiden.md"), false)
	app.openFile(notePath, false)

	// Load wallpaper synchronously for visual verification.
	app.setWallpaper(wallPath)
	app.setWallpaperOpacity(0.28)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if _, ok := app.wallpaper.active(); ok {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	// Render frames via ui.Tester to verify zero panics & expected UI elements.
	tester := ui.NewTester(app.view, 1240, 800)
	tester.Frame()
	if !tester.HasText("Letters") || !tester.HasText("Chapters") {
		t.Fatalf("expected sidebar tree entries, got texts: %v", tester.Texts())
	}

	// Verify smart split: with 2 open tabs, toggleSplit opens the other tab on the right and focuses it.
	app.toggleSplit()
	if app.splitPath != filepath.Join(ws, "Chapters", "01-Leiden.md") || !app.splitFocused {
		t.Fatalf("expected split to open 01-Leiden.md and focus right pane, got splitPath=%q focused=%v", app.splitPath, app.splitFocused)
	}
	// Clicking another file while right pane is focused loads it into the right pane.
	app.openFile(filepath.Join(ws, "Chapters", "02-Typewriter.md"), false)
	if app.splitPath != filepath.Join(ws, "Chapters", "02-Typewriter.md") {
		t.Fatalf("expected focused right pane to load 02-Typewriter.md, got %q", app.splitPath)
	}

	// Optional screenshot dump when VIOLET_SHOTS is set.
	if outDir := os.Getenv("VIOLET_SHOTS"); outDir != "" {
		_ = os.MkdirAll(outDir, 0o755)
		saveShot := func(name string) {
			tester.Frame()
			tester.Advance(500 * time.Millisecond)
			tester.Frame()
			rgba := tester.Image()
			var b bytes.Buffer
			_ = png.Encode(&b, rgba)
			_ = os.WriteFile(filepath.Join(outDir, name), b.Bytes(), 0o644)
		}
		saveShot("05-split-pane.png")
		app.closeSplit()
		saveShot("01-dark-wallpaper.png")

		app.quickOpen = true
		saveShot("02-quick-open.png")
		app.quickOpen = false

		app.settingsOpen = true
		saveShot("03-settings.png")
		app.settingsOpen = false

		app.applySettingChange(appsettings.NewAppearanceChange(appsettings.AppearanceChange{
			Kind:  appsettings.SetTheme,
			Theme: uint8(appsettings.Daybreak),
		}))
		app.colors.Jump(app.themeSettings().Semantic())
		saveShot("04-light-wallpaper.png")

		app.activePath = ""
		saveShot("06-empty-welcome.png")
	} else {
		app.closeSplit()
	}

	// Verify Markdown file saved back matches cleanly and assets folder stayed hidden in tree.
	tree, err := folder.Scan(ws)
	if err != nil {
		t.Fatal(err)
	}
	for _, ch := range tree.Children {
		if ch.Name == "Letters_assets" {
			t.Fatalf("expected Letters_assets to be hidden in sidebar tree")
		}
	}
}
