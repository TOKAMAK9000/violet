package components

import (
	"testing"
	"time"

	"github.com/caelyreth/incipit/internal/ui/theme"
	"github.com/ekesti/etch/ui"
	"github.com/ekesti/etch/ui/uitest"
)

func TestButtonsUseSourceGeometryAndActions(t *testing.T) {
	t.Parallel()
	settings := theme.DefaultSettings()
	semantic := settings.Semantic()
	var clicked []string
	tv, err := uitest.NewTestView(func(c *ui.Ctx) {
		theme.Provide(c, settings, semantic, func() {
			ui.Col(c).Gap(8).Body(func() {
				Button{
					Key: "medium", Label: "Medium",
					Action: func() { clicked = append(clicked, "medium") },
				}.View(c, semantic)
				Button{
					Key: "compact", Label: "Compact", Size: CompactButton, Style: SubtleButton,
					Action: func() { clicked = append(clicked, "compact") },
				}.View(c, semantic)
			})
		})
	}, uitest.TestViewOptions{Width: 400, Height: 160, Scale: 1, Backend: "software"})
	if err != nil {
		t.Fatal(err)
	}
	defer tv.Close()

	tv.StepFrame(16 * time.Millisecond)
	medium, ok := tv.FindByText("Medium")
	if !ok || float32(medium.Bounds.H) != theme.DefaultControls.Height {
		t.Fatalf("medium button = %#v, %v (want H=%v)", medium, ok, theme.DefaultControls.Height)
	}
	compact, ok := tv.FindByText("Compact")
	if !ok || float32(compact.Bounds.H) != theme.DefaultControls.InlineHeight {
		t.Fatalf("compact button = %#v, %v (want H=%v)", compact, ok, theme.DefaultControls.InlineHeight)
	}
	tv.Click(medium)
	tv.Click(compact)
	if len(clicked) != 2 || clicked[0] != "medium" || clicked[1] != "compact" {
		t.Fatalf("actions = %#v", clicked)
	}
}

func TestDisabledButtonDoesNotAct(t *testing.T) {
	t.Parallel()
	settings := theme.DefaultSettings()
	semantic := settings.Semantic()
	acted := false
	tv, err := uitest.NewTestView(func(c *ui.Ctx) {
		theme.Provide(c, settings, semantic, func() {
			Button{
				Key: "disabled", Label: "Disabled", Disabled: true,
				Action: func() { acted = true },
			}.View(c, semantic)
		})
	}, uitest.TestViewOptions{Width: 300, Height: 100, Scale: 1, Backend: "software"})
	if err != nil {
		t.Fatal(err)
	}
	defer tv.Close()

	tv.StepFrame(16 * time.Millisecond)
	tv.Click(tv.MustFindByText(t, "Disabled"))
	if acted {
		t.Fatal("disabled button ran its action")
	}
}

// A button with no words of its own takes a hint naming it and its key,
// once the pointer rests; one whose words say it takes none.
func TestOnlyWordlessButtonsTakeHints(t *testing.T) {
	t.Parallel()
	settings := theme.DefaultSettings()
	semantic := settings.Semantic()
	tv, err := uitest.NewTestView(func(c *ui.Ctx) {
		theme.Provide(c, settings, semantic, func() {
			ui.Box(c).Fill().PadAll(20).Body(func() {
				ui.Row(c).Gap(40).Body(func() {
					IconButton{Key: "bold", Label: "Bold", Binding: "⌘B", Icon: IconClose.SVG()}.View(c, semantic)
					Button{Key: "save", Label: "Save"}.View(c, semantic)
				})
			})
		})
	}, uitest.TestViewOptions{Width: 320, Height: 140, Scale: 1, Backend: "software"})
	if err != nil {
		t.Fatal(err)
	}
	defer tv.Close()

	tv.StepFrame(16 * time.Millisecond)
	for _, probe := range []struct {
		name string
		hint bool
	}{{"Bold", true}, {"Save", false}} {
		node := tv.MustFindByText(t, probe.name)
		tv.Hover(node)
		for elapsed := time.Duration(0); elapsed < time.Second; elapsed += 16 * time.Millisecond {
			tv.StepFrame(16 * time.Millisecond)
		}
		tv.StepFrame(16 * time.Millisecond)
		_, got := tv.FindByText("⌘B")
		if got != probe.hint {
			t.Fatalf("%s hint shown %v, want %v", probe.name, got, probe.hint)
		}
		tv.MoveTo(0, 0)
		for elapsed := time.Duration(0); elapsed < time.Second; elapsed += 16 * time.Millisecond {
			tv.StepFrame(16 * time.Millisecond)
		}
		tv.StepFrame(16 * time.Millisecond)
	}
}

func TestSwitchToggles(t *testing.T) {
	t.Parallel()
	settings := theme.DefaultSettings()
	semantic := settings.Semantic()
	selected := false
	tv, err := uitest.NewTestView(func(c *ui.Ctx) {
		theme.Provide(c, settings, semantic, func() {
			Switch{
				Key: "switch", Label: "Enable pairs", Selected: selected,
				Action: func(value bool) { selected = value },
			}.View(c, semantic)
		})
	}, uitest.TestViewOptions{Width: 200, Height: 80, Scale: 1, Backend: "software"})
	if err != nil {
		t.Fatal(err)
	}
	defer tv.Close()

	tv.StepFrame(16 * time.Millisecond)
	n := tv.MustFindByText(t, "Enable pairs")
	tv.Click(n)
	if !selected {
		t.Fatal("switch did not report its new value")
	}
}
