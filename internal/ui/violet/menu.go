package violet

import (
	"github.com/TOKAMAK9000/violet/locales"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func (a *App) menuClick(fn func()) func(*mygo.MenuItem, *mygo.Window) {
	return func(*mygo.MenuItem, *mygo.Window) {
		a.onUI(fn)
	}
}

func (a *App) buildMenu() *mygo.Menu {
	return mygo.NewMenu([]*mygo.MenuItem{
		{
			Role: mygo.RoleAppMenu,
			Submenu: []*mygo.MenuItem{
				{Role: mygo.RoleAbout},
				mygo.Separator(),
				{
					Label:       locales.Settings() + "…",
					Accelerator: "CmdOrCtrl+,",
					Click:       a.menuClick(func() { a.settingsOpen = !a.settingsOpen; a.invalidate() }),
				},
				mygo.Separator(),
				{Role: mygo.RoleServices},
				mygo.Separator(),
				{Role: mygo.RoleHide},
				{Role: mygo.RoleHideOthers},
				{Role: mygo.RoleUnhide},
				mygo.Separator(),
				{Role: mygo.RoleQuit},
			},
		},
		{
			Label: locales.MenuFile(),
			Submenu: []*mygo.MenuItem{
				{
					Label:       locales.VioletOpenFolder() + "…",
					Accelerator: "CmdOrCtrl+O",
					Click:       a.menuClick(a.pickFolder),
				},
				mygo.Separator(),
				{
					Label:       locales.VioletNewFile(),
					Accelerator: "CmdOrCtrl+N",
					Click:       a.menuClick(func() { a.createFileIn(a.rootPath) }),
				},
				{
					Label:       locales.VioletNewFolder(),
					Accelerator: "CmdOrCtrl+Shift+N",
					Click:       a.menuClick(func() { a.createFolderIn(a.rootPath) }),
				},
				mygo.Separator(),
				{
					Label:       locales.VioletQuickOpen() + "…",
					Accelerator: "CmdOrCtrl+P",
					Click:       a.menuClick(a.openQuickOpen),
				},
				mygo.Separator(),
				{
					Label:       locales.VioletSave(),
					Accelerator: "CmdOrCtrl+S",
					Click:       a.menuClick(a.saveAllDirty),
				},
				{
					Label:       locales.VioletExportPDF() + "…",
					Accelerator: "CmdOrCtrl+Shift+E",
					Click:       a.menuClick(a.exportActivePDF),
				},
				mygo.Separator(),
				{
					Label:       locales.Close(),
					Accelerator: "CmdOrCtrl+W",
					Click: a.menuClick(func() {
						if a.activePath != "" {
							a.closeDoc(a.activePath)
						}
					}),
				},
				{Role: mygo.RoleClose, Label: locales.CommandCloseWindow()},
			},
		},
		{
			Label: locales.MenuEdit(),
			Submenu: []*mygo.MenuItem{
				{Role: mygo.RoleUndo},
				{Role: mygo.RoleRedo},
				mygo.Separator(),
				{Role: mygo.RoleCut},
				{Role: mygo.RoleCopy},
				{Role: mygo.RolePaste},
				{Role: mygo.RolePasteAndMatchStyle},
				{Role: mygo.RoleDelete},
				{Role: mygo.RoleSelectAll},
				mygo.Separator(),
				{
					Label:       locales.FindInSheet() + "…",
					Accelerator: "CmdOrCtrl+F",
					Click:       a.menuClick(a.openFindBar),
				},
				{
					Label:       locales.VioletFilterFiles(),
					Accelerator: "CmdOrCtrl+Shift+F",
					Click:       a.menuClick(a.openSidebarFilter),
				},
			},
		},
		{
			Label: locales.MenuView(),
			Submenu: []*mygo.MenuItem{
				{
					Label:       locales.VioletToggleSidebar(),
					Accelerator: "CmdOrCtrl+\\",
					Click:       a.menuClick(a.toggleSidebar),
				},
				{
					Label:       locales.VioletSplitPane(),
					Accelerator: "CmdOrCtrl+D",
					Click:       a.menuClick(a.toggleSplit),
				},
				mygo.Separator(),
				{
					Label:       locales.VioletWallpaper() + "…",
					Accelerator: "CmdOrCtrl+Shift+B",
					Click:       a.menuClick(a.pickWallpaper),
				},
				mygo.Separator(),
				{Role: mygo.RoleToggleFullScreen},
			},
		},
		{Role: mygo.RoleWindowMenu},
	})
}

func (a *App) primaryMod() ui.Modifiers {
	return ui.Cmd
}

func (a *App) handleShortcuts(c *ui.Context) {
	mod := a.primaryMod()
	if c.Shortcut(mod, ui.KeyBackslash) {
		a.toggleSidebar()
	}
	if c.Shortcut(mod, ui.KeyP) {
		a.openQuickOpen()
	}
	if c.Shortcut(mod, ui.KeyO) {
		a.pickFolder()
	}
	if c.Shortcut(mod, ui.KeyN) {
		a.createFileIn(a.rootPath)
	}
	if c.Shortcut(mod|ui.Shift, ui.KeyN) {
		a.createFolderIn(a.rootPath)
	}
	if c.Shortcut(mod, ui.KeyS) {
		a.saveAllDirty()
	}
	if c.Shortcut(mod, ui.KeyF) {
		a.openFindBar()
	}
	if c.Shortcut(mod|ui.Shift, ui.KeyF) {
		a.openSidebarFilter()
	}
	if c.Shortcut(mod, ui.KeyD) {
		a.toggleSplit()
	}
	if c.Shortcut(mod, ui.KeyComma) {
		a.settingsOpen = !a.settingsOpen
		a.invalidate()
	}
	if c.Shortcut(mod, ui.KeyW) && a.activePath != "" {
		a.closeDoc(a.activePath)
	}
	if c.Shortcut(0, ui.KeyEscape) {
		switch {
		case a.quickOpen:
			a.quickOpen = false
			a.invalidate()
		case a.settingsOpen:
			a.settingsOpen = false
			a.invalidate()
		case a.folderMenuOpen:
			a.folderMenuOpen = false
			a.invalidate()
		case a.renamingPath != "":
			a.renamingPath = ""
			a.invalidate()
		case a.findOpen:
			a.closeFindBar()
		}
	}
}

func (a *App) toggleSidebar() {
	a.sidebarOpen = !a.sidebarOpen
	a.saveConfigSoon()
	a.invalidate()
}

func (a *App) openQuickOpen() {
	a.quickOpen = true
	a.quickQuery = ""
	a.quickIdx = 0
	a.quickFocusReq = true
	a.invalidate()
}

func (a *App) openFindBar() {
	if a.activeDoc() == nil {
		return
	}
	a.findOpen = true
	a.findFocusReq = true
	a.invalidate()
}

func (a *App) closeFindBar() {
	a.findOpen = false
	a.findQuery = ""
	a.runFind("")
	if el := a.activeEditor(); el != nil {
		el.Focus()
	}
	a.invalidate()
}

func (a *App) openSidebarFilter() {
	a.sidebarOpen = true
	a.filterOpen = true
	a.filterFocusReq = true
	a.invalidate()
}
