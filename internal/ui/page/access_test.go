package page

import (
	"testing"
	"time"

	"github.com/caelyreth/incipit/internal/editor/vocab"
	"github.com/ekesti/etch/sys/input"
	"github.com/ekesti/etch/ui"
)

// Assistive technology sees the page's units with their semantic roles,
// names and values, while the text field remains the editing surface.
func TestAccessibilityExposesPageUnits(t *testing.T) {
	t.Parallel()
	el := newElement(t)
	typeText(el, "## Title")
	el.Editor.Do(vocab.Break{}, time.Unix(100, 0))
	typeText(el, "Body 😀")
	tester := newTester(t, func(c *ui.Ctx) { el.View(c) }, 900, 600)
	tester.Frame()
	// Units are described only for assistive technology.
	if _, ok := tester.AccessByRole(input.RoleHeading, "Title"); ok {
		t.Fatal("With no assistive technology, no unit should be described.")
	}
	tester.UseScreenReader()
	tester.Frame()

	field, ok := tester.AccessByRole(input.RoleTextField, "Page")
	if !ok || field.Value != "Body 😀" {
		t.Fatalf("page field = %+v, %v", field, ok)
	}
	heading, ok := tester.AccessByRole(input.RoleHeading, "Title")
	if !ok || heading.Level != 2 || heading.Value != "Title" {
		t.Fatalf("heading = %+v, %v", heading, ok)
	}
	body, ok := tester.AccessByRole(input.RoleText, "Body 😀")
	if !ok || body.Value != "Body 😀" {
		t.Fatalf("body = %+v, %v", body, ok)
	}
}

// A feedback pulse sweeps forward from the starts of its lines or
// backward from their ends; reduced motion shows it whole.
