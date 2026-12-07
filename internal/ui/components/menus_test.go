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
	m.Item("Open", func() { clicked = true }).ID("open").Shortcut(sysinput.ModSuper, sysinput.KeyO)
	m.Separator()
	m.Item("Flag", nil).Checked(true)
	m.Item("Mode", nil).Radio(true)
	m.Submenu("More", func(sub *Menu) {
		sub.Item("Inner", nil).Disabled(true)
	})
	m.Palette("Color", func(pal *Menu) {
		pal.Item("Red", nil).Swatch(ui.Hex(0xEF4444)).Checked(true)
	})

	sm := m.sysMenu(nil)
	items := sm.Items()
	if len(items) != 6 {
		t.Fatalf("sysMenu items len = %d, want 6", len(items))
	}
	if items[0].Label != "Open" || items[0].Accelerator != "Super+o" {
		t.Fatalf("item 0 = %+v, want Open Super+o", items[0])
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
	if items[4].Type != sysmenu.MenuItemSubmenu || len(items[4].Submenu) != 1 || !items[4].Submenu[0].Disabled {
		t.Fatalf("item 4 = %+v, want submenu with 1 disabled item", items[4])
	}
	if !items[5].Palette || len(items[5].Submenu) != 1 || items[5].Submenu[0].Swatch != "#ef4444" {
		t.Fatalf("item 5 = %+v, want palette with #ef4444 swatch", items[5])
	}
}
