package window

import (
	"github.com/caelyreth/incipit/internal/app/keymap"
	appsettings "github.com/caelyreth/incipit/internal/app/settings"
	"github.com/caelyreth/incipit/internal/editor/policies/spelling"
	"github.com/caelyreth/incipit/internal/editor/policy"
	"github.com/ekesti/etch/sys/menu"
)

// systemSpelling adapts the host OS spelling checker when Etch exposes one.
type systemSpelling struct{}

func (systemSpelling) Check(string, bool) []spelling.Issue { return nil }

func (systemSpelling) Correction(string, int, int) string { return "" }

func spellingAvailable() bool { return false }

func spellingGuesses(string) []string { return nil }

func spellingPredict(string, int, func(string)) {}

// useSystemSpelling attaches the system spellchecker when available, before any
// program is compiled.
func useSystemSpelling() {
	if spellingAvailable() {
		spelling.Use(systemSpelling{})
	}
}

// The spelling options Edit › Spelling and Grammar turns on and off, as
// the system's apps keep them there; Settings shows them too.
var (
	checkSpellingKey   = policy.EnabledKey(spelling.ID)
	checkGrammarKey    = spelling.ID + ".grammar"
	correctSpellingKey = spelling.ID + ".correct"
	predictSpellingKey = spelling.ID + ".predict"
)

// spellingMenu returns Edit's Spelling and Grammar submenu when supported.
func (a *AppState) spellingMenu(func(keymap.CommandID) *menu.MenuItem) []*menu.MenuItem {
	return nil
}

// optionOn is whether a policy's bool option is on, its default where
// the person has not set it.
func (a *AppState) optionOn(key string) bool {
	if v, ok := a.Product.Policy[key].(bool); ok {
		return v
	}
	for _, p := range a.Product.Program.Catalog().Policies {
		for _, o := range p.Options {
			if o.Key == key {
				on, _ := o.Default.(bool)
				return on
			}
		}
	}
	return false
}

// toggleOption turns a policy's bool option over, as Settings does.
func (a *AppState) toggleOption(key string) {
	a.Settings.Apply(appsettings.SetOption(key, !a.optionOn(key)))
}
