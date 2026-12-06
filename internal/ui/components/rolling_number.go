package components

import (
	"fmt"
	"math"
	"strconv"

	"github.com/caelyreth/incipit/internal/ui/theme"
	"github.com/caelyreth/incipit/locales"
	"github.com/ekesti/etch/gfx/text"
	"github.com/ekesti/etch/ui"
)

// RollingNumber animates integer changes by sliding old and new digits
// vertically inside a width-animated clip box.
type RollingNumber struct {
	ready   bool
	current int
	seq     int
	entries []rollEntry
}

type rollEntry struct {
	seq      int
	value    int
	mountDir float32 // +1 enters from below, -1 enters from above, 0 initial
	exitDir  float32 // +1 exits upward (-lineH), -1 exits downward (+lineH)
	active   bool
}

func measureTextWidth(c *ui.Ctx, txt, features string, size float32) float32 {
	var sys *text.System
	if c != nil && c.Runtime() != nil && c.Runtime().Text != nil {
		sys = c.Runtime().Text
	} else {
		sys = defaultKeycapTextSys()
	}
	l := sys.Layout(text.Params{
		Text: txt,
		Style: text.Style{
			Family:   theme.UIFontFamily,
			Size:     size,
			Features: features,
		},
		NoWrap: true,
	})
	if l == nil {
		return 0
	}
	return l.Width
}

// View renders the current value with tabular numerals and returns the
// animated width.
func (n *RollingNumber) View(c *ui.Ctx, key string, value int, size, lineH float32, ink ui.Color, animate bool) float32 {
	if !n.ready {
		n.ready = true
		n.current = value
		n.seq = 1
		n.entries = []rollEntry{{seq: 1, value: value, active: true}}
	} else if value != n.current {
		dir := float32(-1)
		if value > n.current {
			dir = 1
		}
		n.current = value
		if !animate {
			n.seq++
			n.entries = []rollEntry{{seq: n.seq, value: value, active: true}}
		} else {
			for i := range n.entries {
				if n.entries[i].active {
					n.entries[i].active = false
					n.entries[i].exitDir = dir
				}
			}
			n.seq++
			n.entries = append(n.entries, rollEntry{
				seq:      n.seq,
				value:    value,
				mountDir: dir,
				active:   true,
			})
		}
	}
	if !animate && len(n.entries) > 1 {
		n.entries = []rollEntry{{seq: n.seq, value: n.current, active: true}}
	}

	targetW := measureTextWidth(c, Thousands(n.current), "tnum", size)
	spring := Settle(MotionPanel)
	w := ui.AnimateFloatSnap(c.KeyStr("roll-w-"+key), targetW, !animate, spring)
	w = max(0, w)

	kept := n.entries[:0]
	ui.Box(c.KeyStr(key)).Size(ui.Px(w), ui.Px(lineH)).Shrink(0).Clip(ui.ClipRect).Body(func() {
		for i := range n.entries {
			e := n.entries[i]
			yTarget := float32(0)
			aTarget := float32(1)
			if !e.active {
				yTarget = -e.exitDir
				aTarget = 0
			}
			initialY := e.mountDir
			initialA := float32(1)
			if e.mountDir != 0 {
				initialA = 0
			}
			y := ui.F(yTarget)
			a := ui.F(aTarget)
			if animate {
				y = ui.SpringFrom(c.KeyStr(fmt.Sprintf("ry-%d", e.seq)), initialY, yTarget, spring)
				a = ui.SpringFrom(c.KeyStr(fmt.Sprintf("ra-%d", e.seq)), initialA, aTarget, spring)
				e.mountDir = 0
			}
			ui.Text(c.KeyInt(e.seq), Thousands(e.value), ui.TextStyle{
				Family:     theme.UIFontFamily,
				Size:       size,
				LineHeight: lineH / max(size, 1),
				Features:   "tnum",
			}).NoWrap(true).Fg(ink).Pos(0, 0).TranslateY(ui.Lerp(c, 0, lineH, y)).Opacity(a)

			if e.active || (animate && a.Value() > 0.01) {
				kept = append(kept, e)
			}
		}
	})
	n.entries = kept
	return w
}

// AnimatedText renders a single-line label inside a spring-animated width
// clip box and returns the current animated width.
func AnimatedText(c *ui.Ctx, key, txt string, size, lineH float32, ink ui.Color, animate bool) float32 {
	targetW := measureTextWidth(c, txt, "", size)
	w := ui.AnimateFloatSnap(c.KeyStr("anim-w-"+key), targetW, !animate, Settle(MotionPanel))
	w = max(0, w)
	ui.Box(c.KeyStr(key)).Size(ui.Px(w), ui.Px(lineH)).Shrink(0).Clip(ui.ClipRect).Body(func() {
		ui.Text(c, txt, ui.TextStyle{
			Family:     theme.UIFontFamily,
			Size:       size,
			LineHeight: lineH / max(size, 1),
		}).NoWrap(true).Fg(ink).Pos(0, 0)
	})
	return w
}

// Thousands writes n with English thousands grouping: 1,204.
func Thousands(n int) string {
	return formatGroupedInt(int64(n))
}

func formatGroupedInt(n int64) string {
	neg := n < 0
	if neg {
		if n == math.MinInt64 {
			return "-9,223,372,036,854,775,808"
		}
		n = -n
	}
	s := strconv.FormatInt(n, 10)
	if len(s) <= 3 {
		if neg {
			return "-" + s
		}
		return s
	}
	var out []byte
	if neg {
		out = append(out, '-')
	}
	rem := len(s) % 3
	if rem > 0 {
		out = append(out, s[:rem]...)
		if len(s) > rem {
			out = append(out, ',')
		}
	}
	for i := rem; i < len(s); i += 3 {
		if i > rem {
			out = append(out, ',')
		}
		out = append(out, s[i:i+3]...)
	}
	return string(out)
}

// Bytes formats a byte count using Finder decimal units.
func Bytes(n int64) string {
	switch {
	case n < 1000:
		return locales.Bytes(formatGroupedInt(n))
	case n < 1_000_000:
		return locales.Kilobytes(formatGroupedInt((n + 500) / 1000))
	}
	return Megabytes(n)
}

// Megabytes formats a byte count in megabytes to one decimal place.
func Megabytes(n int64) string {
	whole := n / 1_000_000
	frac := ((n % 1_000_000) + 50_000) / 100_000
	if frac >= 10 {
		whole++
		frac = 0
	}
	return locales.Megabytes(fmt.Sprintf("%s.%d", formatGroupedInt(whole), frac))
}
