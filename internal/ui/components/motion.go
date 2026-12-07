package components

import (
	"math"
	"time"

	rtmotion "github.com/ekesti/etch/rt/motion"
	"github.com/ekesti/etch/ui"
)

// Motion takes one of four durations, by how much moves: a press, a tint
// or a hover; a control; a panel, a popover, a fold or a column; the
// scene. Timers that wait for the hand, as a dwell or a double press,
// are not motion and keep their own.
const (
	MotionQuick  = 90 * time.Millisecond
	MotionNormal = 200 * time.Millisecond
	MotionPanel  = 280 * time.Millisecond
	MotionScene  = 420 * time.Millisecond
	// settleBounce is how far a Settle goes past its place and back: a
	// damping ratio of 0.75, about three hundredths of the way.
	settleBounce = 0.25
)

// MotionEnabled is the app's effective motion policy for a window: visible
// windows keep animating even when unfocused or inactive so blur-driven
// transitions run smoothly; only disabled motion, an occluded window, or OS
// Reduce Motion suppresses animations.
func MotionEnabled(c *ui.Ctx, enabled bool) bool {
	if c == nil || !enabled {
		return false
	}
	env := c.Env()
	return !env.Occluded && !env.Preferences.ReduceMotion
}

// Smoothstep is Incipit's bounded chrome interpolation:
// 3t^2 - 2t^3. It settles exactly at the deadline and never overshoots.
func Smoothstep(t float32) float32 {
	t = max(0, min(t, 1))
	return t * t * (3 - 2*t)
}

const (
	// HoverIn is how fast a hover tint answers the pointer; HoverOut how
	// gently it lets go, so sweeping down a list leaves a soft trail rather
	// than flicker. Both stay quicker than any selection motion.
	HoverIn  = MotionQuick
	HoverOut = MotionNormal
)

// Settle is how what travels moves, its place, size or scale: a spring
// that leaves at once and comes to its place with a small, magnetic
// overshoot, about settle long. A new target on the way takes over at the
// value's speed, so what is interrupted carries on from where it is.
func Settle(settle time.Duration) rtmotion.SpringSpec {
	sec := max(settle.Seconds(), 0.001)
	omega := 2 * math.Pi / sec
	zeta := 1 - float64(settleBounce)
	return rtmotion.SpringSpec{
		Stiffness:    omega * omega,
		Damping:      2 * zeta * omega,
		Mass:         1,
		RetargetMode: rtmotion.RetargetPreserveVelocity,
		SettleEps:    0.001,
		VelocityEps:  0.005,
	}
}

// Glide is how what fades, tints or grows in place moves: a spring that
// never overshoots, as a color or an opacity past its end means nothing.
func Glide(settle time.Duration) rtmotion.SpringSpec {
	sec := max(settle.Seconds(), 0.001)
	omega := 2 * math.Pi / sec
	return rtmotion.SpringSpec{
		Stiffness:    omega * omega,
		Damping:      2 * omega,
		Mass:         1,
		RetargetMode: rtmotion.RetargetPreserveVelocity,
		SettleEps:    0.001,
		VelocityEps:  0.005,
	}
}

// LookSpec returns an Etch LookSpec matching Incipit's HoverIn / HoverOut /
// press timings for zero-rebuild GPU interactive state transitions.
func LookSpec(animate bool) ui.LookSpec {
	if !animate {
		snap := rtmotion.SpringSpec{Instant: true}
		return ui.LookSpec{
			HoverIn: snap, HoverOut: snap,
			PressIn: snap, PressOut: snap,
			FocusIn: snap, FocusOut: snap,
			Disable: snap,
		}
	}
	quick := Glide(MotionQuick)
	normal := Glide(HoverOut)
	return ui.LookSpec{
		HoverIn:  quick,
		HoverOut: normal,
		PressIn:  quick,
		PressOut: quick,
		FocusIn:  quick,
		FocusOut: quick,
		Disable:  quick,
	}
}

// SettleEase is t of the way along a Settle as a curve, for what arrives
// a short way on a clock of its own, as the field's cards coming in:
// quick to leave, a little past its place, and back at 1.
func SettleEase(t float32) float32 {
	t = max(0, min(t, 1))
	const c1 = 0.9
	u := t - 1
	return 1 + (c1+1)*u*u*u + c1*u*u
}

// GlideEase is t of the way along a Glide as a curve, for what travels
// far on a clock of its own: quick to leave and landing softly, never
// past its place, where a settle's overshoot would carry it a long way.
func GlideEase(t float32) float32 {
	t = max(0, min(t, 1))
	u := 1 - t
	return 1 - u*u*u
}

// Follow returns a reactive scope-bound float gliding to target.
func Follow[K comparable](c *ui.Ctx, key K, target float32, settle time.Duration, animate bool) float32 {
	if c == nil {
		return target
	}
	var out float32
	ui.Key(c, key, func() {
		sp := Glide(settle)
		if !animate {
			sp.Instant = true
		}
		out = ui.AnimateFloat(c, target, sp)
	})
	return out
}

// FollowSpec returns a reactive scope-bound float animated with spec to target.
func FollowSpec[K comparable](c *ui.Ctx, key K, target float32, spec rtmotion.SpringSpec, animate bool) float32 {
	if c == nil {
		return target
	}
	var out float32
	ui.Key(c, key, func() {
		sp := spec
		if !animate {
			sp.Instant = true
		}
		out = ui.AnimateFloat(c, target, sp)
	})
	return out
}

// FollowFrom returns a reactive scope-bound float seeded at initial when mounted.
func FollowFrom[K comparable](c *ui.Ctx, key K, initial, target float32, settle time.Duration, animate bool) float32 {
	if c == nil {
		return target
	}
	var out float32
	ui.Key(c, key, func() {
		if !animate {
			sp := Glide(settle)
			sp.Instant = true
			out = ui.AnimateFloat(c, target, sp)
			return
		}
		out = ui.AnimateFloatFrom(c, initial, target, Glide(settle))
	})
	return out
}

// Jump snaps a scope-bound spring track immediately to value.
func Jump[K comparable](c *ui.Ctx, key K, value float32) {
	if c == nil {
		return
	}
	ui.Key(c, key, func() {
		sp := Glide(MotionNormal)
		sp.Instant = true
		ui.AnimateFloat(c, value, sp)
	})
}

// Blend composites overlay over base at amount [0..1] in straight-alpha sRGB,
// matching Incipit's hover/press color layer blends.
func Blend(base, overlay ui.Color, amount float32) ui.Color {
	amount = max(0, min(amount, 1))
	bp := base.Paint()
	op := overlay.Paint()
	baseAlpha := bp.A
	overlayAlpha := op.A * amount
	outAlpha := overlayAlpha + baseAlpha*(1-overlayAlpha)
	if outAlpha <= 0 {
		return ui.Transparent
	}
	mix := func(a, b float32) float32 {
		return max(0, min(1, (b*overlayAlpha+a*baseAlpha*(1-overlayAlpha))/outAlpha))
	}
	return ui.RGBA(mix(bp.R, op.R), mix(bp.G, op.G), mix(bp.B, op.B), outAlpha)
}

// PopoverTransition returns the enter/exit TransitionSpec for anchored menus and popovers.
func PopoverTransition(_ float32, animate bool) rtmotion.TransitionSpec {
	if !animate {
		return rtmotion.TransitionSpec{Instant: true}
	}
	return rtmotion.TransitionSpec{
		Duration: MotionNormal,
		Curve:    GlideEase,
	}
}
