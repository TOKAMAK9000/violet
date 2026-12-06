package components

import (
	"github.com/caelyreth/incipit/internal/ui/theme"
	"github.com/ekesti/etch/gfx/geom"
	"github.com/ekesti/etch/gfx/paint"
	"github.com/ekesti/etch/ui"
)

// Rim is the hairline a framed box is drawn in. It is laid out inside the
// box and takes room from what the box holds, and an absolute child is
// placed from inside it: sized from the box's outer edge, its children
// would stand the rim's width off-centre and press into it on one side.
const Rim = float32(1)

// Within is the room inside a box outer across, framed in a Rim and pad
// in from it on either side: what its children are laid out in.
func Within(outer, pad float32) float32 { return outer - 2*(Rim+pad) }

// Around is how far across a box framed in a Rim is to hold inner, pad
// in from the rim on either side: the inverse of Within.
func Around(inner, pad float32) float32 { return inner + 2*(Rim+pad) }

// Elevation names the two raised surfaces used by the app. Popovers keep a
// stronger, fixed-DIP shadow; dialogs and notices scale with the UI.
type Elevation uint8

const (
	PanelElevation Elevation = iota
	PopoverElevation
)

// ElevatedSurface gives an element the shared flat raised material—crisp
// border and elevated surface fill—while leaving its contents, interaction,
// and transition to its owner.
func ElevatedSurface(element ui.Handle, semantic theme.Theme, scale float32, _ Elevation) ui.Handle {
	return element.Radius(theme.DefaultControls.Scaled(scale).PanelRadius).
		Border(ui.Border{Width: Rim, Color: semantic.Border.Default}).
		Bg(semantic.Surface.Elevated)
}

// OutlinedSurface is the raised material set apart by its border alone.
func OutlinedSurface(element ui.Handle, semantic theme.Theme, scale float32) ui.Handle {
	return element.Radius(theme.DefaultControls.Scaled(scale).PanelRadius).
		Border(ui.Border{Width: Rim, Color: semantic.Border.Default}).
		Bg(semantic.Surface.Elevated)
}

// EdgeFade caches the top and bottom eased fade gradient stops for a background
// color so scrolled content softens at the view's edges cleanly.
type EdgeFade struct {
	ink    ui.Color
	top    []paint.GradientStop
	bottom []paint.GradientStop
}

// Paint draws the top and bottom edge fades of height top and bottom over
// view in ink.
func (f *EdgeFade) Paint(p *paint.Painter, view geom.RectF, ink ui.Color, top, bottom float32) {
	if view.H <= 0 || top+bottom <= 0 || top+bottom >= float32(view.H) {
		return
	}
	if f.ink != ink || len(f.top) == 0 {
		f.ink = ink
		f.top = edgeStops(ink, true)
		f.bottom = edgeStops(ink, false)
	}
	var pb paint.PathBuilder
	if top > 0 {
		pb.Reset()
		pb.Rect(float32(view.X), float32(view.Y), float32(view.W), top)
		brush := paint.LinearGradientBrush(
			paint.PtF{X: float32(view.X), Y: float32(view.Y)},
			paint.PtF{X: float32(view.X), Y: float32(view.Y) + top},
			f.top,
		)
		p.FillPathBrush(pb.Commands(), paint.FillNonZero, brush)
	}
	if bottom > 0 {
		y0 := float32(view.Y+view.H) - bottom
		pb.Reset()
		pb.Rect(float32(view.X), y0, float32(view.W), bottom)
		brush := paint.LinearGradientBrush(
			paint.PtF{X: float32(view.X), Y: y0},
			paint.PtF{X: float32(view.X), Y: float32(view.Y + view.H)},
			f.bottom,
		)
		p.FillPathBrush(pb.Commands(), paint.FillNonZero, brush)
	}
}

func edgeStops(ink ui.Color, top bool) []paint.GradientStop {
	ease := [...]float32{0, 0.156, 0.5, 0.844, 1}
	stops := make([]paint.GradientStop, len(ease))
	for index, alpha := range ease {
		if top {
			alpha = 1 - alpha
		}
		stops[index] = paint.GradientStop{Color: ink.WithAlpha(alpha).Paint(), Offset: float32(index) / 4}
	}
	return stops
}

type DividerWeight uint8

const (
	DefaultDivider DividerWeight = iota + 1
	VariantDivider
	FadedDivider
)

func DividerColor(semantic theme.Theme, weight DividerWeight) ui.Color {
	switch weight {
	case VariantDivider:
		return semantic.Border.Variant
	case FadedDivider:
		return semantic.Border.Default.WithAlpha(0.6)
	default:
		return semantic.Border.Default
	}
}

func HorizontalDivider(
	c *ui.Ctx,
	semantic theme.Theme,
	weight DividerWeight,
) ui.Handle {
	return ui.Box(c).W(ui.Pct(1)).H(ui.Px(1)).Shrink(0).
		Bg(DividerColor(semantic, weight))
}

func VerticalDivider(
	c *ui.Ctx,
	semantic theme.Theme,
) ui.Handle {
	return ui.Box(c).W(ui.Px(1)).H(ui.Px(16 * UIFontSize(c) / theme.DefaultUIFontSize)).
		Shrink(0).Bg(DividerColor(semantic, DefaultDivider))
}
