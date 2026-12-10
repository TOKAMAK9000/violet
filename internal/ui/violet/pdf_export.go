package violet

import (
	"bytes"
	"os"
	"path/filepath"

	"github.com/TOKAMAK9000/violet/internal/app/folder"
	"github.com/TOKAMAK9000/violet/internal/app/themes"
	"github.com/TOKAMAK9000/violet/internal/editor/engine"
	"github.com/TOKAMAK9000/violet/internal/ui/page"
	"github.com/TOKAMAK9000/violet/internal/ui/pdf"
	"github.com/TOKAMAK9000/violet/locales"
	"github.com/egoist/mygo"
)

const printBodyPoints = 11

// exportActivePDF opens a native Save panel and writes the active Markdown
// document as a typeset PDF using Incipit's native PDF engine.
func (a *App) exportActivePDF() {
	d := a.activeDoc()
	if d == nil {
		return
	}
	prog, err := a.product.PrintProgram()
	if err != nil {
		a.postNotice(err.Error(), nil)
		return
	}
	snap := d.engine.Snapshot()
	title := d.title()
	mdPath := d.path
	look := a.themeSettings().WithPalette(themes.DefaultLight())
	colors, prose := look.Semantic(), look.Prose()
	paper := pdf.PaperFor(mygo.App.Region().Locale)
	width := (paper.Width - 2*paper.Margin) * prose.FontSize / printBodyPoints
	win := a.mainWindow

	go func() {
		dst, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent:      win,
			Title:       locales.VioletExportPDF(),
			DefaultPath: title + ".pdf",
			Filters:     []mygo.FileFilter{{Name: "PDF", Extensions: []string{"pdf"}}},
		})
		if err != nil || dst == "" {
			return
		}
		if filepath.Ext(dst) == "" {
			dst += ".pdf"
		}
		pics := &page.Pictures{
			Read: func(media string) ([]byte, error) {
				abs, ok := folder.ResolveAsset(mdPath, media)
				if !ok {
					return nil, os.ErrNotExist
				}
				return os.ReadFile(abs)
			},
			Sync: true,
		}
		docOut := page.Print(engine.New(snap, prog, engine.Options{}), colors, prose, pics, width)
		var buf bytes.Buffer
		if _, err := pdf.Write(&buf, docOut, pdf.Options{Page: paper, Title: title}); err != nil {
			a.onUI(func() { a.postNotice(err.Error(), nil) })
			return
		}
		if err := os.WriteFile(dst, buf.Bytes(), 0o644); err != nil {
			a.onUI(func() { a.postNotice(err.Error(), nil) })
			return
		}
		a.onUI(func() {
			a.postNotice(filepath.Base(dst), &noticeAction{
				label: locales.VioletRevealInFinder(),
				run:   func() { mygo.Shell.ShowItemInFolder(dst) },
			})
		})
	}()
}
