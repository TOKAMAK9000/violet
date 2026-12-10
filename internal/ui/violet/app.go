// Package violet implements Violet's native macOS/cross-platform window shell:
// a traditional folder-based Markdown workspace preserving Incipit's exact
// editing experience (internal/editor + internal/ui/page), Cosmofi theme tokens,
// and spring motion language.
package violet

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/TOKAMAK9000/violet/assets"

	"github.com/TOKAMAK9000/violet/internal/app/folder"
	"github.com/TOKAMAK9000/violet/internal/app/fonts"
	appsettings "github.com/TOKAMAK9000/violet/internal/app/settings"
	"github.com/TOKAMAK9000/violet/internal/app/storage"
	"github.com/TOKAMAK9000/violet/internal/app/themes"
	"github.com/TOKAMAK9000/violet/internal/editor/policies/spelling"
	"github.com/TOKAMAK9000/violet/internal/ui/components"
	"github.com/TOKAMAK9000/violet/internal/ui/motion"
	"github.com/TOKAMAK9000/violet/internal/ui/settings"
	"github.com/TOKAMAK9000/violet/internal/ui/theme"
	"github.com/TOKAMAK9000/violet/locales"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
)

type noticeAction struct {
	label string
	run   func()
}

type noticeItem struct {
	id     uint64
	text   string
	action *noticeAction
	until  time.Time
}

// App owns Violet's main window, folder workspace, open Markdown documents,
// theme/font/settings state, and wallpaper renderer.
type App struct {
	userDataDir string
	cfg         folder.AppConfig
	product     appsettings.State
	settingsUI  settings.State
	themes      *themes.Store
	themeList   []themes.Entry
	themeIssues []themes.LoadIssue
	fontStore   *fonts.Store
	keptFonts   map[string]bool
	sysFonts    []ui.FontFamily

	colors     theme.Transition
	systemDark bool
	running    bool
	closing    atomic.Bool
	mainWindow *mygo.Window

	// Workspace folder state.
	rootPath   string
	tree       *folder.Entry
	expanded   map[string]bool
	watcher    *folder.Watcher
	selfWrites folder.SelfWrites

	// Open documents & panes.
	openDocs     []*openDoc
	activePath   string
	splitPath    string
	splitFocused bool
	nextView     uint64
	saveTimer  *time.Timer
	cfgTimer   *time.Timer

	// Sidebar & chrome motion state.
	sidebarOpen    bool
	sidebarWidth   float32
	sidebarSpring  motion.Spring
	sidebarInited  bool
	resizingEdge   bool
	resizeStartW   float32
	folderMenuOpen bool
	filterOpen     bool
	filterQuery    string
	filterFocusReq bool
	renamingPath   string
	renameValue    string
	renameFocusReq bool

	// Editor chrome & overlays.
	lastEditAt    time.Time
	chromeOpacity float32
	dockOpen      string
	dockSettle    components.ToolSettle
	findOpen      bool
	findQuery     string
	findFocusReq  bool

	quickOpen     bool
	quickQuery    string
	quickIdx      int
	quickFocusReq bool

	settingsOpen bool
	settingsTab  appsettings.Category

	// Wallpaper background image.
	wallpaper wallpaperState

	// Toasts & Undo.
	notices  []noticeItem
	nextNote uint64
}

var violetBrandBitmap = sync.OnceValue(func() *ui.Bitmap {
	bmp, _ := ui.DecodeBitmap(assets.IconPNG)
	return bmp
})

// MustRun launches Violet and exits with code 1 on fatal startup error.
func MustRun() {
	if err := Run(); err != nil {
		log.Fatalf("violet: %v", err)
	}
}

// Run initializes Violet and starts the native event loop.
func Run() error {
	if os.Getenv(storage.HomeVariable) == "" && !mygo.App.RequestSingleInstanceLock() {
		return nil
	}
	useSystemSpelling()
	configureFolders(runtime.GOOS)

	userData, _ := mygo.App.Path(mygo.PathUserData)
	logsDir, _ := mygo.App.Path(mygo.PathLogs)
	if logsDir == "" && userData != "" {
		logsDir = filepath.Join(userData, "Logs")
	}
	if p := openLog(logsDir); p != "" {
		log.Printf("Violet %s started, logging to %s", mygo.App.Version(), p)
	}

	app, err := newApp(userData)
	if err != nil {
		return err
	}

	closeOnce := func() {
		app.closing.Store(true)
		app.closeAll()
	}
	defer closeOnce()

	mygo.App.OnBeforeQuit(func(e *mygo.QuitEvent) {
		app.saveAllDirty()
		app.persistConfigNow()
	})
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) { closeOnce() })

	mygo.App.WhenReady(func() {
		app.start()
	})
	return mygo.App.Run()
}

func newApp(userData string) (*App, error) {
	cfg, err := folder.LoadConfig(userData)
	if err != nil {
		log.Printf("loading violet.json: %v", err)
		cfg = folder.DefaultConfig()
	}
	prod := appsettings.DefaultState()
	if len(cfg.SettingsJSON) > 0 {
		_ = prod.Decode(cfg.SettingsJSON)
	}

	app := &App{
		userDataDir:  userData,
		cfg:          cfg,
		product:      prod,
		expanded:     map[string]bool{},
		keptFonts:    map[string]bool{},
		sidebarOpen:  cfg.SidebarOpen,
		sidebarWidth: cfg.SidebarWidth,
		settingsTab:  appsettings.Appearance,
	}
	if app.sidebarWidth < folder.MinSidebarWidth {
		app.sidebarWidth = folder.DefaultSidebarWidth
	}

	// Themes.
	var themesDir string
	if userData != "" {
		themesDir = filepath.Join(userData, "themes")
	}
	app.themes = &themes.Store{Dir: themesDir}
	app.themeList, app.themeIssues = app.themes.LoadAll()

	// Fonts.
	if dir, err := fonts.Dir(userData); err == nil && dir != "" {
		app.fontStore = fonts.NewStore(dir)
		for _, f := range fonts.Catalog {
			if app.fontStore.Installed(f) {
				if data, rErr := app.fontStore.Read(f); rErr == nil {
					for _, b := range data {
						_ = ui.RegisterFont(b, f.Family)
					}
					app.keptFonts[f.ID] = true
				}
			}
		}
	}

	app.initSettingsUI()
	app.wallpaper.setPath(cfg.Background.Path, app.invalidate)
	app.colors.Jump(app.themeSettings().Semantic())

	// Open initial folder: CLI arg > VIOLET_HOME > last opened folder.
	initialDir := ""
	if len(os.Args) > 1 {
		if info, err := os.Stat(os.Args[1]); err == nil && info.IsDir() {
			initialDir = os.Args[1]
		}
	}
	if initialDir == "" {
		if env := os.Getenv(storage.HomeVariable); env != "" {
			if info, err := os.Stat(env); err == nil && info.IsDir() {
				initialDir = env
			}
		}
	}
	if initialDir == "" && cfg.LastFolder != "" {
		if info, err := os.Stat(cfg.LastFolder); err == nil && info.IsDir() {
			initialDir = cfg.LastFolder
		}
	}
	if initialDir != "" {
		app.openFolder(initialDir)
	}
	return app, nil
}

func (a *App) start() {
	a.running = true
	a.settingsUI.Languages = mygo.App.Languages()
	a.settingsUI.Language = mygo.App.ChosenLocale()
	a.systemDark = mygo.Theme.IsDark()
	mygo.Theme.SetSource(themeSource(a.product.Appearance.Appearance))
	a.colors.Jump(a.themeSettings().Semantic())

	mygo.Theme.OnUpdated(func() {
		a.systemDark = mygo.Theme.IsDark()
		if a.product.Presentation.Motion {
			a.colors.Retarget(a.themeSettings().Semantic(), time.Now())
		} else {
			a.colors.Jump(a.themeSettings().Semantic())
		}
		a.syncWindowBG()
		a.invalidate()
	})
	mygo.App.OnLocaleChanged(func(string) {
		a.settingsUI.Language = mygo.App.ChosenLocale()
		mygo.App.SetMenu(a.buildMenu())
		a.invalidate()
	})
	mygo.App.OnSecondInstance(func([]string, string) {
		a.showMain()
	})
	if runtime.GOOS == "darwin" {
		mygo.App.OnWindowAllClosed(func() {})
		mygo.App.OnActivate(func(hasVisible bool) {
			if !hasVisible {
				a.showMain()
			}
		})
	}
	mygo.App.SetMenu(a.buildMenu())
	a.showMain()
}

func (a *App) showMain() {
	if a.mainWindow != nil && !a.mainWindow.IsDestroyed() {
		a.mainWindow.Restore()
		a.mainWindow.Focus()
		return
	}
	sem := a.themeSettings().Semantic()
	win := mygo.NewWindow(mygo.WindowOptions{
		Title:                "Violet",
		Width:                1240,
		Height:               820,
		MinWidth:             720,
		MinHeight:            500,
		TitleBarStyle:        mygo.TitleBarHidden,
		TrafficLightPosition: &mygo.Point{X: 16, Y: 14},
		StateKey:             "violet.main",
		BackgroundColor:      toMygoColor(sem.Surface.Page),
		Content:              ui.View(a.view),
	})
	win.OnClosed(func() {
		if a.mainWindow == win {
			a.mainWindow = nil
		}
	})
	a.mainWindow = win
}

func (a *App) closeAll() {
	if a.saveTimer != nil {
		a.saveTimer.Stop()
	}
	if a.cfgTimer != nil {
		a.cfgTimer.Stop()
	}
	a.saveAllDirty()
	if a.watcher != nil {
		_ = a.watcher.Close()
		a.watcher = nil
	}
	for _, d := range a.openDocs {
		d.closeEditors()
	}
	a.persistConfigNow()
}

func (a *App) invalidate() {
	if a.closing.Load() {
		return
	}
	if a.mainWindow != nil && !a.mainWindow.IsDestroyed() {
		a.mainWindow.Invalidate()
	}
}

func (a *App) onUI(fn func()) {
	if a.closing.Load() {
		return
	}
	if !a.running {
		fn()
		return
	}
	mygo.RunOnMain(func() {
		if !a.closing.Load() {
			fn()
		}
	})
}

func (a *App) syncWindowBG() {
	if a.mainWindow != nil && !a.mainWindow.IsDestroyed() {
		a.mainWindow.SetBackgroundColor(toMygoColor(a.themeSettings().Semantic().Surface.Page))
	}
}

// openFolder switches Violet's workspace root to dir, scans its tree, restores
// previously open files for that folder, and starts watching external edits.
func (a *App) openFolder(dir string) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return
	}
	a.saveAllDirty()
	if a.watcher != nil {
		_ = a.watcher.Close()
		a.watcher = nil
	}
	for _, d := range a.openDocs {
		d.closeEditors()
	}
	a.openDocs = nil
	a.activePath = ""
	a.splitPath = ""
	a.splitFocused = false
	a.rootPath = abs
	a.expanded = map[string]bool{}
	a.filterOpen = false
	a.filterQuery = ""
	a.renamingPath = ""
	a.folderMenuOpen = false

	a.rescanTree()
	a.cfg.RememberFolder(abs)

	// Restore previous session for this folder.
	if sess, ok := a.cfg.Sessions[abs]; ok {
		for _, exp := range sess.Expanded {
			a.expanded[exp] = true
		}
		for _, f := range sess.OpenFiles {
			if _, err := os.Stat(f); err == nil {
				a.openFile(f, false)
			}
		}
		if sess.ActiveFile != "" && a.findOpenDoc(sess.ActiveFile) != nil {
			a.activePath = sess.ActiveFile
		}
	}
	// If nothing restored, auto-open the first file in the workspace so the user
	// lands directly in prose instead of a blank screen.
	if len(a.openDocs) == 0 && a.tree != nil {
		if files := folder.CollectFiles(a.tree); len(files) > 0 {
			a.openFile(files[0].Path, false)
		}
	}

	w, err := folder.Watch(abs, folder.WatchCallbacks{
		OnTreeChanged: func() {
			a.onUI(func() {
				a.rescanTree()
				a.invalidate()
			})
		},
		OnFileChanged: func(p string) {
			a.onUI(func() {
				a.reloadExternalFile(p)
			})
		},
	})
	if err == nil {
		a.watcher = w
	}
	a.saveConfigSoon()
	a.invalidate()
}

func (a *App) rescanTree() {
	if a.rootPath == "" {
		a.tree = nil
		return
	}
	tree, err := folder.Scan(a.rootPath)
	if err != nil {
		log.Printf("scan %s: %v", a.rootPath, err)
		return
	}
	a.tree = tree
}

func (a *App) pickFolder() {
	win := a.mainWindow
	defaultDir := a.rootPath
	if defaultDir == "" {
		defaultDir, _ = mygo.App.Path(mygo.PathDocuments)
	}
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:            win,
			Title:             locales.VioletOpenFolder(),
			DefaultPath:       defaultDir,
			Directory:         true,
			CreateDirectories: true,
		})
		if err != nil || len(paths) == 0 {
			return
		}
		a.onUI(func() {
			a.openFolder(paths[0])
		})
	}()
}

func (a *App) pickWallpaper() {
	win := a.mainWindow
	exts := storage.MediaExtensions()
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:  win,
			Title:   locales.VioletWallpaper(),
			Filters: []mygo.FileFilter{{Name: locales.Pictures(), Extensions: exts}},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		a.onUI(func() {
			a.setWallpaper(paths[0])
		})
	}()
}

func (a *App) setWallpaper(path string) {
	a.cfg.Background.Path = path
	a.wallpaper.setPath(path, a.invalidate)
	a.saveConfigSoon()
	a.invalidate()
}

func (a *App) setWallpaperOpacity(opacity float32) {
	opacity = max(0.05, min(opacity, 0.85))
	a.cfg.Background.Opacity = opacity
	a.saveConfigSoon()
	a.invalidate()
}

func (a *App) createFileIn(dir string) {
	if dir == "" {
		dir = a.rootPath
	}
	if dir == "" {
		a.pickFolder()
		return
	}
	p, err := folder.CreateFile(dir, "")
	if err != nil {
		a.postNotice(err.Error(), nil)
		return
	}
	if dir != a.rootPath {
		a.expanded[dir] = true
	}
	a.rescanTree()
	a.openFile(p, false)
	a.startRename(p)
}

func (a *App) createFolderIn(dir string) {
	if dir == "" {
		dir = a.rootPath
	}
	if dir == "" {
		a.pickFolder()
		return
	}
	p, err := folder.CreateFolder(dir, "")
	if err != nil {
		a.postNotice(err.Error(), nil)
		return
	}
	if dir != a.rootPath {
		a.expanded[dir] = true
	}
	a.expanded[p] = true
	a.rescanTree()
	a.startRename(p)
}

func (a *App) startRename(path string) {
	clean := filepath.Clean(path)
	a.renamingPath = clean
	info, err := os.Stat(clean)
	if err == nil && !info.IsDir() && folder.IsMarkdownFile(clean) {
		a.renameValue = strings.TrimSuffix(filepath.Base(clean), filepath.Ext(clean))
	} else {
		a.renameValue = filepath.Base(clean)
	}
	a.renameFocusReq = true
	a.invalidate()
}

func (a *App) commitRename() {
	oldPath := a.renamingPath
	newName := strings.TrimSpace(a.renameValue)
	a.renamingPath = ""
	a.renameValue = ""
	if oldPath == "" || newName == "" {
		a.invalidate()
		return
	}
	if d := a.findOpenDoc(oldPath); d != nil {
		_ = a.saveDoc(d)
	}
	newPath, err := folder.Rename(oldPath, newName, &a.selfWrites)
	if err != nil {
		a.postNotice(err.Error(), nil)
		a.invalidate()
		return
	}
	a.remapOpenPaths(oldPath, newPath)
	a.rescanTree()
	a.saveConfigSoon()
	a.invalidate()
}

func (a *App) moveEntry(srcPath, dstDir string) {
	if d := a.findOpenDoc(srcPath); d != nil {
		_ = a.saveDoc(d)
	}
	newPath, err := folder.Move(srcPath, dstDir)
	if err != nil {
		a.postNotice(err.Error(), nil)
		return
	}
	a.expanded[dstDir] = true
	a.remapOpenPaths(srcPath, newPath)
	a.rescanTree()
	a.saveConfigSoon()
	a.invalidate()
}

func (a *App) trashEntry(path string) {
	clean := filepath.Clean(path)
	wasOpen := a.findOpenDoc(clean) != nil
	if wasOpen {
		a.closeDoc(clean)
	}
	fallbackTrash := ""
	if a.userDataDir != "" {
		fallbackTrash = filepath.Join(a.userDataDir, "Trash")
	}
	undo, err := folder.Trash(clean, fallbackTrash)
	if err != nil {
		a.postNotice(err.Error(), nil)
		return
	}
	a.rescanTree()
	a.postNotice(locales.VioletMovedToTrash(filepath.Base(clean)), &noticeAction{
		label: locales.Undo(),
		run: func() {
			if rErr := folder.RestoreTrash(undo); rErr != nil {
				a.postNotice(rErr.Error(), nil)
				return
			}
			a.rescanTree()
			if wasOpen && !undo.IsDir {
				a.openFile(undo.Original, false)
			}
			a.invalidate()
		},
	})
	a.invalidate()
}

func (a *App) remapOpenPaths(oldPath, newPath string) {
	oldClean := filepath.Clean(oldPath)
	newClean := filepath.Clean(newPath)
	prefix := oldClean + string(filepath.Separator)
	rewrite := func(p string) string {
		if p == oldClean {
			return newClean
		}
		if strings.HasPrefix(p, prefix) {
			return filepath.Join(newClean, strings.TrimPrefix(p, prefix))
		}
		return p
	}
	for _, d := range a.openDocs {
		d.path = rewrite(d.path)
	}
	if a.activePath != "" {
		a.activePath = rewrite(a.activePath)
	}
	if a.splitPath != "" {
		a.splitPath = rewrite(a.splitPath)
	}
	nextExp := map[string]bool{}
	for k, v := range a.expanded {
		nextExp[rewrite(k)] = v
	}
	a.expanded = nextExp
}

func (a *App) postNotice(text string, action *noticeAction) {
	a.nextNote++
	a.notices = append(a.notices, noticeItem{
		id:     a.nextNote,
		text:   text,
		action: action,
		until:  time.Now().Add(6 * time.Second),
	})
	if len(a.notices) > 3 {
		a.notices = a.notices[len(a.notices)-3:]
	}
	a.invalidate()
}

func (a *App) dismissNotice(id uint64) {
	a.notices = slices.DeleteFunc(a.notices, func(n noticeItem) bool { return n.id == id })
	a.invalidate()
}

func (a *App) saveConfigSoon() {
	if a.cfgTimer != nil {
		a.cfgTimer.Reset(400 * time.Millisecond)
		return
	}
	a.cfgTimer = time.AfterFunc(400*time.Millisecond, func() {
		a.onUI(a.persistConfigNow)
	})
}

func (a *App) persistConfigNow() {
	a.cfg.SidebarOpen = a.sidebarOpen
	a.cfg.SidebarWidth = a.sidebarWidth
	if a.rootPath != "" {
		openFiles := make([]string, 0, len(a.openDocs))
		for _, d := range a.openDocs {
			openFiles = append(openFiles, d.path)
		}
		var exp []string
		for k, v := range a.expanded {
			if v {
				exp = append(exp, k)
			}
		}
		if a.cfg.Sessions == nil {
			a.cfg.Sessions = map[string]folder.FolderSession{}
		}
		a.cfg.Sessions[a.rootPath] = folder.FolderSession{
			OpenFiles:  openFiles,
			ActiveFile: a.activePath,
			Expanded:   exp,
		}
	}
	if encoded, err := a.product.Encode(); err == nil {
		a.cfg.SettingsJSON = encoded
	}
	_ = folder.SaveConfig(a.userDataDir, a.cfg)
}

func (a *App) themeSettings() theme.Settings {
	v := a.product.Appearance
	dark := v.Appearance.Resolved(a.systemDark) != appsettings.Daybreak
	palette := themes.Resolve(a.themeList, v.ResolvedThemeID(a.systemDark), dark).Palette
	s := theme.Settings{
		UIFontSize:    v.UIFontSize,
		ProseFontSize: v.ProseFontSize,
		LineSpacing:   v.LineSpacing,
		ProseFamily:   a.proseFontFamily(),
		DrawnMenus:    v.DrawnMenus,
	}
	return s.WithPalette(palette)
}

func (a *App) proseFontFamily() string {
	v := a.product.Appearance
	if v.ProseFont != "" {
		return v.ProseFont
	}
	return ""
}

func (a *App) animate(c *ui.Context) bool {
	return components.MotionEnabled(c, a.product.Presentation.Motion)
}

func (a *App) view(c *ui.Context) {
	now := c.Now()
	semantic, moving := a.colors.At(a.themeSettings(), now)
	if moving {
		if inv := c.Services().Invalidate; inv != nil {
			inv()
		}
	}
	a.pruneNotices(now)
	components.Menus(c, semantic, a.product.Appearance.DrawnMenus)
	a.handleShortcuts(c)

	scale := a.product.Appearance.UIFontSize
	if scale <= 0 {
		scale = theme.DefaultUIFontSize
	}
	c.SetTheme(a.themeSettings().MyGoThemeFor(semantic))

	root := ui.Box(c).Key("violet-root").Fill().
		Font(theme.UIFontFamily).FontSize(scale).
		Background(semantic.Surface.Page)

	// Accept external folder or Markdown file drag-and-drop onto the window.
	dropOpts := transfer.DropOptions{Formats: []transfer.Format{transfer.FileList}}
	if drop, ok := ui.DropData(root, dropOpts); ok {
		if files, err := drop.Data.Files(); err == nil {
			for _, p := range files {
				if info, err := os.Stat(p); err == nil {
					if info.IsDir() {
						a.openFolder(p)
						break
					}
					if folder.IsMarkdownFile(p) {
						if a.rootPath == "" {
							a.openFolder(filepath.Dir(p))
						}
						a.openFile(p, false)
					}
				}
			}
		}
	}

	root.Children(func() {
		ui.Row(c).Fill().MinWidth(0).Children(func() {
			a.sidebarView(c, semantic, now)
			a.editorCanvasView(c, semantic, now)
		})
		if a.quickOpen {
			a.quickOpenOverlay(c, semantic)
		}
		if a.settingsOpen {
			a.settingsOverlay(c, semantic)
		}
		a.noticesView(c, semantic)
	})
}

func (a *App) pruneNotices(now time.Time) {
	n := len(a.notices)
	a.notices = slices.DeleteFunc(a.notices, func(it noticeItem) bool {
		return now.After(it.until)
	})
	if len(a.notices) != n {
		a.invalidate()
	}
}

func themeSource(choice appsettings.ThemeChoice) mygo.ThemeSource {
	switch choice {
	case appsettings.Starfield:
		return mygo.ThemeDark
	case appsettings.Daybreak:
		return mygo.ThemeLight
	default:
		return mygo.ThemeSystem
	}
}

func toMygoColor(c ui.Color) string {
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
}

func configureFolders(goos string) {
	if goos != "linux" {
		return
	}
	name := storage.FolderName(goos)
	if dir, err := os.UserConfigDir(); err == nil {
		data := filepath.Join(dir, name)
		_ = os.MkdirAll(data, 0o755)
		mygo.App.SetPath(mygo.PathUserData, data)
		mygo.App.SetPath(mygo.PathLogs, filepath.Join(data, "logs"))
	}
	if dir, err := os.UserCacheDir(); err == nil {
		mygo.App.SetPath(mygo.PathCache, filepath.Join(dir, name))
	}
}

func openLog(dir string) string {
	if dir == "" {
		return ""
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return ""
	}
	path := filepath.Join(dir, "violet.log")
	if info, err := os.Stat(path); err == nil && info.Size() > (1<<20) {
		_ = os.Rename(path, filepath.Join(dir, "violet.previous.log"))
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return ""
	}
	log.SetOutput(io.MultiWriter(os.Stderr, f))
	return path
}

type systemSpelling struct{}

func (systemSpelling) Check(text string, grammar bool) []spelling.Issue {
	found := mygo.Spelling.Check(text, grammar)
	out := make([]spelling.Issue, len(found))
	for i, is := range found {
		out[i] = spelling.Issue{From: is.From, To: is.To, Grammar: is.Grammar}
	}
	return out
}

func (systemSpelling) Correction(text string, from, to int) string {
	return mygo.Spelling.Correction(text, from, to)
}

func useSystemSpelling() {
	if mygo.Spelling.Available() {
		spelling.Use(systemSpelling{})
	}
}
