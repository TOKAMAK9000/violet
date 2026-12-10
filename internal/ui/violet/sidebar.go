package violet

import (
	"path/filepath"
	"strings"
	"time"

	"github.com/TOKAMAK9000/violet/internal/app/folder"
	"github.com/TOKAMAK9000/violet/internal/ui/components"
	"github.com/TOKAMAK9000/violet/internal/ui/motion"
	"github.com/TOKAMAK9000/violet/internal/ui/theme"
	"github.com/TOKAMAK9000/violet/locales"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type treeDrag struct {
	path string
}

func (a *App) sidebarView(c *ui.Context, semantic theme.Theme, now time.Time) {
	animate := a.animate(c)
	targetW := float32(0)
	if a.sidebarOpen {
		targetW = a.sidebarWidth
	}
	if !a.sidebarInited {
		a.sidebarSpring = motion.NewSpring(targetW, now)
		a.sidebarInited = true
	}
	var width float32
	if animate && !a.resizingEdge {
		width = a.sidebarSpring.Step(targetW, now, 16)
		if a.sidebarSpring.Moving() {
			if inv := c.Services().Invalidate; inv != nil {
				inv()
			}
		}
	} else {
		a.sidebarSpring = motion.NewSpring(targetW, now)
		width = targetW
	}
	if width < 1 {
		return
	}

	scale := components.UIFontSize(c)
	tb := c.TitleBar()
	topPad := max(tb.Height, float32(40))

	ui.Row(c).Key("sidebar-shell").Width(width).HeightPercent(100).Shrink(0).Clip().Children(func() {
		// Sidebar body keeps its full inner width so content slides smoothly instead of squishing.
		inner := ui.Column(c).Key("sidebar-inner").Width(max(a.sidebarWidth, width)).HeightPercent(100).Shrink(0).
			Background(semantic.Surface.Panel)
		inner.Children(func() {
			// Draggable top chrome aligned with macOS traffic lights.
			ui.Row(c).Key("sidebar-titlebar").WidthPercent(100).Height(topPad).Shrink(0).
				PaddingStart(max(tb.Left, theme.Space12.DIPs(scale))).
				PaddingEnd(theme.Space08.DIPs(scale)).
				AlignItems(ui.Center).Justify(ui.End).Gap(theme.Space02.DIPs(scale)).
				DragWindow().Children(func() {
				components.IconButton{
					Key: "sb-new-file", Label: locales.VioletNewFile(),
					Icon: components.IconNewSheet.SVG(), Style: components.SubtleButton,
					Size: components.CompactButton, IconColor: semantic.Icon.Muted, Animate: animate,
					Action: func() { a.createFileIn(a.rootPath) },
				}.View(c, semantic)
				components.IconButton{
					Key: "sb-new-folder", Label: locales.VioletNewFolder(),
					Icon: components.IconNewGroup.SVG(), Style: components.SubtleButton,
					Size: components.CompactButton, IconColor: semantic.Icon.Muted, Animate: animate,
					Action: func() { a.createFolderIn(a.rootPath) },
				}.View(c, semantic)
				components.IconButton{
					Key: "sb-filter", Label: locales.VioletFilterFiles(),
					Icon: components.IconSearch.SVG(), Style: components.SubtleButton,
					Size: components.CompactButton, Selected: a.filterOpen,
					IconColor: semantic.Icon.Muted, Animate: animate,
					Action: func() {
						a.filterOpen = !a.filterOpen
						if a.filterOpen {
							a.filterFocusReq = true
						} else {
							a.filterQuery = ""
						}
						a.invalidate()
					},
				}.View(c, semantic)
				components.IconButton{
					Key: "sb-collapse", Label: locales.VioletToggleSidebar(),
					Icon: components.IconPanelLeft.SVG(), Style: components.SubtleButton,
					Size: components.CompactButton, IconColor: semantic.Icon.Muted, Animate: animate,
					Action: a.toggleSidebar,
				}.View(c, semantic)
			})

			// Folder switcher header row.
			a.sidebarFolderHeader(c, semantic, scale, animate)

			// Progressive-disclosure inline filter field.
			if a.filterOpen {
				ui.Box(c).Key("sb-filter-wrap").WidthPercent(100).Shrink(0).
					Padding(0, theme.Space08.DIPs(scale), theme.Space06.DIPs(scale), theme.Space08.DIPs(scale)).
					Children(func() {
						req := a.filterFocusReq
						a.filterFocusReq = false
						components.TextField{
							Key: "sb-filter-input", Label: locales.VioletFilterFiles(),
							Placeholder: locales.VioletFilterFiles(), Value: &a.filterQuery,
							Icon: components.IconSearch.SVG(), ClearIcon: components.IconClose.SVG(),
							Animate: animate, FocusRequested: req,
							Changed: func() { a.invalidate() },
						}.View(c, semantic)
					})
			}

			// File tree or live search hits.
			ui.Scroll(c).Key("sb-scroll").Grow(1).MinHeight(0).WidthPercent(100).Scrollbars(true).Children(func() {
				col := ui.Column(c).WidthPercent(100).Padding(theme.Space04.DIPs(scale), theme.Space06.DIPs(scale)).Gap(1)
				// Root drop target to move items back to top-level folder.
				if a.rootPath != "" {
					if dragged, ok := ui.Drop[treeDrag](col); ok && filepath.Dir(dragged.path) != a.rootPath {
						a.moveEntry(dragged.path, a.rootPath)
					}
				}
				col.ContextMenu(func(m *ui.Menu) {
					if a.rootPath == "" {
						return
					}
					if components.MenuItem(m.Item(locales.VioletNewFile()), components.IconNewSheet).Chosen() {
						a.createFileIn(a.rootPath)
					}
					if components.MenuItem(m.Item(locales.VioletNewFolder()), components.IconNewGroup).Chosen() {
						a.createFolderIn(a.rootPath)
					}
					m.Separator()
					if components.MenuItem(m.Item(locales.RevealInFileManager()), components.IconFolder).Chosen() {
						mygo.Shell.ShowItemInFolder(a.rootPath)
					}
				})
				col.Children(func() {
					if a.tree == nil {
						return
					}
					if a.filterOpen && strings.TrimSpace(a.filterQuery) != "" {
						a.sidebarSearchHits(c, semantic, scale, animate)
						return
					}
					rows := folder.FlattenVisible(a.tree, a.expanded)
					for _, row := range rows {
						a.sidebarRow(c, semantic, scale, animate, row)
					}
				})
			})

			// Minimal bottom utility bar (icons only — zero clutter).
			components.HorizontalDivider(c, semantic, components.VariantDivider)
			ui.Row(c).Key("sb-footer").WidthPercent(100).Shrink(0).
				Padding(theme.Space06.DIPs(scale), theme.Space08.DIPs(scale)).
				AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
				ui.Row(c).AlignItems(ui.Center).Gap(theme.Space02.DIPs(scale)).Children(func() {
					components.IconButton{
						Key: "sb-settings", Label: locales.Settings(),
						Icon: components.IconSettings.SVG(), Style: components.SubtleButton,
						Size: components.CompactButton, Selected: a.settingsOpen,
						IconColor: semantic.Icon.Muted, Animate: animate,
						Action: func() { a.settingsOpen = !a.settingsOpen; a.invalidate() },
					}.View(c, semantic)
					hasWall := a.cfg.Background.Path != ""
					wallIconColor := semantic.Icon.Muted
					if hasWall {
						wallIconColor = semantic.Icon.Accent
					}
					components.IconButton{
						Key: "sb-wallpaper", Label: locales.VioletWallpaper(),
						Icon: components.IconImage.SVG(), Style: components.SubtleButton,
						Size:      components.CompactButton,
						IconColor: wallIconColor, Animate: animate,
						Action: func() {
							if hasWall {
								a.settingsOpen = true
								a.invalidate()
							} else {
								a.pickWallpaper()
							}
						},
					}.View(c, semantic)
					components.IconButton{
						Key: "sb-export-pdf", Label: locales.VioletExportPDF(),
						Icon: components.IconExport.SVG(), Style: components.SubtleButton,
						Size: components.CompactButton, Disabled: a.activeDoc() == nil,
						IconColor: semantic.Icon.Muted, Animate: animate,
						Action: a.exportActivePDF,
					}.View(c, semantic)
				})
				if d := a.activeDoc(); d != nil && d.statsText != "" {
					components.Label(c, d.statsText, theme.TextXSmall, semantic.Text.Muted).
						SingleLine().FontFeatures("tnum")
				}
			})
		})

		// 1px hairline + 4px draggable resize edge.
		a.sidebarResizeEdge(c, semantic, animate)
	})
}

func (a *App) sidebarFolderHeader(c *ui.Context, semantic theme.Theme, scale float32, animate bool) {
	label := locales.VioletOpenFolder()
	if a.tree != nil {
		label = a.tree.Name
	}
	trigger := ui.Row(c).Key("sb-folder-trigger").WidthPercent(100).Shrink(0).
		Padding(theme.Space06.DIPs(scale), theme.Space12.DIPs(scale)).
		AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(theme.Space06.DIPs(scale)).
		Cursor(ui.CursorPointer)
	hover := components.HoverAmount(trigger, trigger.Hovered(), animate)
	trigger.Background(components.Blend(ui.Transparent, semantic.GhostElement.Hover, hover))
	if trigger.Clicked() {
		if a.rootPath == "" && len(a.cfg.RecentFolders) == 0 {
			a.pickFolder()
		} else {
			a.folderMenuOpen = !a.folderMenuOpen
			a.invalidate()
		}
	}
	trigger.Children(func() {
		ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(theme.Space06.DIPs(scale)).Children(func() {
			ui.Icon(c, components.IconFolder.SVG()).FontSize(14 * scale / theme.DefaultUIFontSize).
				TextColor(semantic.Accent.Foreground).Shrink(0)
			components.Label(c, label, theme.TextSmall, semantic.Text.Heading).
				FontWeight(600).SingleLine().Grow(1).MinWidth(0)
		})
		ui.Icon(c, components.IconChevronDown.SVG()).FontSize(12 * scale / theme.DefaultUIFontSize).
			TextColor(semantic.Icon.Muted).Shrink(0)
	})

	ui.PopoverBase(c.Key("sb-folder-popover"), trigger, &a.folderMenuOpen, func(panel ui.Element) {
		if panel.Dismissed() {
			a.folderMenuOpen = false
			a.invalidate()
			return
		}
		el := components.ElevatedSurface(panel, semantic, scale, components.PopoverElevation).
			Width(max(a.sidebarWidth-16, 220)).Padding(theme.Space04.DIPs(scale)).
			Transition(components.PopoverTransition(scale))
		el.Children(func() {
			ui.Column(c).WidthPercent(100).Gap(2).Children(func() {
				a.popoverActionRow(c, semantic, scale, animate, "pop-open", locales.VioletOpenFolder()+"…", components.IconFolder, func() {
					a.folderMenuOpen = false
					a.pickFolder()
				})
				if a.rootPath != "" {
					a.popoverActionRow(c, semantic, scale, animate, "pop-reveal", locales.RevealInFileManager(), components.IconFolderSearch, func() {
						a.folderMenuOpen = false
						mygo.Shell.ShowItemInFolder(a.rootPath)
					})
				}
				if len(a.cfg.RecentFolders) > 0 {
					components.HorizontalDivider(c, semantic, components.VariantDivider)
					for _, recent := range a.cfg.RecentFolders {
						if recent == a.rootPath {
							continue
						}
						r := recent
						a.popoverActionRow(c, semantic, scale, animate, "pop-recent-"+r, filepath.Base(r), components.IconFolder, func() {
							a.folderMenuOpen = false
							a.openFolder(r)
						})
					}
				}
			})
		})
	})
}

func (a *App) popoverActionRow(c *ui.Context, semantic theme.Theme, scale float32, animate bool, key, label string, icon components.IconName, action func()) {
	row := ui.Row(c).Key(key).WidthPercent(100).Height(theme.DefaultControls.Scaled(scale).InlineHeight).
		PaddingX(theme.Space08.DIPs(scale)).AlignItems(ui.Center).Gap(theme.Space08.DIPs(scale)).
		Radius(theme.DefaultControls.Scaled(scale).Radius).Cursor(ui.CursorPointer)
	h := components.HoverAmount(row, row.Hovered(), animate)
	row.Background(components.Blend(ui.Transparent, semantic.GhostElement.Hover, h))
	if row.Clicked() && action != nil {
		action()
	}
	row.Children(func() {
		ui.Icon(c, icon.SVG()).FontSize(14 * scale / theme.DefaultUIFontSize).TextColor(semantic.Icon.Muted).Shrink(0)
		components.Label(c, label, theme.TextSmall, semantic.Text.Default).SingleLine().Grow(1).MinWidth(0)
	})
}

func (a *App) sidebarRow(c *ui.Context, semantic theme.Theme, scale float32, animate bool, row folder.FlatRow) {
	entry := row.Entry
	focusedPath := a.activePath
	otherPath := a.splitPath
	if a.splitPath != "" && a.splitFocused {
		focusedPath = a.splitPath
		otherPath = a.activePath
	}
	active := !entry.IsDir && entry.Path == focusedPath
	inSplit := !entry.IsDir && otherPath != "" && entry.Path == otherPath && otherPath != focusedPath
	renaming := a.renamingPath == entry.Path
	indent := theme.Space08.DIPs(scale) + float32(row.Depth)*14*scale/theme.DefaultUIFontSize
	controls := theme.DefaultControls.Scaled(scale)

	el := ui.Row(c).Key("tree-" + entry.Path).WidthPercent(100).Height(controls.InlineHeight).
		PaddingStart(indent).PaddingEnd(theme.Space06.DIPs(scale)).
		AlignItems(ui.Center).Gap(theme.Space06.DIPs(scale)).
		Radius(controls.Radius).Cursor(ui.CursorPointer)

	hover := components.HoverAmount(el, el.Hovered(), animate)
	bg := ui.Transparent
	if active {
		bg = semantic.Surface.Chosen
	} else if inSplit {
		bg = semantic.GhostElement.Hover
	} else if hover > 0.001 {
		bg = components.Blend(ui.Transparent, semantic.GhostElement.Hover, hover)
	}

	// Drag source & folder drop target.
	if !renaming {
		el.Drag(treeDrag{path: entry.Path})
	}
	if entry.IsDir {
		if _, over := ui.DragOver[treeDrag](el); over {
			bg = semantic.Accent.Tint
		}
		if dragged, dropped := ui.Drop[treeDrag](el); dropped && dragged.path != entry.Path {
			a.moveEntry(dragged.path, entry.Path)
		}
	}
	el.Background(bg)
	components.PressSink(el, animate)

	// Left accent bar for active file (Cosmofi chosen-row grammar).
	if active {
		el.DrawOver(func(p *ui.Painter, box ui.Rect) {
			barH := max(box.H-10, 8)
			p.Fill(ui.Rect{X: box.X + 2, Y: box.Y + (box.H-barH)/2, W: 2.5, H: barH}, semantic.Accent.Foreground, 1.5)
		})
	}

	if !renaming && el.Clicked() {
		if entry.IsDir {
			a.expanded[entry.Path] = !a.expanded[entry.Path]
			a.saveConfigSoon()
			a.invalidate()
		} else {
			a.openFile(entry.Path, el.ClickModifiers()&ui.Alt != 0)
		}
	}

	el.ContextMenu(func(m *ui.Menu) {
		if entry.IsDir {
			if components.MenuItem(m.Item(locales.VioletNewFile()), components.IconNewSheet).Chosen() {
				a.createFileIn(entry.Path)
			}
			if components.MenuItem(m.Item(locales.VioletNewFolder()), components.IconNewGroup).Chosen() {
				a.createFolderIn(entry.Path)
			}
			m.Separator()
		} else {
			if components.MenuItem(m.Item(locales.VioletOpenInSplit()), components.IconColumns).Chosen() {
				a.openFile(entry.Path, true)
			}
			m.Separator()
		}
		if components.MenuItem(m.Item(locales.VioletRename()), components.IconPen).Chosen() {
			a.startRename(entry.Path)
		}
		if components.MenuItem(m.Item(locales.RevealInFileManager()), components.IconFolder).Chosen() {
			mygo.Shell.ShowItemInFolder(entry.Path)
		}
		m.Separator()
		if components.MenuItem(m.Item(locales.VioletMoveToTrash()), components.IconTrash).Chosen() {
			a.trashEntry(entry.Path)
		}
	})

	el.Children(func() {
		iconSize := 13 * scale / theme.DefaultUIFontSize
		if entry.IsDir {
			chev := components.IconChevronRight
			if a.expanded[entry.Path] {
				chev = components.IconChevronDown
			}
			ui.Icon(c, chev.SVG()).FontSize(iconSize).TextColor(semantic.Icon.Muted).Shrink(0)
			ui.Icon(c, components.IconFolder.SVG()).FontSize(iconSize).TextColor(semantic.Icon.Muted).Shrink(0)
		} else {
			ink := semantic.Icon.Muted
			if active {
				ink = semantic.Accent.Foreground
			}
			ui.Icon(c, components.IconFileText.SVG()).FontSize(iconSize).TextColor(ink).Shrink(0)
		}

		if renaming {
			req := a.renameFocusReq
			a.renameFocusReq = false
			inp := ui.TextInputBase(c.Key("rename-"+entry.Path), &a.renameValue).
				Grow(1).MinWidth(0).Font(theme.UIFontFamily).
				FontSize(theme.TextSmall.Size(scale)).
				TextColor(semantic.Text.Default).
				Background(semantic.Surface.Inset).Radius(4).PaddingX(4)
			if req {
				inp.Focus()
			}
			if inp.Submitted() {
				a.commitRename()
			}
			return
		}

		textColor := semantic.Text.Default
		if !active && !entry.IsDir {
			textColor = semantic.Text.Default.Alpha(0.88)
		}
		weight := 400
		if active {
			weight = 600
		}
		components.Label(c, entry.DisplayName(), theme.TextSmall, textColor).
			FontWeight(weight).SingleLine().Grow(1).MinWidth(0)

		// Progressive disclosure: subtle quick-add on hovered folder, dirty dot on modified file.
		if entry.IsDir && el.Hovered() {
			components.IconButton{
				Key: "add-in-" + entry.Path, Label: locales.VioletNewFile(),
				Icon: components.IconPlus.SVG(), Style: components.SubtleButton,
				Size: components.CompactButton, IconColor: semantic.Icon.Muted, Animate: animate,
				Action: func() { a.createFileIn(entry.Path) },
			}.View(c, semantic)
		} else if !entry.IsDir {
			if d := a.findOpenDoc(entry.Path); d != nil && d.dirty {
				ui.Box(c).Width(6).Height(6).Radius(3).Shrink(0).Background(semantic.Accent.Foreground)
			}
		}
	})
}

func (a *App) sidebarSearchHits(c *ui.Context, semantic theme.Theme, scale float32, animate bool) {
	hits := folder.Search(a.tree, a.filterQuery)
	if len(hits) == 0 {
		components.Label(c, locales.VioletNoMatches(), theme.TextSmall, semantic.Text.Muted).
			Padding(theme.Space12.DIPs(scale), theme.Space12.DIPs(scale))
		return
	}
	controls := theme.DefaultControls.Scaled(scale)
	for _, hit := range hits {
		h := hit
		row := ui.Column(c).Key("hit-"+h.Entry.Path).WidthPercent(100).
			Padding(theme.Space06.DIPs(scale), theme.Space08.DIPs(scale)).Gap(2).
			Radius(controls.Radius).Cursor(ui.CursorPointer)
		hov := components.HoverAmount(row, row.Hovered(), animate)
		row.Background(components.Blend(ui.Transparent, semantic.GhostElement.Hover, hov))
		if row.Clicked() {
			a.openFile(h.Entry.Path, row.ClickModifiers()&ui.Alt != 0)
		}
		row.Children(func() {
			components.Label(c, h.Entry.DisplayName(), theme.TextSmall, semantic.Text.Default).
				FontWeight(500).SingleLine()
			if h.Snippet != "" {
				components.Label(c, h.Snippet, theme.TextXSmall, semantic.Text.Muted).SingleLine()
			} else if dir := filepath.Dir(h.Entry.RelPath); dir != "." {
				components.Label(c, dir, theme.TextXSmall, semantic.Text.Muted).SingleLine()
			}
		})
	}
}

func (a *App) sidebarResizeEdge(c *ui.Context, semantic theme.Theme, animate bool) {
	edge := ui.Box(c).Key("sb-resize").Width(4).HeightPercent(100).Shrink(0).
		Cursor(ui.CursorResizeEW)
	h := components.HoverAmount(edge, edge.Hovered() || a.resizingEdge, animate)
	edge.Draw(func(p *ui.Painter, box ui.Rect) {
		p.Fill(ui.Rect{X: box.X, Y: box.Y, W: 1, H: box.H}, semantic.Border.Variant, 0)
		if h > 0.01 {
			p.Fill(ui.Rect{X: box.X, Y: box.Y, W: 2, H: box.H}, semantic.Accent.Foreground.Alpha(0.55*h), 0)
		}
	})
	if dx, _, ok := edge.Dragged(); ok {
		if !a.resizingEdge {
			a.resizingEdge = true
			a.resizeStartW = a.sidebarWidth
		}
		a.sidebarWidth = max(folder.MinSidebarWidth, min(a.resizeStartW+dx, folder.MaxSidebarWidth))
		a.invalidate()
	} else if a.resizingEdge {
		a.resizingEdge = false
		a.saveConfigSoon()
	}
}
