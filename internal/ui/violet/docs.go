package violet

import (
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/TOKAMAK9000/violet/internal/app/folder"
	"github.com/TOKAMAK9000/violet/internal/app/markdown"
	"github.com/TOKAMAK9000/violet/internal/app/storage"
	"github.com/TOKAMAK9000/violet/internal/editor/doc"
	"github.com/TOKAMAK9000/violet/internal/editor/engine"
	"github.com/TOKAMAK9000/violet/internal/editor/policies/find"
	"github.com/TOKAMAK9000/violet/internal/editor/policies/outline"
	"github.com/TOKAMAK9000/violet/internal/editor/policies/statistics"
	"github.com/TOKAMAK9000/violet/internal/editor/policy"
	"github.com/TOKAMAK9000/violet/internal/editor/profile"
	"github.com/TOKAMAK9000/violet/internal/editor/vocab"
	"github.com/TOKAMAK9000/violet/internal/ui/page"
	"github.com/TOKAMAK9000/violet/locales"
	"github.com/egoist/mygo"
)

const pageRoot doc.ID = 1

// openDoc represents an open Markdown file tab with its headless editor engine,
// primary page.Element, optional split-pane page.Element, and autosave state.
type openDoc struct {
	path     string
	meta     markdown.DocumentMeta
	engine   *engine.Engine
	primary  *page.Element
	split    *page.Element
	pictures *page.Pictures

	savedSnap  *doc.Snapshot
	dirtySince time.Time
	dirty      bool

	outlineSnap *doc.Snapshot
	headings    []outline.Heading
	statsText   string
}

func (d *openDoc) title() string {
	base := filepath.Base(d.path)
	lower := strings.ToLower(base)
	switch {
	case strings.HasSuffix(lower, ".markdown"):
		return base[:len(base)-len(".markdown")]
	case strings.HasSuffix(lower, ".md"):
		return base[:len(base)-len(".md")]
	default:
		return base
	}
}

func (d *openDoc) closeEditors() {
	if d.primary != nil {
		d.primary.Editor.Close()
		d.primary = nil
	}
	if d.split != nil {
		d.split.Editor.Close()
		d.split = nil
	}
}

// openFile opens (or focuses) path in the target editor pane.
// If inSplit is true, path opens in the right split pane and focuses it;
// otherwise it opens in whichever pane is currently focused.
func (a *App) openFile(path string, inSplit bool) {
	clean := filepath.Clean(path)
	targetRight := (inSplit || (a.splitPath != "" && a.splitFocused)) && a.activePath != ""

	if existing := a.findOpenDoc(clean); existing != nil {
		if targetRight {
			a.setSplitDoc(existing)
		} else {
			a.activePath = clean
			a.splitFocused = false
			if existing.primary != nil {
				existing.primary.Focus()
			}
		}
		a.saveConfigSoon()
		a.invalidate()
		return
	}

	raw, err := folder.ReadMarkdown(clean)
	if err != nil {
		a.postNotice(locales.CouldntOpenPage()+": "+err.Error(), nil)
		return
	}
	marks := doc.NewInterner()
	snap, meta, err := markdown.LoadDocument(pageRoot, rand.Uint64(), marks, raw, folder.MarkdownOptions(clean))
	if err != nil {
		a.postNotice(locales.CouldntOpenPage()+": "+err.Error(), nil)
		return
	}
	eng := engine.New(snap, a.product.Program, engine.Options{
		Fault: func(err error) {
			log.Printf("violet editor %s: %v", clean, err)
		},
	})
	d := &openDoc{
		path:      clean,
		meta:      meta,
		engine:    eng,
		savedSnap: snap,
	}
	d.pictures = &page.Pictures{
		Read: func(media string) ([]byte, error) {
			abs, ok := folder.ResolveAsset(d.path, media)
			if !ok {
				return nil, os.ErrNotExist
			}
			return os.ReadFile(abs)
		},
		Wake: a.invalidate,
	}
	d.primary = a.newPageElement(d)
	a.refreshDocMeta(d)
	a.openDocs = append(a.openDocs, d)

	if targetRight {
		a.setSplitDoc(d)
	} else {
		a.activePath = clean
		a.splitFocused = false
		d.primary.Focus()
	}
	a.saveConfigSoon()
	a.invalidate()
}

func (a *App) setSplitDoc(d *openDoc) {
	if d == nil {
		return
	}
	if a.splitPath != "" && a.splitPath != d.path {
		if prev := a.findOpenDoc(a.splitPath); prev != nil && prev.split != nil {
			prev.split.Editor.Close()
			prev.split = nil
		}
	}
	a.splitPath = d.path
	a.ensureSplitElement(d)
	a.splitFocused = true
	if d.split != nil {
		d.split.Focus()
	}
}

func (a *App) ensureSplitElement(d *openDoc) {
	if d == nil || d.split != nil {
		return
	}
	d.split = a.newPageElement(d)
}

func (a *App) newPageElement(d *openDoc) *page.Element {
	a.nextView++
	ed := page.NewEditor(d.engine, a.nextView)
	ed.Changed = func(snap *doc.Snapshot) {
		a.onDocChanged(d, snap)
	}
	ed.Effect = func(fx policy.Effect) {
		switch fx.Kind {
		case policy.EffectBeep:
			mygo.Shell.Beep()
		case policy.EffectMedia:
			if ask, ok := fx.Data.(profile.PictureAsk); ok {
				a.handlePictureAsk(d, ed, ask)
			}
		case policy.EffectLearnWord:
			if ask, ok := fx.Data.(profile.LearnWord); ok {
				mygo.Spelling.Learn(ask.Word)
			}
		}
	}
	ed.Keep = func(incoming []page.Incoming, then func([]profile.Picture)) {
		a.keepPictures(d, incoming, then)
	}
	ed.Guesses = func(word string) []string {
		return mygo.Spelling.Guesses(word, 0, len(word))
	}
	ed.Predict = func(text string, at int, cb func(string)) {
		mygo.Spelling.Predict(text, at, cb)
	}
	el := page.NewElement(ed)
	el.Pictures = d.pictures
	el.OnScroll = func() bool { return true }
	ed.CancelReveal()
	return el
}

func (a *App) onDocChanged(d *openDoc, snap *doc.Snapshot) {
	d.dirty = snap != d.savedSnap
	d.dirtySince = time.Now()
	a.lastEditAt = time.Now()
	a.refreshDocMeta(d)
	a.scheduleAutosave()
	a.invalidate()
}

func (a *App) refreshDocMeta(d *openDoc) {
	if d == nil || d.engine == nil {
		return
	}
	snap := d.engine.Snapshot()
	if snap == d.outlineSnap {
		return
	}
	d.outlineSnap = snap
	d.headings = outline.Page(d.engine.Store(), snap.Root())
	counts := statistics.Page(d.engine.Store(), snap.Root())
	if counts.CJK > 0 {
		d.statsText = locales.StatWords(counts.Words) + " · " + locales.StatCharacters(counts.Characters)
	} else {
		d.statsText = locales.StatWords(counts.Words)
	}
}

func (a *App) scheduleAutosave() {
	if a.saveTimer != nil {
		a.saveTimer.Reset(350 * time.Millisecond)
		return
	}
	a.saveTimer = time.AfterFunc(350*time.Millisecond, func() {
		a.onUI(func() {
			a.saveAllDirty()
		})
	})
}

func (a *App) saveDoc(d *openDoc) error {
	if d == nil || d.engine == nil {
		return nil
	}
	snap := d.engine.Snapshot()
	if !d.dirty && snap == d.savedSnap {
		return nil
	}
	text := markdown.FormatDocument(snap.Root(), d.meta, nil)
	if err := folder.WriteMarkdownAtomic(d.path, text, &a.selfWrites); err != nil {
		return err
	}
	d.savedSnap = snap
	d.dirty = false
	a.invalidate()
	return nil
}

func (a *App) saveAllDirty() {
	for _, d := range a.openDocs {
		if d.dirty {
			if err := a.saveDoc(d); err != nil {
				log.Printf("autosave %s: %v", d.path, err)
			}
		}
	}
}

func (a *App) closeDoc(path string) {
	clean := filepath.Clean(path)
	idx := slices.IndexFunc(a.openDocs, func(d *openDoc) bool { return d.path == clean })
	if idx < 0 {
		return
	}
	d := a.openDocs[idx]
	_ = a.saveDoc(d)
	d.closeEditors()
	a.openDocs = slices.Delete(a.openDocs, idx, idx+1)
	if a.splitPath == clean {
		a.splitPath = ""
		a.splitFocused = false
	}
	if a.activePath == clean {
		if len(a.openDocs) == 0 {
			a.activePath = ""
		} else {
			next := min(idx, len(a.openDocs)-1)
			a.activePath = a.openDocs[next].path
			if a.openDocs[next].primary != nil {
				a.openDocs[next].primary.Focus()
			}
		}
	}
	a.saveConfigSoon()
	a.invalidate()
}

func (a *App) closeSplit() {
	if a.splitPath == "" {
		return
	}
	if d := a.findOpenDoc(a.splitPath); d != nil && d.split != nil {
		d.split.Editor.Close()
		d.split = nil
	}
	a.splitPath = ""
	a.splitFocused = false
	if d := a.activeDoc(); d != nil && d.primary != nil {
		d.primary.Focus()
	}
	a.invalidate()
}

func (a *App) toggleSplit() {
	if a.splitPath != "" {
		a.closeSplit()
		return
	}
	d := a.activeDoc()
	if d == nil {
		return
	}
	// Prefer opening another already-open tab on the right for side-by-side
	// reference; if only one tab is open, split the current document and focus
	// the right pane so clicking any file in the sidebar loads it there.
	target := d
	for i := len(a.openDocs) - 1; i >= 0; i-- {
		if a.openDocs[i].path != d.path {
			target = a.openDocs[i]
			break
		}
	}
	a.setSplitDoc(target)
	a.invalidate()
}

func (a *App) activeDoc() *openDoc {
	return a.findOpenDoc(a.activePath)
}

func (a *App) focusedDoc() *openDoc {
	if a.splitPath != "" && a.splitFocused {
		if sd := a.findOpenDoc(a.splitPath); sd != nil {
			return sd
		}
	}
	return a.activeDoc()
}

func (a *App) findOpenDoc(path string) *openDoc {
	clean := filepath.Clean(path)
	for _, d := range a.openDocs {
		if d.path == clean {
			return d
		}
	}
	return nil
}

func (a *App) activeEditor() *page.Element {
	if a.splitPath != "" && a.splitFocused {
		if sd := a.findOpenDoc(a.splitPath); sd != nil && sd.split != nil {
			return sd.split
		}
	}
	d := a.activeDoc()
	if d == nil {
		return nil
	}
	return d.primary
}

func (a *App) reloadExternalFile(path string) {
	d := a.findOpenDoc(path)
	if d == nil || d.dirty {
		return
	}
	data, err := os.ReadFile(d.path)
	if err != nil {
		return
	}
	if a.selfWrites.MatchesDisk(d.path, data) {
		return
	}
	snap, meta, err := markdown.LoadDocument(pageRoot, rand.Uint64(), doc.NewInterner(), string(data), folder.MarkdownOptions(d.path))
	if err != nil {
		return
	}
	wasSplit := d.split != nil
	d.closeEditors()
	d.meta = meta
	d.savedSnap = snap
	d.engine = engine.New(snap, a.product.Program, engine.Options{})
	d.primary = a.newPageElement(d)
	if wasSplit {
		d.split = a.newPageElement(d)
	}
	a.refreshDocMeta(d)
	a.invalidate()
}

func (a *App) keepPictures(d *openDoc, incoming []page.Incoming, then func([]profile.Picture)) {
	mdPath := d.path
	go func() {
		kept := make([]profile.Picture, len(incoming))
		var failed error
		for i, in := range incoming {
			data := in.Data
			if data == nil {
				read, err := os.ReadFile(in.Path)
				if err != nil {
					failed = err
					continue
				}
				data = read
			}
			pic, err := folder.SaveAsset(mdPath, data, in.Name)
			if err != nil {
				failed = err
				continue
			}
			kept[i] = pic
		}
		a.onUI(func() {
			then(kept)
			if failed != nil {
				a.postNotice(locales.CouldntAddPicture()+": "+failed.Error(), nil)
			}
		})
	}()
}

func (a *App) handlePictureAsk(d *openDoc, ed *page.Editor, ask profile.PictureAsk) {
	switch ask.Use {
	case profile.PictureInsert:
		a.pickPictures(locales.InsertPicture(), true, func(pics []page.Incoming) {
			ed.PlacePictures(pics, nil)
		})
	case profile.PictureReplace:
		a.pickPictures(locales.ReplacePicture(), false, func(pics []page.Incoming) {
			a.keepPictures(d, pics, func(kept []profile.Picture) {
				if len(kept) > 0 && kept[0].Media != "" {
					ed.Do(profile.ReplacePicture{ID: ask.Figure, Picture: kept[0]}, time.Now())
				}
			})
		})
	case profile.PictureCopy:
		if abs, ok := folder.ResolveAsset(d.path, ask.Media); ok {
			go func() {
				if data, err := os.ReadFile(abs); err == nil {
					_ = mygo.Clipboard.WriteImage(data)
				}
			}()
		}
	case profile.PicturePreview:
		if abs, ok := folder.ResolveAsset(d.path, ask.Media); ok {
			_ = mygo.Shell.PreviewItem(abs)
		}
	case profile.PictureSave:
		if abs, ok := folder.ResolveAsset(d.path, ask.Media); ok {
			win := a.mainWindow
			go func() {
				dst, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
					Parent:      win,
					DefaultPath: filepath.Base(abs),
				})
				if err != nil || dst == "" {
					return
				}
				if data, err := os.ReadFile(abs); err == nil {
					_ = os.WriteFile(dst, data, 0o644)
				}
			}()
		}
	}
}

func (a *App) pickPictures(title string, multiple bool, done func([]page.Incoming)) {
	win := a.mainWindow
	exts := storage.MediaExtensions()
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:   win,
			Title:    title,
			Multiple: multiple,
			Filters:  []mygo.FileFilter{{Name: locales.Pictures(), Extensions: exts}},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		pics := make([]page.Incoming, 0, len(paths))
		for _, p := range paths {
			if storage.AcceptsMediaFile(p) {
				pics = append(pics, page.Incoming{Path: p, Name: filepath.Base(p)})
			}
		}
		if len(pics) > 0 {
			a.onUI(func() { done(pics) })
		}
	}()
}

// runFind dispatches an in-file find query on the active editor.
func (a *App) runFind(query string) {
	el := a.activeEditor()
	if el == nil {
		return
	}
	el.Editor.Do(find.Seek{Query: query}, time.Now())
	a.invalidate()
}

func (a *App) stepFind(forward bool) {
	el := a.activeEditor()
	if el == nil {
		return
	}
	dir := vocab.Forward
	if !forward {
		dir = vocab.Backward
	}
	el.Editor.Do(find.Step{Dir: dir}, time.Now())
	a.invalidate()
}

func (a *App) findMatchCounts() (cur, total int) {
	el := a.activeEditor()
	if el == nil {
		return 0, 0
	}
	ed := el.Editor
	view, ok := ed.Engine.View(ed.View)
	if !ok {
		return 0, 0
	}
	snap := ed.Engine.Snapshot()
	all := find.Matches(ed.Engine.Program(), ed.Engine.Store(), snap, &view)
	total = len(all)
	if view.Selection.Kind != doc.SelectText {
		return 0, total
	}
	from, to := view.Selection.Ordered(snap)
	for i, m := range all {
		if from.Ref() == m.Slot && to.Ref() == m.Slot && from.Offset == m.From && to.Offset == m.To {
			cur = i + 1
			break
		}
	}
	return cur, total
}
