package components

import (
	"math"

	"github.com/caelyreth/incipit/internal/ui/theme"
	"github.com/ekesti/etch/gfx/geom"
	"github.com/ekesti/etch/gfx/paint"
	"github.com/ekesti/etch/gfx/svg"
	"github.com/ekesti/etch/ui"
)

// DashedOutline strokes a dashed outline width wide just inside r, its
// corners rounded by radius.
func DashedOutline(p *paint.Painter, r geom.RectF, radius, width float32, color ui.Color) {
	inset := width / 2
	x, y, w, h := float32(r.X)+inset, float32(r.Y)+inset, float32(r.W)-width, float32(r.H)-width
	radius = max(0, min(radius-inset, w/2, h/2))
	if w <= 0 || h <= 0 {
		return
	}
	dash, gap := 4*width, 3*width
	corners := [4][2]float32{
		{x + radius, y + radius}, {x + w - radius, y + radius},
		{x + w - radius, y + h - radius}, {x + radius, y + h - radius},
	}
	sides := [4]float32{w - 2*radius, h - 2*radius, w - 2*radius, h - 2*radius}
	col := color.Paint()
	for side := range 4 {
		from := float64(225+90*side) * math.Pi / 180
		length := sides[side] + float32(math.Pi)*radius/2
		n := max(1, float32(math.Round(float64(length/(dash+gap)))))
		scale := length / (n * (dash + gap))
		var run paint.PathBuilder
		start := corners[side]
		end := corners[(side+1)%4]
		arc(&run, start, radius, from, from+math.Pi/4, true)
		arc(&run, end, radius, from+math.Pi/4, from+math.Pi/2, false)
		strokeStyled(p, run.Commands(), svg.StrokeStyle{
			Width:      width,
			Cap:        svg.CapButt,
			Join:       svg.JoinMiter,
			DashArray:  []float32{dash * scale, gap * scale},
			DashOffset: dash * scale / 2,
		}, col)
	}
}

func arc(path *paint.PathBuilder, center [2]float32, radius float32, a0, a1 float64, begin bool) {
	point := func(a float64) (float32, float32) {
		return center[0] + radius*float32(math.Cos(a)), center[1] + radius*float32(math.Sin(a))
	}
	x0, y0 := point(a0)
	x1, y1 := point(a1)
	if begin {
		path.MoveTo(x0, y0)
	} else {
		path.LineTo(x0, y0)
	}
	if radius <= 0 {
		return
	}
	k := radius * float32(4.0/3.0*math.Tan((a1-a0)/4))
	path.CubicTo(
		x0-k*float32(math.Sin(a0)), y0+k*float32(math.Cos(a0)),
		x1+k*float32(math.Sin(a1)), y1-k*float32(math.Cos(a1)),
		x1, y1,
	)
}

// DropFrame is where something dragged would land: a dashed outline in the
// accent over its faint tint, as a list's drop place and the page's show.
// shown fades it in and out.
func DropFrame(p *paint.Painter, r geom.RectF, radius, shown float32, t theme.Theme) {
	if r.W <= 0.5 || r.H <= 0.5 || shown <= 0 {
		return
	}
	p.FillRoundedRect(r, radius, t.Accent.Hint.WithAlpha(shown).Paint())
	DashedOutline(p, r, radius, 1, t.Accent.Foreground.WithAlpha(0.65*shown))
}
