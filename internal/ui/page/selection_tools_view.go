package page

import (
	"github.com/caelyreth/incipit/internal/editor/vocab"
	"github.com/caelyreth/incipit/internal/ui/components"
	"github.com/caelyreth/incipit/internal/ui/theme"
	"github.com/caelyreth/incipit/locales"
	"github.com/ekesti/etch/gfx/geom"
	"github.com/ekesti/etch/gfx/text"
	rtmotion "github.com/ekesti/etch/rt/motion"
	"github.com/ekesti/etch/ui"
)

// selectionToolsView lays the tools over what they stand for: centred
// over it, above it where the page's view has room, else below, kept in
// the view's width. A track the page's height moves with the page's
// scroll at once, so the tools stay with the text as it scrolls: built
// each frame the page moves under them, at the frame's offset.
//
// They show where they stand from their first frame: laid out unseen
// once, they are placed by their measured size and rise in there, from
// the selection's side. Only after do they move, as the selection or
// their groups change, on the bar's own motion.
type toolsViewCache struct {
	r     text.Rect
	valid bool
}

type toolsRenderState struct {
	r       text.Rect
	offset  float32
	viewW   float32
	viewH   float32
	top     float32
	armed   bool
	open    string
	version uint64
}

func (el *Element) selectionToolsView(c *ui.Ctx, pl *pageLayout, focused bool) {
	t := &el.tools
	r, wait, ok := el.toolsAnchor(c, pl, focused)
	ui.After(c.KeyStr("tools-rest"), wait > 0, wait, func() {
		if v := el.view; v != nil {
			v.RequestFrame()
		}
	})
	t.shown = ok
	if !ok {
		t.open, t.settle = "", components.ToolSettle{}
	} else {
		// The page stands where this frame's paint will step it, at the
		// frame's time, so the track moves with the text as it glides.
		el.stepViewport(c.Now(), el.animate)
	}
	cache := ui.Use(c.KeyStr("tools-view-cache"), func() *toolsViewCache { return &toolsViewCache{} })
	if ok {
		cache.r, cache.valid = r, true
	}
	if !cache.valid {
		return
	}
	snapSt := ui.Use(c.KeyStr("tools-snap"), func() *ui.State[toolsRenderState] {
		return ui.NewState(toolsRenderState{})
	})
	curSnap := toolsRenderState{
		r:       cache.r,
		offset:  el.offset(),
		viewW:   el.viewport.W,
		viewH:   el.viewport.H,
		top:     el.Top,
		armed:   t.armed,
		open:    t.open,
		version: el.Editor.Engine.Version(),
	}
	if ok && snapSt.Peek() != curSnap {
		snapSt.Set(curSnap)
	}
	animate := el.animate
	ui.Presence(c.KeyStr("selection-tools-pres"), ok, toolsTransition(animate, t.rise), func(c *ui.Ctx, st ui.PresenceState) {
		cur := snapSt.Get(c)
		r := cur.r
		semantic := el.Theme
		scale := components.UIFontSize(c)
		gap := theme.Space06.DIPs(scale)
		margin := theme.Space08.DIPs(scale)
		trackH := cur.top + cur.viewH
		if pl != nil {
			trackH = cur.top + pl.height + cur.viewH
		}
		trackOpacity := ui.F(1)
		if st.Exiting {
			trackOpacity = st.Progress
		}
		track := ui.Box(c.KeyStr("selection-tools-track")).Float().Pos(0, 0).
			Size(ui.Px(cur.viewW), ui.Px(trackH)).
			TranslateY(ui.F(-cur.offset)).PassThrough().
			ZOrder(1).Opacity(trackOpacity)
		if animate && st.Exiting {
			track = track.PresenceEffect(st, ui.PresenceSlide(0, t.rise/2))
		}
		track.Body(func() {
			sizeSt := ui.Use(c, func() *ui.State[text.Rect] { return ui.NewState(text.Rect{}) })
			size := sizeSt.Get(c)
			placed := ui.Use(c, func() *bool { return new(bool) })
			side := components.HintAbove
			move := false
			holder := ui.Row(c.KeyStr("selection-tools")).Float().Pos(0, 0).
				Size(ui.Px(cur.viewW), ui.Px(trackH)).
				Align(ui.AlignStart, ui.AlignStart).PassThrough()
			if size.W <= 0 {
				// Unmeasured: laid out unseen, its rise not begun.
				holder = holder.Pad(ui.Edge{Top: r.Y + cur.top}).Opacity(ui.F(0))
			} else {
				at := text.Rect{X: r.X + el.column, Y: r.Y + cur.top - cur.offset, W: r.W, H: r.H}
				above := at.Y-gap-size.H >= margin
				x := max(margin, min(at.X+at.W/2-size.W/2, cur.viewW-size.W-margin))
				y := r.Y + cur.top - gap - size.H
				rise := theme.Space04.DIPs(scale)
				if !above {
					y, rise, side = r.Y+r.H+cur.top+gap, -rise, components.HintBelow
				}
				shown := ui.AnimateFloatSnap(c.KeyStr("rise"), 1, !animate, components.Settle(components.MotionNormal))
				visOpacity := max(shown, 0.004)
				holder = holder.Pad(ui.Edge{Top: y, Left: x}).Opacity(ui.F(visOpacity)).TranslateY(ui.F(rise * (1 - shown)))
				t.rise = rise
				move = animate && *placed
				*placed = true
			}
			holder.Body(func() {
				components.ToolBar{
					Key: "selection-tools-bar", Label: locales.SelectionTools(), Groups: el.Tools(vocab.SurfaceTools),
					Room: cur.viewW - 2*margin, Animate: animate, Side: side,
					Keyed: true, Armed: cur.armed, Open: &t.open, Run: el.RunTool,
					Settle: &t.settle, Size: components.CompactButton, Move: move,
				}.View(c, semantic).Shrink(0).OnLayout(func(b, _ geom.RectF) {
					measured := text.Rect{W: float32(b.W), H: float32(b.H)}
					if measured.W > 0 && measured != sizeSt.Peek() {
						sizeSt.Set(measured)
					}
				})
			})
		})
	})
}

// toolsTransition lets the tools go quickly, back the way they rose. Their coming is their own
// rise, and their moves the bar's: placed at once, the bar goes to its new
// place on the motion of its width (ToolBar.Move), so a group coming or
// going grows it about its middle.
func toolsTransition(animate bool, _ float32) rtmotion.TransitionSpec {
	if !animate {
		return rtmotion.TransitionSpec{Instant: true}
	}
	return rtmotion.TransitionSpec{
		Duration: components.MotionQuick,
		Curve:    components.GlideEase,
	}
}
