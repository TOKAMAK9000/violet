package violet

import (
	"path/filepath"
	"strconv"
	"time"

	appsettings "github.com/TOKAMAK9000/violet/internal/app/settings"
	"github.com/TOKAMAK9000/violet/internal/editor/doc"
	"github.com/TOKAMAK9000/violet/internal/editor/vocab"
	"github.com/TOKAMAK9000/violet/internal/ui/components"
	"github.com/TOKAMAK9000/violet/internal/ui/page"
	"github.com/TOKAMAK9000/violet/internal/ui/theme"
	"github.com/TOKAMAK9000/violet/locales"
	"github.com/egoist/mygo/ui"
)

const chromeQuietAfter = 2 * time.Second

func (a *App) editorCanvasView(c *ui.Context, semantic theme.Theme, now time.Time) {
	animate := a.animate(c)
	scale := components.UIFontSize(c)

	canvas := ui.Box(c).Key("editor-canvas").Grow(1).MinWidth(0).HeightPercent(100).Clip()
	// Paint the nerd-style editor background image layer behind everything in the editor area.
	canvas.Draw(func(p *ui.Painter, box ui.Rect) {
		if a.wallpaper.paint(p, box, semantic, a.cfg.Background.Opacity, animate, now) {
			if inv := c.Services().Invalidate; inv != nil {
				inv()
			}
		}
	})

	canvas.Children(func() {
		d := a.activeDoc()
		if d == nil {
			a.emptyCanvasView(c, semantic, scale, animate)
			return
		}

		// Main editor area: 1 pane, or 2 split panes side-by-side.
		hasSplit := a.splitPath != "" && a.findOpenDoc(a.splitPath) != nil
		ui.Row(c).Key("editor-panes").Fill().MinWidth(0).Children(func() {
			a.renderEditorPane(c, semantic, d, d.primary, "pane-primary", false, hasSplit)
			if hasSplit {
				sd := a.findOpenDoc(a.splitPath)
				if sd != nil && sd.split != nil {
					ui.Box(c).Width(1).HeightPercent(100).Shrink(0).Background(semantic.Border.Variant)
					a.renderEditorPane(c, semantic, sd, sd.split, "pane-split", true, true)
				}
			}
		})

		// Preserved Outline Tick Rail along the right edge when focused document has >=2 headings.
		if fd := a.focusedDoc(); fd != nil && len(fd.headings) >= 2 && a.activeEditor() != nil {
			a.outlineRailView(c, semantic, scale, animate, fd, a.activeEditor())
		}

		// Quiet-fading minimal top tab bar (fades smoothly while typing, returns on hover).
		a.topChromeView(c, semantic, scale, animate, now)

		// Floating bottom Action Dock (or In-File Find Bar when active).
		if fd := a.focusedDoc(); fd != nil {
			a.floatingDockView(c, semantic, scale, animate, fd)
		}
	})
}

func (a *App) renderEditorPane(c *ui.Context, semantic theme.Theme, d *openDoc, el *page.Element, key string, isSplit, splitActive bool) {
	if el == nil {
		return
	}
	scale := components.UIFontSize(c)
	prose := a.themeSettings().Prose()
	_, hasWall := a.wallpaper.active()

	el.Theme = semantic
	el.Prose = prose
	el.Keys = a.product.Keymap
	el.UIFontSize = scale
	el.Typewriter = a.product.Presentation.Typewriter
	el.Top = 64 * scale / theme.DefaultUIFontSize
	el.Bottom = 96 * scale / theme.DefaultUIFontSize
	el.Dock = 72 * scale / theme.DefaultUIFontSize
	el.TransparentEdges = hasWall

	pane := ui.Box(c).Key(key + "-" + d.path).Grow(1).MinWidth(0).HeightPercent(100)
	// Accept sidebar file drag-and-drop directly into either pane.
	if _, over := ui.DragOver[treeDrag](pane); over {
		pane.Border(1.5, semantic.Accent.Foreground)
	}
	if dragged, dropped := ui.Drop[treeDrag](pane); dropped && dragged.path != "" {
		if isSplit {
			a.openFile(dragged.path, true)
		} else {
			a.splitFocused = false
			a.openFile(dragged.path, false)
		}
	}
	if pane.Clicked() {
		a.splitFocused = isSplit
	}

	paneFocused := (!splitActive && !isSplit) || (splitActive && a.splitFocused == isSplit)

	pane.Children(func() {
		el.View(c)
		if el.Focused() && a.splitFocused != isSplit {
			a.splitFocused = isSplit
		}
		if splitActive && paneFocused {
			// Subtle focus hairline along the top edge of the focused pane.
			ui.Box(c).Key(key+"-focus-bar").Absolute().Top(0).Left(0).Right(0).Height(2).
				Background(semantic.Accent.Foreground.Alpha(0.75)).PassThrough()
		}
	})
}

func (a *App) topChromeView(c *ui.Context, semantic theme.Theme, scale float32, animate bool, now time.Time) {
	tb := c.TitleBar()
	barH := max(tb.Height, float32(40))

	bar := ui.Row(c).Key("editor-topbar").Absolute().Top(0).Left(0).Right(0).Height(barH).
		PaddingX(theme.Space12.DIPs(scale)).
		AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(theme.Space08.DIPs(scale)).
		DragWindow()

	if !a.sidebarOpen {
		bar.PaddingStart(max(tb.Left, theme.Space12.DIPs(scale)))
	}

	// Quiet fade while actively typing unless pointer hovers the top bar.
	typing := !a.lastEditAt.IsZero() && now.Sub(a.lastEditAt) < chromeQuietAfter
	targetAlpha := float32(1)
	if typing && !bar.Hovered() && !a.findOpen && !a.quickOpen && !a.settingsOpen {
		targetAlpha = 0.12
	}
	alpha := targetAlpha
	if animate {
		alpha = components.Follow(bar, "topbar-alpha", targetAlpha, components.MotionPanel)
	}
	bar.Opacity(alpha)

	bar.Children(func() {
		sd := a.findOpenDoc(a.splitPath)
		hasSplit := a.splitPath != "" && sd != nil

		// Left: sidebar expand button (only when collapsed) + sleek tab pills.
		leftRow := ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(theme.Space04.DIPs(scale))
		leftRow.Children(func() {
			if !a.sidebarOpen {
				components.IconButton{
					Key: "top-expand-sb", Label: locales.VioletToggleSidebar(),
					Icon: components.IconPanelLeft.SVG(), Style: components.SubtleButton,
					Size: components.CompactButton, IconColor: semantic.Icon.Muted, Animate: animate,
					Action: a.toggleSidebar,
				}.View(c, semantic)
			}
			for _, d := range a.openDocs {
				a.tabPillView(c, semantic, scale, animate, d)
			}
		})

		// Right half when split is open: spatially aligned directly over the right pane.
		if hasSplit {
			ui.Row(c).Grow(1).MinWidth(0).PaddingStart(theme.Space12.DIPs(scale)).
				AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(theme.Space08.DIPs(scale)).Children(func() {
				a.splitPillView(c, semantic, scale, animate, sd)
				a.topChromeActions(c, semantic, scale, animate)
			})
		} else {
			a.topChromeActions(c, semantic, scale, animate)
		}
	})
}

func (a *App) topChromeActions(c *ui.Context, semantic theme.Theme, scale float32, animate bool) {
	// Subtle intent-driven controls (Quick Open, Split).
	ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(theme.Space02.DIPs(scale)).Children(func() {
		components.IconButton{
			Key: "top-quick-open", Label: locales.VioletQuickOpen(),
			Icon: components.IconSearch.SVG(), Style: components.SubtleButton,
			Size: components.CompactButton, IconColor: semantic.Icon.Muted, Animate: animate,
			Action: a.openQuickOpen,
		}.View(c, semantic)
		splitColor := semantic.Icon.Muted
		if a.splitPath != "" {
			splitColor = semantic.Icon.Accent
		}
		components.IconButton{
			Key: "top-split", Label: locales.VioletSplitPane(),
			Icon: components.IconColumns.SVG(), Style: components.SubtleButton,
			Size: components.CompactButton,
			IconColor: splitColor, Animate: animate,
			Action: a.toggleSplit,
		}.View(c, semantic)
	})
}

func (a *App) splitPillView(c *ui.Context, semantic theme.Theme, scale float32, animate bool, sd *openDoc) {
	controls := theme.DefaultControls.Scaled(scale)
	focused := a.splitFocused
	badge := ui.Row(c).Key("split-pane-pill").Height(controls.InlineHeight).MaxWidth(240).
		PaddingStart(theme.Space12.DIPs(scale)).PaddingEnd(theme.Space06.DIPs(scale)).
		AlignItems(ui.Center).Gap(theme.Space06.DIPs(scale)).
		Radius(controls.Radius).Cursor(ui.CursorPointer)
	if focused {
		badge.Background(semantic.Surface.Panel.Alpha(0.86)).Border(1, semantic.Border.Variant)
	} else {
		hov := components.HoverAmount(badge, badge.Hovered(), animate)
		badge.Background(components.Blend(semantic.Surface.Panel.Alpha(0.45), semantic.GhostElement.Hover, hov))
	}
	if badge.Clicked() {
		a.splitFocused = true
		if sd.split != nil {
			sd.split.Focus()
		}
		a.invalidate()
	}
	badge.Children(func() {
		if sd.dirty {
			ui.Box(c).Width(6).Height(6).Radius(3).Shrink(0).Background(semantic.Accent.Foreground)
		}
		ink := semantic.Text.Muted
		weight := 400
		if focused {
			ink = semantic.Text.Default
			weight = 500
		}
		components.Label(c, sd.title(), theme.TextSmall, ink).FontWeight(weight).SingleLine().MinWidth(0)
		closeBtn := ui.Box(c).Key("split-pane-close").Width(18).Height(18).Radius(4).
			AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorPointer)
		ch := components.HoverAmount(closeBtn, closeBtn.Hovered(), animate)
		closeBtn.Background(components.Blend(ui.Transparent, semantic.GhostElement.Hover, ch))
		if closeBtn.Clicked() {
			a.closeSplit()
		}
		closeBtn.Children(func() {
			ui.Icon(c, components.IconClose.SVG()).FontSize(11).TextColor(semantic.Icon.Muted)
		})
	})
}

func (a *App) tabPillView(c *ui.Context, semantic theme.Theme, scale float32, animate bool, d *openDoc) {
	isLeft := d.path == a.activePath
	leftFocused := isLeft && (!a.splitFocused || a.splitPath == "")
	controls := theme.DefaultControls.Scaled(scale)

	tab := ui.Row(c).Key("tab-"+d.path).Height(controls.InlineHeight).MaxWidth(200).
		PaddingStart(theme.Space12.DIPs(scale)).PaddingEnd(theme.Space06.DIPs(scale)).
		AlignItems(ui.Center).Gap(theme.Space06.DIPs(scale)).
		Radius(controls.Radius).Cursor(ui.CursorPointer)

	hov := components.HoverAmount(tab, tab.Hovered(), animate)
	bg := components.Blend(ui.Transparent, semantic.GhostElement.Hover, hov)
	if leftFocused {
		bg = semantic.Surface.Panel.Alpha(0.86)
		tab.Border(1, semantic.Border.Variant)
	} else if isLeft {
		bg = semantic.Surface.Panel.Alpha(0.45)
	}
	tab.Background(bg)
	components.PressSink(tab, animate)

	if tab.Clicked() {
		if tab.ClickModifiers()&ui.Alt != 0 {
			a.openFile(d.path, true)
		} else {
			a.splitFocused = false
			a.openFile(d.path, false)
		}
	}

	tab.Children(func() {
		if d.dirty {
			ui.Box(c).Width(6).Height(6).Radius(3).Shrink(0).Background(semantic.Accent.Foreground)
		}
		ink := semantic.Text.Muted
		weight := 400
		if leftFocused {
			ink = semantic.Text.Default
			weight = 500
		}
		components.Label(c, d.title(), theme.TextSmall, ink).FontWeight(weight).SingleLine().MinWidth(0)
		// Progressive disclosure: close button appears on hover or active tab.
		if tab.Hovered() || isLeft {
			closeBtn := ui.Box(c).Key("tab-close-"+d.path).Width(18).Height(18).Radius(4).
				AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorPointer)
			ch := components.HoverAmount(closeBtn, closeBtn.Hovered(), animate)
			closeBtn.Background(components.Blend(ui.Transparent, semantic.GhostElement.Hover, ch))
			if closeBtn.Clicked() {
				a.closeDoc(d.path)
			}
			closeBtn.Children(func() {
				ui.Icon(c, components.IconClose.SVG()).FontSize(11).TextColor(semantic.Icon.Muted)
			})
		}
	})
}

func (a *App) outlineRailView(c *ui.Context, semantic theme.Theme, scale float32, animate bool, d *openDoc, el *page.Element) {
	current := el.ActiveUnit(len(d.headings), func(i int) doc.ID {
		return d.headings[i].Node
	})
	rail := ui.Column(c).Key("outline-rail").Absolute().Right(14).Top(88).
		AlignItems(ui.End).Gap(6).Padding(6).Radius(theme.DefaultControls.Scaled(scale).PanelRadius)

	expanded := rail.Hovered()
	if expanded {
		rail.Background(semantic.Surface.Elevated.Alpha(0.94)).Border(1, semantic.Border.Variant)
	}

	rail.Children(func() {
		for idx, h := range d.headings {
			i, heading := idx, h
			isCur := i == current
			row := ui.Row(c).Key("out-"+strconv.FormatUint(uint64(heading.Node), 10)).
				AlignItems(ui.Center).Justify(ui.End).Gap(8).
				Padding(3, 6).Radius(4).Cursor(ui.CursorPointer)
			hov := components.HoverAmount(row, row.Hovered(), animate)
			if expanded && hov > 0.01 {
				row.Background(components.Blend(ui.Transparent, semantic.GhostElement.Hover, hov))
			}
			if row.Clicked() {
				el.ScrollToUnit(heading.Node)
				a.invalidate()
			}
			row.Children(func() {
				if expanded {
					ink := semantic.Text.Muted
					weight := 400
					if isCur {
						ink = semantic.Text.Default
						weight = 600
					}
					indent := float32(max(heading.Level-1, 0)) * 8
					components.Label(c, heading.Title, theme.TextXSmall, ink).
						FontWeight(weight).SingleLine().MaxWidth(180).PaddingStart(indent)
				}
				// Tick mark: longer for H1, shorter for deeper headings; accent when active.
				tickW := max(float32(6), float32(18-(heading.Level-1)*3))
				tickColor := semantic.Border.Default
				if isCur {
					tickColor = semantic.Accent.Foreground
				} else if hov > 0.1 {
					tickColor = semantic.Text.Muted
				}
				ui.Box(c).Width(tickW).Height(2).Radius(1).Shrink(0).Background(tickColor)
			})
		}
	})
}

func (a *App) floatingDockView(c *ui.Context, semantic theme.Theme, scale float32, animate bool, d *openDoc) {
	pad := theme.Space16.DIPs(scale)
	w, _ := c.Size()
	room := max(w-2*pad, 240)
	el := a.activeEditor()

	ui.Row(c).Key("floating-dock").Absolute().Left(0).Right(0).
		Bottom(theme.DefaultLayout.DockOffset * scale / theme.DefaultUIFontSize).
		PaddingX(pad).Justify(ui.Center).PassThrough().Children(func() {
		if a.findOpen {
			a.findBarView(c, semantic, scale, animate)
			return
		}
		if el == nil {
			return
		}
		tools := el.Tools(vocab.SurfaceDock)
		typewriter := func() {
			components.IconButton{
				Key: "dock-typewriter", Label: locales.Typewriter(),
				Icon: components.IconTypewriter.SVG(), Style: components.SubtleButton,
				Size: components.MediumButton, Selected: a.product.Presentation.Typewriter,
				IconColor: semantic.Icon.Muted, Animate: animate,
				Action: func() {
					a.applySettingChange(appsettings.SetPresentation(appsettings.PresentationTypewriter, !a.product.Presentation.Typewriter))
				},
			}.View(c, semantic)
		}
		extra := []components.ActionGroup{{
			Key:     "presentation",
			Label:   locales.Presentation(),
			Actions: []func(){typewriter},
		}}
		components.ToolBar{
			Key: "violet-dock", Label: locales.WritingActions(),
			Groups: tools, Extra: extra, Room: room,
			Animate: animate, Side: components.HintAbove,
			Open: &a.dockOpen, Settle: &a.dockSettle, Move: true,
			Run: func(id string) { el.RunTool(id) },
		}.View(c, semantic)
	})
}

func (a *App) findBarView(c *ui.Context, semantic theme.Theme, scale float32, animate bool) {
	cur, total := a.findMatchCounts()
	bar := components.ElevatedSurface(
		ui.Row(c).Key("find-bar").AlignItems(ui.Center).Gap(theme.Space06.DIPs(scale)).
			Padding(theme.Space06.DIPs(scale), theme.Space12.DIPs(scale)),
		semantic, scale, components.PopoverElevation,
	)
	bar.Children(func() {
		req := a.findFocusReq
		a.findFocusReq = false
		ui.Box(c).Width(220).Children(func() {
			components.TextField{
				Key: "find-input", Label: locales.FindInSheet(), Placeholder: locales.FindInSheet() + "…",
				Value: &a.findQuery, Icon: components.IconSearch.SVG(), ClearIcon: components.IconClose.SVG(),
				Animate: animate, FocusRequested: req,
				Changed: func() { a.runFind(a.findQuery) },
				Submit:  func() { a.stepFind(true) },
			}.View(c, semantic)
		})
		if a.findQuery != "" {
			count := "0/0"
			if total > 0 {
				count = strconv.Itoa(cur) + "/" + strconv.Itoa(total)
			}
			components.Label(c, count, theme.TextXSmall, semantic.Text.Muted).SingleLine().FontFeatures("tnum")
		}
		components.IconButton{
			Key: "find-prev", Label: locales.PreviousMatch(), Icon: components.IconChevronUp.SVG(),
			Style: components.SubtleButton, Size: components.CompactButton, Disabled: total == 0,
			IconColor: semantic.Icon.Muted, Animate: animate,
			Action: func() { a.stepFind(false) },
		}.View(c, semantic)
		components.IconButton{
			Key: "find-next", Label: locales.NextMatch(), Icon: components.IconChevronDown.SVG(),
			Style: components.SubtleButton, Size: components.CompactButton, Disabled: total == 0,
			IconColor: semantic.Icon.Muted, Animate: animate,
			Action: func() { a.stepFind(true) },
		}.View(c, semantic)
		components.IconButton{
			Key: "find-close", Label: locales.CloseFind(), Icon: components.IconClose.SVG(),
			Style: components.SubtleButton, Size: components.CompactButton,
			IconColor: semantic.Icon.Muted, Animate: animate,
			Action: a.closeFindBar,
		}.View(c, semantic)
	})
}

func (a *App) emptyCanvasView(c *ui.Context, semantic theme.Theme, scale float32, animate bool) {
	tb := c.TitleBar()
	if !a.sidebarOpen {
		ui.Row(c).Key("empty-topbar").Absolute().Top(0).Left(0).Right(0).Height(max(tb.Height, 40)).
			PaddingStart(max(tb.Left, theme.Space12.DIPs(scale))).AlignItems(ui.Center).DragWindow().Children(func() {
			components.IconButton{
				Key: "empty-expand-sb", Label: locales.VioletToggleSidebar(),
				Icon: components.IconPanelLeft.SVG(), Style: components.SubtleButton,
				Size: components.CompactButton, IconColor: semantic.Icon.Muted, Animate: animate,
				Action: a.toggleSidebar,
			}.View(c, semantic)
		})
	}

	ui.Column(c).Key("empty-state").Fill().AlignItems(ui.Center).Justify(ui.Center).Gap(theme.Space20.DIPs(scale)).Children(func() {
		// Engraved Violet medallion + wordmark (self-explanatory, zero explanatory prose).
		if bmp := violetBrandBitmap(); bmp != nil {
			ui.Box(c).Key("empty-brand").Width(92).Height(92).Radius(22).
				Border(1, semantic.Border.Variant).
				Draw(func(p *ui.Painter, box ui.Rect) {
					p.Clip(box, 22, func() {
						p.Image(bmp, box, ui.Cover)
					})
				})
		}
		components.Wordmark(c, "empty-wordmark", semantic, 26*scale/theme.DefaultUIFontSize)

		ui.Row(c).AlignItems(ui.Center).Gap(theme.Space08.DIPs(scale)).Children(func() {
			if a.rootPath == "" {
				components.Button{
					Key: "empty-open-folder", Label: locales.VioletOpenFolder(),
					Style: components.PrimaryButton, Size: components.MediumButton,
					Animate: animate, Action: a.pickFolder,
				}.View(c, semantic)
			} else {
				components.Button{
					Key: "empty-new-file", Label: locales.VioletNewFile(),
					Style: components.PrimaryButton, Size: components.MediumButton,
					Animate: animate, Action: func() { a.createFileIn(a.rootPath) },
				}.View(c, semantic)
				components.Button{
					Key: "empty-switch-folder", Label: locales.VioletOpenFolder(),
					Style: components.SubtleButton, Size: components.MediumButton,
					Animate: animate, Action: a.pickFolder,
				}.View(c, semantic)
			}
		})

		if a.rootPath == "" && len(a.cfg.RecentFolders) > 0 {
			ui.Column(c).AlignItems(ui.Center).Gap(4).Padding(theme.Space08.DIPs(scale), 0, 0, 0).Children(func() {
				for i, recent := range a.cfg.RecentFolders {
					if i >= 5 {
						break
					}
					r := recent
					components.Button{
						Key: "empty-recent-" + r, Label: filepath.Base(r),
						Style: components.SubtleButton, Size: components.CompactButton,
						Animate: animate, Action: func() { a.openFolder(r) },
					}.View(c, semantic)
				}
			})
		}
	})
}
