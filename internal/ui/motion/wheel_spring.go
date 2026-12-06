package motion

import (
	"math"
	"time"
)

const (
	wheelSpringOmega      = float32(28)
	wheelSpringPosEps     = float32(0.05)
	wheelSpringVelEps     = float32(2)
	wheelSpringMaxSubstep = float32(1) / 30
)

// WheelSpring glides discrete mouse-wheel notches smoothly on a critically
// damped spring without overshoot while preserving velocity across notches.
type WheelSpring struct {
	pos      float32
	handed   float32
	target   float32
	vel      float32
	updated  time.Time
	lastTurn time.Time
	active   bool
}

func (w *WheelSpring) advanceTo(now time.Time) {
	if !w.active {
		w.updated = now
		return
	}
	if w.updated.IsZero() {
		w.updated = now
		return
	}
	dt := float32(now.Sub(w.updated).Seconds())
	if dt <= 0 {
		return
	}
	for dt > 0 {
		h := min(dt, wheelSpringMaxSubstep)
		dt -= h
		d0 := w.pos - w.target
		c2 := w.vel + wheelSpringOmega*d0
		decay := float32(math.Exp(float64(-wheelSpringOmega * h)))
		dNew := (d0 + c2*h) * decay
		vNew := (c2 - wheelSpringOmega*(d0+c2*h)) * decay
		w.pos = w.target + dNew
		w.vel = vNew
		if abs(w.pos-w.target) <= wheelSpringPosEps && abs(w.vel) <= wheelSpringVelEps {
			w.pos = w.target
			w.vel = 0
			w.active = false
			break
		}
	}
	w.updated = now
}

// Turn adds a wheel notch delta at now, reversing cleanly if opposite to
// remaining travel and preserving momentum if continuing in the same direction.
func (w *WheelSpring) Turn(delta float32, now time.Time) {
	if delta == 0 {
		return
	}
	w.advanceTo(now)
	w.lastTurn = now
	rem := w.target - w.pos
	if rem*delta < 0 {
		w.handed = w.pos
		w.target = w.pos + delta
		w.vel = 0
	} else {
		w.target += delta
	}
	w.active = true
}

// Carry injects an existing elastic return velocity when turning back from an edge.
func (w *WheelSpring) Carry(updated time.Time, speed float32) {
	w.updated = updated
	w.vel = speed
	w.active = w.pos != w.target || w.vel != 0
}

// Step advances the wheel spring to now and returns the incremental travel since
// the previous Step along with whether the spring is still in flight.
func (w *WheelSpring) Step(now time.Time) (float32, bool) {
	if w.active {
		w.advanceTo(now)
	}
	delta := w.pos - w.handed
	w.handed = w.pos
	return delta, w.active
}

// Finish completes any remaining wheel travel immediately and returns it.
func (w *WheelSpring) Finish() float32 {
	rem := w.target - w.handed
	w.pos = w.target
	w.handed = w.target
	w.vel = 0
	w.active = false
	return rem
}

// Cancel discards all un-stepped wheel travel cleanly.
func (w *WheelSpring) Cancel() {
	w.pos = w.handed
	w.target = w.handed
	w.vel = 0
	w.active = false
}

// Remaining returns the wheel travel still pending delivery.
func (w WheelSpring) Remaining() float32 {
	return w.target - w.handed
}

// Velocity returns the current wheel velocity in DIPs per second.
func (w WheelSpring) Velocity() float32 {
	return w.vel
}

// Moving reports whether the wheel still has un-settled or un-delivered travel.
func (w WheelSpring) Moving() bool {
	return w.active || w.pos != w.handed
}

// Quiet reports how long has elapsed since the most recent wheel notch.
func (w WheelSpring) Quiet(now time.Time) time.Duration {
	if w.lastTurn.IsZero() {
		return 0
	}
	return max(0, now.Sub(w.lastTurn))
}
