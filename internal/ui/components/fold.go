package components

import (
	"time"

	"github.com/ekesti/etch/gfx/geom"
	"github.com/ekesti/etch/ui"
)

// Fold opens and closes content in place. Its height follows the content's
// measured height on a spring, open or not, so what sits below slides rather
// than jumps.
type Fold struct {
	Key     string
	Open    bool
	Animate bool
	// Appear opens a fold that is first built open from shut.
	Appear bool
	// Settle is how long it takes to open or close; MotionPanel when zero.
	Settle time.Duration
}

type foldState struct {
	natural  float32
	measured bool
	prevOpen bool
}

// View draws the fold and reports how open it is, from 0 to 1.
func (f Fold) View(c *ui.Ctx, content func()) float32 {
	st := ui.Use(c.KeyStr("fold-st-"+f.Key), func() *foldState {
		return &foldState{prevOpen: f.Open}
	})
	settle := f.Settle
	if settle == 0 {
		settle = MotionPanel
	}
	open := float32(0)
	if f.Open {
		open = 1
	}

	var alpha float32
	if !st.measured && f.Open && !f.Appear {
		alpha = 1
	} else if !st.measured {
		alpha = 0
	} else if f.Animate {
		alpha = ui.AnimateFloatSnap(c.KeyStr("fold-a-"+f.Key), open, false, Glide(settle))
	} else {
		alpha = ui.AnimateFloatSnap(c.KeyStr("fold-a-"+f.Key), open, true, Glide(settle))
	}

	if !f.Open && alpha <= 0.001 && st.measured {
		ui.Col(c.KeyStr(f.Key)).W(ui.Pct(1)).H(ui.Px(0)).Clip(ui.ClipRect)
		return 0
	}

	height := st.natural * open
	if st.measured && f.Animate {
		height = ui.AnimateFloatSnap(c.KeyStr("fold-h-"+f.Key), st.natural*open, false, Glide(settle))
	} else if !st.measured && (!f.Open || f.Appear) {
		height = 0
	}

	fold := ui.Col(c.KeyStr(f.Key)).W(ui.Pct(1)).Clip(ui.ClipRect).Opacity(ui.F(alpha))
	if st.measured || !f.Open || f.Appear {
		if height < st.natural-0.25 || height > st.natural+0.25 || !st.measured {
			fold = fold.H(ui.Px(max(0, height)))
		}
	}
	fold.Body(func() {
		ui.Col(c.KeyStr("fold-body-"+f.Key)).W(ui.Pct(1)).Shrink(0).
			OnLayout(func(bounds, _ geom.RectF) {
				bh := float32(bounds.H)
				if bh > 0 && (bh != st.natural || !st.measured) {
					snapInit := !st.measured
					st.natural = bh
					st.measured = true
					if snapInit && f.Animate {
						shown := float32(0)
						if f.Open && !f.Appear {
							shown = 1
						}
						ui.AnimateFloatSnap(c.KeyStr("fold-h-"+f.Key), bh*shown, true, Glide(settle))
						ui.AnimateFloatSnap(c.KeyStr("fold-a-"+f.Key), shown, true, Glide(settle))
					}
				}
			}).
			Body(content)
	})
	return alpha
}
