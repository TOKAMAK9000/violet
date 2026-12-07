package components

import (
	"testing"

	sysinput "github.com/ekesti/etch/sys/input"
	sysmenu "github.com/ekesti/etch/sys/menu"
	"github.com/ekesti/etch/ui"
)

func TestMenuSysMenuConversion(t *testing.T) {
	t.Parallel()
	var m Menu
	clicked := false
	m.Item("Open", func() { clicked = true }).ID("open").Shortcut(sysinput.ModSuper, sysinput.KeyO).Icon(IconPin.MenuIcon())
	m.Separator()
	m.Item("Flag", nil).Checked(true)
	m.Item("Mode", nil).Radio(true)
	m.Submenu("More", func(sub *Menu) {
		sub.Item("Inner", nil).Disabled(true).Icon(IconFolder.TintedMenuIcon(ui.Hex(0x3B82F6)))
	})
	m.Palette("Color", func(pal *Menu) {
		pal.Item("Red", nil).Swatch(ui.Hex(0xEF4444)).Radio(true)
	})

	sm := m.sysMenu(nil)
	items := sm.Items()
	if len(items) != 6 {
		t.Fatalf("sysMenu items len = %d, want 6", len(items))
	}
	if items[0].Label != "Open" || items[0].Accelerator != "Super+o" || items[0].Icon == nil {
		t.Fatalf("item 0 = %+v, want Open Super+o with Icon", items[0])
	}
	if items[0].Icon != nativeMenuIcon(IconPin.MenuIcon()) {
		t.Fatal("expected nativeMenuIcon to reuse cached template icon")
	}
	items[0].Click(items[0], nil)
	if !clicked {
		t.Fatal("expected item 0 Click to invoke onSelect")
	}
	if items[1].Type != sysmenu.MenuItemSeparator {
		t.Fatalf("item 1 type = %q, want separator", items[1].Type)
	}
	if items[2].Type != sysmenu.MenuItemCheckbox || !items[2].Checked {
		t.Fatalf("item 2 = %+v, want checked checkbox", items[2])
	}
	if items[3].Type != sysmenu.MenuItemRadio || !items[3].Checked {
		t.Fatalf("item 3 = %+v, want checked radio", items[3])
	}
	if items[4].Type != sysmenu.MenuItemSubmenu || len(items[4].Submenu) != 1 || !items[4].Submenu[0].Disabled || items[4].Submenu[0].Icon == nil {
		t.Fatalf("item 4 = %+v, want submenu with 1 disabled item and Icon", items[4])
	}
	if items[5].Type != sysmenu.MenuItemSubmenu || !items[5].Palette || len(items[5].Submenu) != 1 {
		t.Fatalf("item 5 = %+v, want MenuItemSubmenu + Palette=true with 1 swatch", items[5])
	}
	sw := items[5].Submenu[0]
	if sw.Swatch != "#ef4444" || sw.Type != sysmenu.MenuItemRadio || !sw.Checked {
		t.Fatalf("swatch 0 = %+v, want #ef4444 checked radio", sw)
	}
}

func TestMenuCallbacksBumpReactiveRevision(t *testing.T) {
	t.Parallel()
	rev := ui.NewState(uint64(0))
	var m Menu
	clicks := 0
	m.Item("Select", func() { clicks++ })

	items := m.overlayItems(rev)
	if len(items) != 1 || items[0].OnSelect == nil {
		t.Fatalf("overlayItems = %+v", items)
	}
	items[0].OnSelect()
	if clicks != 1 || rev.Peek() != 1 {
		t.Fatalf("after overlay OnSelect: clicks=%d rev=%d", clicks, rev.Peek())
	}

	sm := m.sysMenu(rev)
	sItems := sm.Items()
	if len(sItems) != 1 || sItems[0].Click == nil {
		t.Fatalf("sysItems = %+v", sItems)
	}
	sItems[0].Click(sItems[0], nil)
	if clicks != 2 || rev.Peek() != 2 {
		t.Fatalf("after sysMenu Click: clicks=%d rev=%d", clicks, rev.Peek())
	}
}
