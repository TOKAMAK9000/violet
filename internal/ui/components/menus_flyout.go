package components

import (
	"github.com/caelyreth/incipit/internal/ui/theme"
	"github.com/ekesti/etch/kit/overlay"
	"github.com/ekesti/etch/sys/input"
	"github.com/ekesti/etch/ui"
)

const (
	menuOverMaterial = 0.85
	menuText         = 13
)

func (m *Menu) overlayItems(rev *ui.State[uint64]) []overlay.MenuItem {
	if m == nil {
		return nil
	}
	out := make([]overlay.MenuItem, 0, len(m.items))
	for _, e := range m.items {
		if e.isSep {
			out = append(out, overlay.MenuItem{Kind: overlay.MenuSeparator})
			continue
		}
		sel := e.onSelect
		if sel != nil && rev != nil {
			fn := sel
			sel = func() {
				fn()
				rev.Set(rev.Peek() + 1)
			}
		}
		item := overlay.MenuItem{
			ID:       e.id,
			Label:    e.label,
			Shortcut: e.accelerator,
			Disabled: e.disabled,
			Checked:  e.checked,
			Data:     e,
			OnSelect: sel,
		}
		if e.palette {
			item.Kind = overlay.MenuGroup
			item.GroupLabel = e.label
		} else if e.submenu != nil {
			item.Kind = overlay.MenuSubmenu
			item.Children = e.submenu.overlayItems(rev)
		} else if e.radio {
			item.Kind = overlay.MenuRadio
		} else if e.checked {
			item.Kind = overlay.MenuCheckbox
		}
		out = append(out, item)
	}
	return out
}

func renderIncipitMenuContainer(c *ui.Ctx, h ui.Handle, st ui.PresenceState, semantic theme.Theme, scale float32) {
	controls := theme.DefaultControls.Scaled(scale)
	inset := theme.Space04.DIPs(scale) + 1
	ink := semantic.Text.Default
	rim := ink.WithAlpha(0.1)
	ElevatedSurface(h, semantic, scale, PopoverElevation).
		Align(ui.AlignStart, ui.AlignStretch).
		Radius(controls.PanelRadius).
		PadAll(inset).
		Border(ui.Border{Width: Rim, Color: rim}).
		Shadow(ui.Shadow{OffsetY: 4 * scale / theme.DefaultUIFontSize, Blur: 14 * scale / theme.DefaultUIFontSize, Color: ui.RGBA(0, 0, 0, 0.2)}).
		BindOpacity(st.Progress)
}

func renderIncipitMenuItem(c *ui.Ctx, h ui.Handle, it overlay.MenuItem, st overlay.MenuRenderItemState, semantic theme.Theme, scale float32, onClose func()) {
	controls := theme.DefaultControls.Scaled(scale)
	inset := theme.Space04.DIPs(scale) + 1
	size := menuText * scale / theme.DefaultUIFontSize
	line := theme.RowTitle.LineHeight(scale)
	padY := theme.Space02.DIPs(scale)
	padX := 8 * scale / theme.DefaultUIFontSize
	ink := semantic.Text.Default
	rule := ink.WithAlpha(0.12)
	wash := ink.WithAlpha(0.10)

	if it.Kind == overlay.MenuSeparator {
		h.H(ui.Px(1)).AlignSelf(ui.AlignStretch).PadXY(0, padY).Bg(rule)
		return
	}
	var entry *MenuEntry
	if e, ok := it.Data.(*MenuEntry); ok {
		entry = e
	}
	if it.Kind == overlay.MenuGroup && entry != nil && entry.palette && entry.submenu != nil {
		swatchSz := 16 * scale / theme.DefaultUIFontSize
		ringSz := swatchSz + 4*scale/theme.DefaultUIFontSize
		gap := 6 * scale / theme.DefaultUIFontSize
		h.PadXY(padX, padY).Align(ui.AlignStart, ui.AlignCenter).Gap(gap).Body(func() {
			for i, sw := range entry.submenu.items {
				sw := sw
				ui.Key(c, i, func() {
					var swStates input.AccessStates
					swStates |= input.AccessFocusable
					if sw.checked {
						swStates |= input.AccessChecked
					}
					outer := ui.Box(c).Size(ui.Px(ringSz), ui.Px(ringSz)).Radius(ringSz / 2).
						Align(ui.AlignCenter, ui.AlignCenter).Cursor(input.CursorPointer).
						Access(ui.Access{
							Role:    input.RoleRadio,
							Label:   sw.label,
							States:  swStates,
							Actions: input.ActionPress,
						}).
						OnClick(func(*ui.InputEvent) {
							if sw.onSelect != nil {
								sw.onSelect()
							}
							if onClose != nil {
								onClose()
							}
						})
					if sw.checked {
						outer.Border(ui.Border{Width: 1.5, Color: semantic.Accent.Foreground})
					} else {
						outer.HoverBg(wash)
					}
					outer.Body(func() {
						ui.Box(c).Size(ui.Px(swatchSz), ui.Px(swatchSz)).Radius(swatchSz / 2).
							Bg(sw.swatch).PassThrough()
					})
				})
			}
		})
		return
	}
	if entry != nil && entry.danger {
		ink = semantic.Status.Danger.Foreground
	}
	h = h.AlignSelf(ui.AlignStretch).Radius(controls.PanelRadius - inset).PadXY(padX, padY).
		Align(ui.AlignStart, ui.AlignCenter).Gap(theme.Space06.DIPs(scale)).
		LookTransition(LookSpec(true))
	if st.Disabled {
		h = h.Opacity(DisabledOpacity)
	} else {
		if st.Highlighted || st.Focused {
			h = h.Bg(wash)
		} else {
			h = h.HoverBg(wash)
		}
	}
	h.Body(func() {
		iconSize := 14 * scale / theme.DefaultUIFontSize
		if entry != nil && entry.icon != nil {
			col := semantic.Icon.Default
			if entry.danger {
				col = semantic.Status.Danger.Foreground
			}
			if entry.icon.HasInk {
				col = entry.icon.Ink
			}
			Icon(c, entry.icon.Name.SVG(), iconSize, col).Shrink(0)
		} else if it.Checked {
			Icon(c, IconCheck.SVG(), iconSize, semantic.Accent.Foreground).Shrink(0)
		}
		ui.Text(c, it.Label, ui.TextStyle{
			Family:     theme.UIFontFamily,
			Size:       size,
			LineHeight: line / max(size, 1),
		}).Fg(ink).NoWrap(true).Shrink(0)
		if it.Shortcut != "" || it.Kind == overlay.MenuSubmenu {
			ui.Box(c).W(ui.Flex(1)).MinW(ui.Px(theme.Space06.DIPs(scale)))
		}
		if it.Shortcut != "" {
			CenteredLabel(c, it.Shortcut, theme.TextXSmall, semantic.Text.Muted).Shrink(0)
		}
		if it.Kind == overlay.MenuSubmenu {
			Icon(c, IconChevronRight.SVG(), 12*scale/theme.DefaultUIFontSize, semantic.Icon.Muted).Shrink(0)
		}
	})
}
