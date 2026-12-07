package window

import (
	"testing"

	"github.com/caelyreth/incipit/internal/app/keymap"
	"github.com/caelyreth/incipit/internal/app/phrases"
	syslocale "github.com/ekesti/etch/sys/locale"
	"github.com/ekesti/etch/sys/menu"
)

// TestTheMenuBarSpeaksALanguageChosenWhileRunning verifies that switching the
// active locale updates all command labels in the rebuilt application menu bar.
func TestTheMenuBarSpeaksALanguageChosenWhileRunning(t *testing.T) {
	_ = syslocale.SetDevOverride("en")
	t.Cleanup(func() { _ = syslocale.SetDevOverride("") })

	app, err := NewAppState()
	if err != nil {
		t.Fatal(err)
	}
	app.MainMenu()
	english := map[string]string{}
	for _, c := range keymap.Declared(app.Product.Program.Catalog()) {
		english[string(c.ID)] = c.Label()
	}

	if err := syslocale.SetDevOverride("ja"); err != nil {
		t.Fatal(err)
	}
	m := app.MainMenu()
	app.syncMenu()
	checked := 0
	var walk func([]*menu.MenuItem)
	walk = func(items []*menu.MenuItem) {
		for _, it := range items {
			walk(it.Submenu)
			command, ok := app.Product.Keymap.Command(keymap.CommandID(it.ID))
			if !ok {
				continue
			}
			checked++
			want := app.commandState(command.ID, phrases.Text(command.Words)).Label
			if (it.Label != want && it.Label != want+"…") || it.Label == english[it.ID] {
				t.Errorf("%s reads %q in Japanese, not %q", it.ID, it.Label, want)
			}
		}
	}
	walk(m.Items())
	if checked < 20 {
		t.Fatalf("only %d of the menu's items are commands", checked)
	}
}
