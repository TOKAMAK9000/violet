package components

import (
	"testing"
	"time"

	"github.com/caelyreth/incipit/internal/ui/theme"
	"github.com/ekesti/etch/sys/input"
	"github.com/ekesti/etch/ui"
	"github.com/ekesti/etch/ui/uitest"
)

func TestTextFieldAutoFocusAndClearPreserveTextInput(t *testing.T) {
	t.Parallel()
	settings := theme.DefaultSettings()
	semantic := settings.Semantic()
	value := "hello"
	tv, err := uitest.NewTestView(func(c *ui.Ctx) {
		theme.Provide(c, settings, semantic, func() {
			TextField{
				Key:       "test-field",
				Label:     "Test field",
				Value:     &value,
				ClearIcon: IconClose.SVG(),
				AutoFocus: true,
			}.View(c, semantic)
		})
	}, uitest.TestViewOptions{Width: 320, Height: 80, Scale: 1, Backend: "software"})
	if err != nil {
		t.Fatal(err)
	}
	defer tv.Close()

	tv.StepFrame(16 * time.Millisecond)
	if !tv.TextInputState().Active {
		t.Fatal("text field did not receive initial text-input focus")
	}
	tv.Click(tv.MustFindByText(t, "Clear"))
	tv.StepFrame(16 * time.Millisecond)
	if value != "" {
		t.Fatalf("clear value = %q", value)
	}
	if !tv.TextInputState().Active {
		t.Fatal("clear removed text-input focus")
	}
	tv.PressKey(input.KeyZ, input.ModSuper)
	tv.StepFrame(16 * time.Millisecond)
	if value != "hello" {
		t.Fatalf("undo did not restore the cleared value: %q", value)
	}
	tv.PressKey(input.KeyZ, input.ModSuper|input.ModShift)
	tv.StepFrame(16 * time.Millisecond)
	if value != "" {
		t.Fatalf("redo did not clear the value: %q", value)
	}
}
