package components

import (
	"fmt"
	"math"
	"runtime"
	"strings"

	"github.com/caelyreth/incipit/internal/app/keymap"
	"github.com/caelyreth/incipit/internal/ui/theme"
	"github.com/ekesti/etch"
	"github.com/ekesti/etch/gfx/geom"
	"github.com/ekesti/etch/kit/overlay"
	"github.com/ekesti/etch/sys/input"
	sysmenu "github.com/ekesti/etch/sys/menu"
	"github.com/ekesti/etch/ui"
)

const (
	menuOverMaterial = 0.85
	menuText         = 13
)

// MenuPresentation selects between OS-native menus (macOS) and Incipit's
// raised hairline flyout menus.
type MenuPresentation uint8

const (
	SystemMenus MenuPresentation = iota
	FlyoutMenus
)

var menuStyleKey = ui.NewContext(menuStyleConfig{presentation: SystemMenus})

type menuStyleConfig struct {
	presentation MenuPresentation
	semantic     theme.Theme
	scale        float32
}

// Menus binds Incipit's popup menu presentation and theme styling onto c for
// descendant flyout and context menus within body (or updates the active view config).
func Menus(c *ui.Ctx, semantic theme.Theme, drawn bool, body ...func()) {
	presentation := menuPresentation
	if drawn {
		presentation = FlyoutMenus
	}
	cfg := menuStyleConfig{
		presentation: presentation,
		semantic:     semantic,
		scale:        UIFontSize(c),
	}
	if len(body) > 0 && body[0] != nil {
		ui.Provide(c, menuStyleKey, cfg, body[0])
	}
}

// Menu collects items and separators to present in an Incipit flyout or context menu.
type Menu struct {
	items []*MenuEntry
}

// MenuEntry describes a single item, checkbox, radio, swatch palette, separator, or submenu in a Menu.
type MenuEntry struct {
	id          string
	label       string
	accelerator string
	nativeAccel string
	disabled    bool
	checked     bool
	radio       bool
	danger      bool
	palette     bool
	hasSwatch   bool
	swatch      ui.Color
	isSep       bool
	icon        *MenuIcon
	onSelect    func()
	submenu     *Menu
}

// Item appends a clickable menu entry and returns it for optional configuration.
func (m *Menu) Item(label string, onSelect func()) *MenuEntry {
	e := &MenuEntry{label: label, onSelect: onSelect}
	m.items = append(m.items, e)
	return e
}

// Submenu appends a cascading submenu entry populated by build.
func (m *Menu) Submenu(label string, build func(*Menu)) *MenuEntry {
	e := &MenuEntry{label: label}
	e.Submenu(build)
	m.items = append(m.items, e)
	return e
}

// Palette appends a horizontal row of clickable swatch entries populated by build.
func (m *Menu) Palette(label string, build func(*Menu)) *MenuEntry {
	e := &MenuEntry{label: label, palette: true}
	if build != nil {
		sub := &Menu{}
		build(sub)
		e.submenu = sub
	}
	m.items = append(m.items, e)
	return e
}

// Separator appends a visual separator rule to the menu.
func (m *Menu) Separator() {
	m.items = append(m.items, &MenuEntry{isSep: true})
}

// EditItems appends standard Cut, Copy, Paste, and Select All entries backed by overlay.EditMenuItems.
func (m *Menu) EditItems(enabled func(cmd string) bool, run func(cmd string)) {
	for _, it := range overlay.EditMenuItems(enabled, run) {
		m.Item(it.Label, it.OnSelect).Disabled(it.Disabled).Accelerator(it.Shortcut)
	}
}

func (e *MenuEntry) ID(id string) *MenuEntry         { e.id = id; return e }
func (e *MenuEntry) Disabled(v bool) *MenuEntry       { e.disabled = v; return e }
func (e *MenuEntry) Checked(v bool) *MenuEntry        { e.checked = v; return e }
func (e *MenuEntry) Radio(v bool) *MenuEntry          { e.radio = true; e.checked = v; return e }
func (e *MenuEntry) Danger() *MenuEntry               { e.danger = true; return e }
func (e *MenuEntry) Swatch(col ui.Color) *MenuEntry  { e.hasSwatch = true; e.swatch = col; return e }
func (e *MenuEntry) Accelerator(a string) *MenuEntry {
	e.accelerator = a
	if strings.Contains(a, "+") {
		e.nativeAccel = a
	}
	return e
}

func formatNativeAccel(mods input.Modifiers, key input.Key) string {
	name, ok := key.Name()
	if !ok || name == "" {
		return ""
	}
	var parts []string
	if mods&input.ModSuper != 0 {
		parts = append(parts, "Super")
	}
	if mods&input.ModCtrl != 0 {
		parts = append(parts, "Ctrl")
	}
	if mods&input.ModAlt != 0 {
		parts = append(parts, "Alt")
	}
	if mods&input.ModShift != 0 {
		parts = append(parts, "Shift")
	}
	parts = append(parts, name)
	return strings.Join(parts, "+")
}

// Shortcut formats mods and key according to Incipit's platform keymap conventions.
func (e *MenuEntry) Shortcut(mods input.Modifiers, key input.Key) *MenuEntry {
	nm := keymap.NormalizeModifiers(mods, keymap.PlatformCurrent)
	if key != 0 {
		e.nativeAccel = formatNativeAccel(mods, key)
		if name, ok := key.Name(); ok {
			e.accelerator = keymap.Spell(keymap.NewChord(name, nm), keymap.PlatformCurrent)
		}
		return e
	}
	if nm != 0 {
		caps := keymap.Keycaps(keymap.NewChord("", nm), keymap.PlatformCurrent)
		if len(caps) > 1 {
			modsOnly := caps[:len(caps)-1]
			if runtime.GOOS == "darwin" {
				e.accelerator = strings.Join(modsOnly, "")
			} else {
				e.accelerator = strings.Join(modsOnly, "+")
			}
		}
	}
	return e
}
func (e *MenuEntry) Icon(ic *MenuIcon) *MenuEntry     { e.icon = ic; return e }
func (e *MenuEntry) Submenu(build func(*Menu)) *MenuEntry {
	if build != nil {
		sub := &Menu{}
		build(sub)
		e.submenu = sub
	}
	return e
}

// MenuItem attaches icon n to entry and returns it for fluent chaining.
func MenuItem(e *MenuEntry, n IconName) *MenuEntry {
	return AssignMenuIcon(e, n)
}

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

type contextMenuSlot struct {
	open          *ui.State[bool]
	rev           *ui.State[uint64]
	items         []overlay.MenuItem
	triggerBounds geom.RectF
}

func colorHexCSS(c ui.Color) string {
	r := uint8(math.Round(float64(max(0, min(1, c.R))) * 255))
	g := uint8(math.Round(float64(max(0, min(1, c.G))) * 255))
	b := uint8(math.Round(float64(max(0, min(1, c.B))) * 255))
	a := uint8(math.Round(float64(max(0, min(1, c.A))) * 255))
	if a == 255 {
		return fmt.Sprintf("#%02x%02x%02x", r, g, b)
	}
	return fmt.Sprintf("#%02x%02x%02x%02x", r, g, b, a)
}

func (m *Menu) sysItems(rev *ui.State[uint64]) []*sysmenu.MenuItem {
	if m == nil {
		return nil
	}
	out := make([]*sysmenu.MenuItem, 0, len(m.items))
	for _, e := range m.items {
		if e.isSep {
			out = append(out, sysmenu.Separator())
			continue
		}
		var click func(*sysmenu.MenuItem, *etch.Window)
		if e.onSelect != nil {
			fn := e.onSelect
			click = func(*sysmenu.MenuItem, *etch.Window) {
				fn()
				if rev != nil {
					rev.Set(rev.Peek() + 1)
				}
			}
		}
		it := &sysmenu.MenuItem{
			ID:          e.id,
			Label:       e.label,
			Accelerator: e.nativeAccel,
			Disabled:    e.disabled,
			Checked:     e.checked,
			Click:       click,
		}
		if e.hasSwatch {
			it.Swatch = colorHexCSS(e.swatch)
		}
		switch {
		case e.palette && e.submenu != nil:
			it.Palette = true
			it.Submenu = e.submenu.sysItems(rev)
		case e.submenu != nil:
			it.Type = sysmenu.MenuItemSubmenu
			it.Submenu = e.submenu.sysItems(rev)
		case e.radio:
			it.Type = sysmenu.MenuItemRadio
		case e.checked:
			it.Type = sysmenu.MenuItemCheckbox
		}
		out = append(out, it)
	}
	return out
}

func (m *Menu) sysMenu(rev *ui.State[uint64]) *sysmenu.Menu {
	return sysmenu.NewMenu(m.sysItems(rev))
}

// ContextMenuOpts configures AttachContextMenu.
type ContextMenuOpts struct {
	Focusable *bool
}

// AttachMenu renders a clickable button trigger wrapped in an overlay.Menu built lazily via build.
func AttachMenu(c *ui.Ctx, semantic theme.Theme, label string, build func(*Menu), renderTrigger func(c *ui.Ctx, h ui.Handle, open bool, toggle func())) {
	cfg := ui.Read(c, menuStyleKey)
	scale := UIFontSize(c)
	surf := c.Surface()
	slot := ui.Use(c, func() *contextMenuSlot {
		return &contextMenuSlot{
			open: ui.NewState(false),
			rev:  ui.NewState(uint64(0)),
		}
	})
	slot.rev.Get(c)
	if slot.open.Get(c) {
		var m Menu
		if build != nil {
			build(&m)
		}
		slot.items = m.overlayItems(slot.rev)
	}
	closeMenu := func() { slot.open.Set(false) }
	toggle := func() {
		if cfg.presentation == SystemMenus && surf != nil && build != nil {
			var m Menu
			build(&m)
			if surf.PopupMenu(m.sysMenu(slot.rev), slot.triggerBounds.X, slot.triggerBounds.Y+slot.triggerBounds.H) {
				return
			}
		}
		slot.open.Set(!slot.open.Peek())
	}
	overlay.Menu(c, slot.open, slot.items,
		func(c *ui.Ctx, h ui.Handle, opened bool) {
			h.OnLayout(func(bounds, _ geom.RectF) {
				slot.triggerBounds = bounds
			})
			if renderTrigger != nil {
				renderTrigger(c, h, opened, toggle)
			}
		},
		func(c *ui.Ctx, h ui.Handle, it overlay.MenuItem, st overlay.MenuRenderItemState) {
			renderIncipitMenuItem(c, h, it, st, semantic, scale, closeMenu)
		},
		overlay.MenuOpts{
			Label:      label,
			ZOrder:     240,
			Transition: PopoverTransition(scale, true),
			RenderContainer: func(c *ui.Ctx, h ui.Handle, st ui.PresenceState) {
				renderIncipitMenuContainer(c, h, st, semantic, scale)
			},
		},
	)
}

// AttachContextMenu renders target wrapped in an overlay.ContextMenu built lazily via build.
func AttachContextMenu(c *ui.Ctx, semantic theme.Theme, label string, build func(*Menu), renderTarget func(c *ui.Ctx, h ui.Handle), opts ...ContextMenuOpts) {
	cfg := ui.Read(c, menuStyleKey)
	scale := UIFontSize(c)
	surf := c.Surface()
	slot := ui.Use(c, func() *contextMenuSlot {
		return &contextMenuSlot{
			open: ui.NewState(false),
			rev:  ui.NewState(uint64(0)),
		}
	})
	slot.rev.Get(c)
	if slot.open.Get(c) {
		var m Menu
		if build != nil {
			build(&m)
		}
		slot.items = m.overlayItems(slot.rev)
	}
	var focusable *bool
	if len(opts) > 0 && opts[0].Focusable != nil {
		focusable = opts[0].Focusable
	}
	var onNativeOpen func(x, y float32) bool
	if cfg.presentation == SystemMenus && surf != nil && build != nil {
		onNativeOpen = func(x, y float32) bool {
			var m Menu
			build(&m)
			return surf.PopupMenu(m.sysMenu(slot.rev), float64(x), float64(y))
		}
	}
	closeMenu := func() { slot.open.Set(false) }
	overlay.ContextMenu(c, slot.items, renderTarget,
		func(c *ui.Ctx, h ui.Handle, it overlay.MenuItem, st overlay.MenuRenderItemState) {
			renderIncipitMenuItem(c, h, it, st, semantic, scale, closeMenu)
		},
		overlay.ContextMenuOpts{
			Open:         slot.open,
			Focusable:    focusable,
			Label:        label,
			ZOrder:       240,
			OnNativeOpen: onNativeOpen,
			Transition:   PopoverTransition(scale, true),
			RenderContainer: func(c *ui.Ctx, h ui.Handle, st ui.PresenceState) {
				renderIncipitMenuContainer(c, h, st, semantic, scale)
			},
		},
	)
}
