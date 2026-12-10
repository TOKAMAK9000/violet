package violet

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/TOKAMAK9000/violet/internal/app/folder"
	appsettings "github.com/TOKAMAK9000/violet/internal/app/settings"
	"github.com/TOKAMAK9000/violet/internal/app/themes"
	"github.com/TOKAMAK9000/violet/internal/ui/components"
	"github.com/TOKAMAK9000/violet/internal/ui/theme"
	"github.com/TOKAMAK9000/violet/locales"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func (a *App) quickOpenOverlay(c *ui.Context, semantic theme.Theme) {
	animate := a.animate(c)
	scale := components.UIFontSize(c)

	backdrop := ui.Box(c).Key("quick-open-backdrop").Absolute().Fill().
		Background(semantic.Surface.Backdrop).
		AlignItems(ui.Center).Padding(88, 0, 0, 0)
	if backdrop.Clicked() {
		a.quickOpen = false
		a.invalidate()
		return
	}

	hits := folder.Search(a.tree, a.quickQuery)
	if a.quickIdx >= len(hits) {
		a.quickIdx = max(0, len(hits)-1)
	}
	if c.Shortcut(0, ui.KeyDown) && len(hits) > 0 {
		a.quickIdx = (a.quickIdx + 1) % len(hits)
	}
	if c.Shortcut(0, ui.KeyUp) && len(hits) > 0 {
		a.quickIdx = (a.quickIdx - 1 + len(hits)) % len(hits)
	}
	openSelected := func(inSplit bool) {
		if a.quickIdx >= 0 && a.quickIdx < len(hits) {
			a.quickOpen = false
			a.openFile(hits[a.quickIdx].Entry.Path, inSplit)
		}
	}
	if c.Shortcut(a.primaryMod(), ui.KeyEnter) {
		openSelected(true)
	}

	backdrop.Children(func() {
		spring := components.Settle(components.MotionNormal)
		panel := components.ElevatedSurface(
			ui.Column(c).Key("quick-open-panel").Width(560).MaxWidthPercent(90).MaxHeight(460).
				Padding(theme.Space12.DIPs(scale)).Gap(theme.Space08.DIPs(scale)).
				Transition(ui.ElementTransition{
					Animation: &spring,
					Enter:     &ui.Motion{Y: -12, Scale: 0.97, Opacity: 0},
					Exit:      &ui.Motion{Y: -8, Scale: 0.98, Opacity: 0},
				}),
			semantic, scale, components.PopoverElevation,
		)
		// Swallow clicks inside the modal so backdrop doesn't dismiss.
		_ = panel.Clicked()
		panel.Children(func() {
			req := a.quickFocusReq
			a.quickFocusReq = false
			components.TextField{
				Key: "quick-open-input", Label: locales.VioletQuickOpen(),
				Placeholder: locales.VioletQuickOpen() + "…", Value: &a.quickQuery,
				Icon: components.IconSearch.SVG(), ClearIcon: components.IconClose.SVG(),
				Prominent: true, Animate: animate, FocusRequested: req,
				Changed: func() { a.quickIdx = 0; a.invalidate() },
				Submit:  func() { openSelected(false) },
			}.View(c, semantic)

			ui.Scroll(c).Key("quick-open-list").Grow(1).MinHeight(0).WidthPercent(100).Scrollbars(false).Children(func() {
				ui.Column(c).WidthPercent(100).Gap(2).Children(func() {
					if len(hits) == 0 {
						components.Label(c, locales.VioletNoMatches(), theme.TextSmall, semantic.Text.Muted).
							Padding(theme.Space12.DIPs(scale), theme.Space08.DIPs(scale))
						return
					}
					controls := theme.DefaultControls.Scaled(scale)
					for idx, hit := range hits {
						if idx >= 40 {
							break
						}
						i, h := idx, hit
						selected := i == a.quickIdx
						row := ui.Column(c).Key("qo-"+h.Entry.Path).WidthPercent(100).
							Padding(theme.Space06.DIPs(scale), theme.Space12.DIPs(scale)).Gap(2).
							Radius(controls.Radius).Cursor(ui.CursorPointer)
						hov := components.HoverAmount(row, row.Hovered(), animate)
						bg := components.Blend(ui.Transparent, semantic.GhostElement.Hover, hov)
						if selected {
							bg = semantic.Surface.Chosen
						}
						row.Background(bg)
						if row.Hovered() && a.quickIdx != i {
							a.quickIdx = i
						}
						if row.Clicked() {
							a.quickOpen = false
							a.openFile(h.Entry.Path, row.ClickModifiers()&ui.Alt != 0)
						}
						row.Children(func() {
							ui.Row(c).WidthPercent(100).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
								components.Label(c, h.Entry.DisplayName(), theme.TextSmall, semantic.Text.Default).
									FontWeight(500).SingleLine()
								if dir := filepath.Dir(h.Entry.RelPath); dir != "." {
									components.Label(c, dir, theme.TextXSmall, semantic.Text.Muted).SingleLine()
								}
							})
							if h.Snippet != "" {
								components.Label(c, h.Snippet, theme.TextXSmall, semantic.Text.Muted).SingleLine()
							}
						})
					}
				})
			})
		})
	})
}

func (a *App) initSettingsUI() {
	a.settingsUI.Apply = a.applySettingChange
	a.settingsUI.Themes = a.themeList
	a.settingsUI.ThemeIssues = a.themeIssues
	a.settingsUI.ImportTheme = a.importThemeDialog
	a.settingsUI.OpenThemesFolder = a.openThemesFolder
	a.settingsUI.ExportTheme = a.exportThemeDialog
	a.settingsUI.RemoveTheme = a.removeCustomTheme
	a.settingsUI.SetLanguage = func(tag string) {
		if a.running {
			mygo.App.SetLocale(tag)
		}
		a.settingsUI.Language = tag
		a.invalidate()
	}
	a.syncSettingsUI()
}

func (a *App) reloadThemes() {
	if a.themes == nil {
		return
	}
	a.themeList, a.themeIssues = a.themes.LoadAll()
	a.syncSettingsUI()
	a.invalidate()
}

func (a *App) openThemesFolder() {
	if a.themes == nil || a.themes.Dir == "" {
		return
	}
	_ = os.MkdirAll(a.themes.Dir, 0o755)
	if a.running {
		_ = mygo.Shell.OpenPath(a.themes.Dir)
	}
}

func (a *App) importThemeDialog() {
	if a.themes == nil || a.themes.Dir == "" || !a.running {
		return
	}
	win := a.mainWindow
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent: win,
			Title:  locales.ImportThemeTitle(),
			Filters: []mygo.FileFilter{{
				Name:       locales.Theme(),
				Extensions: []string{"json"},
			}},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		data, err := os.ReadFile(paths[0])
		if err != nil {
			a.onUI(func() { a.postNotice(err.Error(), nil) })
			return
		}
		plan, err := a.themes.InspectImport(data, filepath.Base(paths[0]))
		if err != nil {
			a.onUI(func() { a.postNotice(err.Error(), nil) })
			return
		}
		if _, err := a.themes.CommitImport(plan, true); err != nil {
			a.onUI(func() { a.postNotice(err.Error(), nil) })
			return
		}
		a.onUI(func() { a.reloadThemes() })
	}()
}

func (a *App) exportThemeDialog(id string) {
	if !a.running {
		return
	}
	var found *themes.Entry
	for i := range a.themeList {
		if a.themeList[i].Spec.ID == id {
			found = &a.themeList[i]
			break
		}
	}
	if found == nil {
		return
	}
	entry := *found
	win := a.mainWindow
	go func() {
		data, err := themes.Export(entry)
		if err != nil {
			a.onUI(func() { a.postNotice(err.Error(), nil) })
			return
		}
		dst, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent:      win,
			Title:       locales.ExportThemeTitle(),
			DefaultPath: entry.Spec.ID + themes.FileExtension,
			Filters: []mygo.FileFilter{{
				Name:       locales.Theme(),
				Extensions: []string{"json"},
			}},
		})
		if err != nil || dst == "" {
			return
		}
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			a.onUI(func() { a.postNotice(err.Error(), nil) })
		}
	}()
}

func (a *App) removeCustomTheme(id string) {
	if a.themes == nil {
		return
	}
	if err := a.themes.Remove(id); err != nil {
		a.postNotice(err.Error(), nil)
		return
	}
	a.reloadThemes()
}

func (a *App) syncSettingsUI() {
	a.settingsUI.Data = a.product.Data()
	a.settingsUI.Theme = a.themeSettings()
	a.settingsUI.Appearance = a.product.Appearance.Appearance
	a.settingsUI.Animate = a.product.Presentation.Motion
	a.settingsUI.Themes = a.themeList
	a.settingsUI.ThemeIssues = a.themeIssues
	if a.sysFonts == nil {
		a.sysFonts = ui.FontFamilies()
	}
	a.settingsUI.SystemFonts = a.sysFonts
}

func (a *App) applySettingChange(ch appsettings.Change) {
	if _, err := a.product.Apply(ch); err != nil {
		return
	}
	if a.running {
		mygo.Theme.SetSource(themeSource(a.product.Appearance.Appearance))
	}
	if a.product.Presentation.Motion {
		a.colors.Retarget(a.themeSettings().Semantic(), time.Now())
	} else {
		a.colors.Jump(a.themeSettings().Semantic())
	}
	a.syncWindowBG()
	for _, d := range a.openDocs {
		if d.engine != nil {
			d.engine.SetProgram(a.product.Program)
		}
	}
	a.syncSettingsUI()
	a.saveConfigSoon()
	a.invalidate()
}

func (a *App) settingsOverlay(c *ui.Context, semantic theme.Theme) {
	animate := a.animate(c)
	scale := components.UIFontSize(c)
	a.syncSettingsUI()

	backdrop := ui.Box(c).Key("settings-backdrop").Absolute().Fill().
		Background(semantic.Surface.Backdrop).
		AlignItems(ui.Center).Justify(ui.Center)
	if backdrop.Clicked() {
		a.settingsOpen = false
		a.invalidate()
		return
	}

	backdrop.Children(func() {
		spring := components.Settle(components.MotionPanel)
		panel := components.ElevatedSurface(
			ui.Column(c).Key("settings-panel").Width(700).MaxWidthPercent(90).Height(620).MaxHeightPercent(86).
				Clip().
				Transition(ui.ElementTransition{
					Animation: &spring,
					Enter:     &ui.Motion{Y: 16, Scale: 0.97, Opacity: 0},
					Exit:      &ui.Motion{Y: 10, Scale: 0.98, Opacity: 0},
				}),
			semantic, scale, components.PanelElevation,
		)
		_ = panel.Clicked()
		panel.Children(func() {
			// Header: segmented category tabs + close icon (zero explanatory prose).
			ui.Row(c).WidthPercent(100).Shrink(0).
				Padding(theme.Space12.DIPs(scale), theme.Space16.DIPs(scale)).
				AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
				tabs := []appsettings.Category{appsettings.Appearance, appsettings.Editor, appsettings.Keymap}
				opts := make([]components.SegmentOption, 0, len(tabs))
				for _, cat := range tabs {
					cat := cat
					opts = append(opts, components.SegmentOption{
						Key:      "tab-" + cat.Key(),
						Label:    cat.Title(),
						Selected: a.settingsTab == cat,
						Action: func() {
							a.settingsTab = cat
							a.invalidate()
						},
					})
				}
				components.Segmented{
					Key: "settings-tabs", Label: locales.Settings(),
					Options: opts, Animate: animate,
				}.View(c, semantic)

				components.IconButton{
					Key: "settings-close", Label: locales.Close(),
					Icon: components.IconClose.SVG(), Style: components.SubtleButton,
					Size: components.CompactButton, IconColor: semantic.Icon.Muted, Animate: animate,
					Action: func() { a.settingsOpen = false; a.invalidate() },
				}.View(c, semantic)
			})
			components.HorizontalDivider(c, semantic, components.VariantDivider)

			// Scrollable body reusing Incipit's exact settings controls.
			ui.Scroll(c).Key("settings-scroll").Grow(1).MinHeight(0).WidthPercent(100).Scrollbars(true).Children(func() {
				ui.Column(c).WidthPercent(100).Padding(theme.Space16.DIPs(scale)).Gap(theme.Space16.DIPs(scale)).Children(func() {
					if a.settingsTab == appsettings.Appearance {
						a.wallpaperSettingsCard(c, semantic, scale, animate)
					}
					for _, sec := range a.settingsUI.Sections("") {
						if sec.Category != a.settingsTab {
							continue
						}
						a.settingsUI.SectionView(c, semantic, sec.ID(), "")
					}
				})
			})
		})
	})
}

func (a *App) wallpaperSettingsCard(c *ui.Context, semantic theme.Theme, scale float32, animate bool) {
	ui.Column(c).Key("wallpaper-settings").WidthPercent(100).Gap(theme.Space08.DIPs(scale)).Children(func() {
		components.SectionHeader{Label: locales.VioletWallpaper()}.View(c, semantic)
		components.SettingGroup{
			Key: "wallpaper-group", Label: locales.VioletWallpaper(),
			Children: func() {
				fileName := ""
				if a.cfg.Background.Path != "" {
					fileName = filepath.Base(a.cfg.Background.Path)
				}
				components.SettingRow{
					Label:       locales.VioletWallpaper(),
					Description: fileName,
					Last:        a.cfg.Background.Path == "",
					Control: func() {
						ui.Row(c).AlignItems(ui.Center).Gap(theme.Space06.DIPs(scale)).Children(func() {
							components.Button{
								Key: "wall-choose", Label: locales.VioletChooseImage(),
								Style: components.FilledButton, Size: components.CompactButton,
								Animate: animate, Action: a.pickWallpaper,
							}.View(c, semantic)
							if a.cfg.Background.Path != "" {
								components.Button{
									Key: "wall-clear", Label: locales.VioletRemoveImage(),
									Style: components.SubtleButton, Size: components.CompactButton,
									Animate: animate, Action: func() { a.setWallpaper("") },
								}.View(c, semantic)
							}
						})
					},
				}.View(c, semantic)

				if a.cfg.Background.Path != "" {
					pct := int(a.cfg.Background.Opacity*100 + 0.5)
					components.SettingRow{
						Label: locales.VioletOpacity(),
						Last:  true,
						Control: func() {
							components.NumberField{
								Key: "wall-opacity", Label: locales.VioletOpacity(),
								Value:       fmt.Sprintf("%d%%", pct),
								CanDecrease: a.cfg.Background.Opacity > 0.06,
								CanIncrease: a.cfg.Background.Opacity < 0.84,
								Animate:     animate,
								Decrease:    func() { a.setWallpaperOpacity(a.cfg.Background.Opacity - 0.05) },
								Increase:    func() { a.setWallpaperOpacity(a.cfg.Background.Opacity + 0.05) },
							}.View(c, semantic)
						},
					}.View(c, semantic)
				}
			},
		}.View(c, semantic)
	})
}

func (a *App) noticesView(c *ui.Context, semantic theme.Theme) {
	if len(a.notices) == 0 {
		return
	}
	scale := components.UIFontSize(c)
	animate := a.animate(c)
	spring := components.Settle(components.MotionNormal)

	ui.Column(c).Key("notices").Absolute().Right(18).Bottom(18).
		AlignItems(ui.End).Gap(theme.Space08.DIPs(scale)).PassThrough().Children(func() {
		for _, n := range slices.Clone(a.notices) {
			item := n
			toast := components.ElevatedSurface(
				ui.Row(c).Key(fmt.Sprintf("notice-%d", item.id)).
					Padding(theme.Space08.DIPs(scale), theme.Space12.DIPs(scale)).
					AlignItems(ui.Center).Gap(theme.Space12.DIPs(scale)).
					Transition(ui.ElementTransition{
						Animation: &spring,
						Enter:     &ui.Motion{Y: 12, Opacity: 0},
						Exit:      &ui.Motion{Y: 8, Opacity: 0},
					}),
				semantic, scale, components.PopoverElevation,
			)
			toast.Children(func() {
				components.Label(c, strings.TrimSpace(item.text), theme.TextSmall, semantic.Text.Default).SingleLine()
				if item.action != nil {
					act := item.action
					components.Button{
						Key: fmt.Sprintf("notice-act-%d", item.id), Label: act.label,
						Style: components.PrimaryButton, Size: components.CompactButton, Animate: animate,
						Action: func() {
							a.dismissNotice(item.id)
							act.run()
						},
					}.View(c, semantic)
				}
				components.IconButton{
					Key: fmt.Sprintf("notice-x-%d", item.id), Label: locales.Close(),
					Icon: components.IconClose.SVG(), Style: components.SubtleButton,
					Size: components.CompactButton, IconColor: semantic.Icon.Muted, Animate: animate,
					Action: func() { a.dismissNotice(item.id) },
				}.View(c, semantic)
			})
		}
	})
}
