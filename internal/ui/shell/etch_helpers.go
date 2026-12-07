package shell

import (
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/caelyreth/incipit/internal/ui/components"
	"github.com/ekesti/etch/gfx/geom"
	"github.com/ekesti/etch/gfx/paint"
	"github.com/ekesti/etch/gfx/text"
	"github.com/ekesti/etch/rt/engine"
	"github.com/ekesti/etch/sys/input"
	"github.com/ekesti/etch/ui"
)

var (
	fallbackTextOnce sync.Once
	fallbackTextSys  *text.System
)

func shellTextSystem(c *ui.Ctx) *text.System {
	if c != nil && c.Runtime() != nil && c.Runtime().Text != nil {
		return c.Runtime().Text
	}
	fallbackTextOnce.Do(func() {
		fallbackTextSys = text.New()
	})
	return fallbackTextSys
}

// measureText lays out txt at maxW (<=0 disables wrapping) and returns its DIP size.
func measureText(c *ui.Ctx, maxW float32, txt string, style text.Style) (w, h float32) {
	if txt == "" {
		return 0, 0
	}
	sys := shellTextSystem(c)
	l := sys.Layout(text.Params{
		Text:   txt,
		Style:  style,
		Width:  maxW,
		NoWrap: maxW <= 0,
	})
	if l == nil {
		return 0, 0
	}
	return l.Width, l.Height
}

// primaryMod returns the platform primary shortcut modifier (Super on macOS, Ctrl elsewhere).
func primaryMod() input.Modifiers {
	if runtime.GOOS == "darwin" {
		return input.ModSuper
	}
	return input.ModCtrl
}

const shortcutModMask = input.ModCtrl | input.ModAlt | input.ModShift | input.ModSuper

func matchesShortcut(ev *ui.InputEvent, mods input.Modifiers, key input.Key) bool {
	return ev != nil && ev.Key == key && (ev.Mods&shortcutModMask) == mods
}

func invalidateSurface(surf *engine.Surface) {
	if surf != nil {
		surf.MarkScopeDirty(1)
		surf.MarkDirty(input.DirtyTree)
	}
}

type afterTimerSlot struct {
	fired    atomic.Bool
	flip     uint64
	deadline time.Time
}

func afterKeyHash(key string, salt uint64) uint64 {
	const (
		offset64 = 14695981039346656037
		prime64  = 1099511628211
	)
	h := uint64(offset64) ^ salt
	for i := 0; i < len(key); i++ {
		h ^= uint64(key[i])
		h *= prime64
	}
	return h
}

// after schedules a wakeup after d in the current build scope that marks the
// root shell scope dirty so time-driven state transitions advance.
func after(c *ui.Ctx, key string, d time.Duration) {
	if c == nil || d <= 0 {
		return
	}
	surf := c.Surface()
	slot := ui.Use(c.KeyU64(afterKeyHash(key, 0xaf7e)), func() *afterTimerSlot {
		return &afterTimerSlot{}
	})
	if slot.fired.Swap(false) {
		slot.flip ^= 1
	}
	at := c.Now().Add(d)
	diff := at.Sub(slot.deadline)
	if diff < 0 {
		diff = -diff
	}
	if slot.deadline.IsZero() || diff > 2*time.Millisecond {
		slot.flip ^= 1
	}
	slot.deadline = at
	ui.After(c.KeyU64(afterKeyHash(key, 0xaf7f+slot.flip)), true, d, func() {
		slot.fired.Store(true)
		invalidateSurface(surf)
	})
}

func invalidate(c *ui.Ctx) {
	if c != nil {
		invalidateSurface(c.Surface())
	}
}

func hoverSetter(c *ui.Ctx, hovered *bool) func(bool) {
	return func(e bool) {
		if *hovered != e {
			*hovered = e
			invalidate(c)
		}
	}
}

type handleAnimKey struct {
	node ui.NodeKey
	name string
}

func handleKey(h ui.Handle, name string) handleAnimKey {
	return handleAnimKey{node: h.Key(), name: name}
}

func followHandle(c *ui.Ctx, h ui.Handle, name string, target float32, d time.Duration, animate bool) float32 {
	if c == nil {
		return target
	}
	return components.Follow(c, handleAnimKey{node: h.Key(), name: name}, target, d, animate)
}

func jumpHandle(c *ui.Ctx, h ui.Handle, name string, value float32) {
	if c == nil {
		return
	}
	components.Jump(c, handleAnimKey{node: h.Key(), name: name}, value)
}

func hoverAmount(c *ui.Ctx, h ui.Handle, hovered, animate bool) float32 {
	target := float32(0)
	if hovered {
		target = 1
	}
	if !animate || c == nil {
		return target
	}
	d := components.HoverOut
	if hovered {
		d = components.HoverIn
	}
	return followHandle(c, h, "hover", target, d, true)
}

func passiveContextMenuOpts() components.ContextMenuOpts {
	f := false
	return components.ContextMenuOpts{Focusable: &f}
}

func viewportSize(c *ui.Ctx) (w, h float32) {
	if c == nil {
		return 0, 0
	}
	vp := c.Viewport()
	return float32(vp.W), float32(vp.H)
}

func pointInRect(px, py float32, r geom.RectF) bool {
	return float64(px) >= r.X && float64(px) <= r.X+r.W && float64(py) >= r.Y && float64(py) <= r.Y+r.H
}

func rectFromStage(r stageRect) geom.RectF {
	return geom.RectF{X: float64(r.X), Y: float64(r.Y), W: float64(r.W), H: float64(r.H)}
}

func boolFloat(b bool) float32 {
	if b {
		return 1
	}
	return 0
}

func surfaceEventFromInput(ev *ui.InputEvent) input.SurfaceEvent {
	if ev == nil {
		return input.SurfaceEvent{}
	}
	return input.SurfaceEvent{
		Kind:        ev.Kind,
		X:           float64(ev.WindowX),
		Y:           float64(ev.WindowY),
		DX:          float64(ev.DX),
		DY:          float64(ev.DY),
		Button:      ev.Button,
		Clicks:      ev.Clicks,
		Mods:        ev.Mods,
		Key:         ev.Key,
		Precise:     ev.Precise,
		Momentum:    ev.Momentum,
		ScrollPhase: ev.ScrollPhase,
		Timestamp:   ev.Timestamp,
	}
}

func strokeRoundedRect(p *paint.Painter, r geom.RectF, radius, width float32, color ui.Color) {
	if r.W <= 0 || r.H <= 0 || width <= 0 {
		return
	}
	inset := width / 2
	x0, y0 := float32(r.X)+inset, float32(r.Y)+inset
	x1, y1 := float32(r.X+r.W)-inset, float32(r.Y+r.H)-inset
	rad := max(0, min(radius-inset, (x1-x0)/2, (y1-y0)/2))
	q := rad * (1 - 0.5522848)
	var pb paint.PathBuilder
	pb.MoveTo(x0+rad, y0)
	pb.LineTo(x1-rad, y0)
	pb.CubicTo(x1-q, y0, x1, y0+q, x1, y0+rad)
	pb.LineTo(x1, y1-rad)
	pb.CubicTo(x1, y1-q, x1-q, y1, x1-rad, y1)
	pb.LineTo(x0+rad, y1)
	pb.CubicTo(x0+q, y1, x0, y1-q, x0, y1-rad)
	pb.LineTo(x0, y0+rad)
	pb.CubicTo(x0, y0+q, x0+q, y0, x0+rad, y0)
	pb.Close()
	p.StrokePath(pb.Commands(), width, color.Paint())
}
