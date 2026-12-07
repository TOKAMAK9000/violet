package page

import (
	"testing"

	"github.com/caelyreth/incipit/internal/ui/theme"
	"github.com/ekesti/etch/gfx/geom"
	"github.com/ekesti/etch/gfx/paint"
	"github.com/ekesti/etch/gfx/text"
	"github.com/ekesti/etch/ui"
)

// Moving a text origin must show the same glyphs as moving the whole
// resting line. Per-glyph pixel snapping changes the spaces between them.
func TestTextMovesAsOneLineAtFractionalOrigins(t *testing.T) {
	t.Parallel()
	sys := text.New()
	layout := &textLayout{
		sys:    sys,
		params: text.Params{Text: "Sphinx 0123456789 fi", Style: text.Style{Family: theme.UIFontFamily, Size: 17}},
		raw:    "Sphinx 0123456789 fi",
	}
	for _, scale := range []float32{1, 2} {
		dx := float32(0)
		tester := newTester(t, func(c *ui.Ctx) {
			ui.Box(c).Fill().Bg(ui.RGBA(0, 0, 0, 1)).Draw(func(p *paint.Painter, _ geom.RectF) {
				ink := ui.RGBA(220.0/255, 220.0/255, 220.0/255, 1)
				paintText(p, scale, layout, 24+dx, 24, ink, true)
				p.PushTranslate(dx, 0)
				p.Text(paint.PtF{X: 324, Y: 24}, layout.ensure(), ink.Paint())
				p.PopTransform()
			})
		}, 600, 80)
		tester.Resize(600, 80, float64(scale))
		for step := range 8 {
			dx = float32(step) / 8
			tester.Frame()
			img := tester.Image()
			offset := int(300 * scale)
			for y := 0; y < img.Bounds().Dy(); y++ {
				for x := 0; x < int(280*scale); x++ {
					a, b := img.NRGBAAt(x, y), img.NRGBAAt(x+offset, y)
					for _, delta := range []int{int(a.R) - int(b.R), int(a.G) - int(b.G), int(a.B) - int(b.B)} {
						if delta < -2 || delta > 2 {
							t.Fatalf("At %v× scale, origin moved %v DIP differs from a translated resting line at pixel (%d, %d): %v versus %v.",
								scale, dx, x, y, a, b)
						}
					}
				}
			}
		}
	}
}
