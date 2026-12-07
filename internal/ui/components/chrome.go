package components

import (
	"time"

	"github.com/caelyreth/incipit/internal/ui/theme"
	"github.com/ekesti/etch/ui"
)

// Floating builds fn's elements inside a high-Z portal layer anchored over window content.
func Floating(c *ui.Ctx, fn func()) {
	ui.Box(c).Fill().PassThrough().Portal(ui.PortalOpts{ZOrder: 50}).Body(fn)
}

// Reveal brings el into view in the scroll containers around it, with
// margin room around it.
func Reveal(c *ui.Ctx, el ui.Handle, margin float32, opts ui.ScrollIntoOpts) {
	if c == nil || el.Key() == 0 {
		return
	}
	if opts.Margin == (ui.Edge{}) && margin > 0 {
		opts.Margin = ui.PadAll(margin)
	}
	ref := ui.NewRef()
	el.Ref(ref)
	ref.ScrollIntoView(opts)
}

// RevealMargin is the room Reveal keeps around a row of a list.
func RevealMargin(c *ui.Ctx) float32 { return theme.Space08.DIPs(UIFontSize(c)) }

// Settled holds maximum room briefly when content shrinks so collapsing rows do
// not abruptly clip shrinking siblings.
func Settled[K comparable](c *ui.Ctx, key K, natural float32, settle time.Duration, animate bool) float32 {
	var out float32
	ui.Key(c, key, func() {
		held := ui.Use(c, func() *float32 {
			v := natural
			return &v
		})
		if !animate || natural >= *held {
			*held = natural
			ui.AnimateFloatSnap(c, natural, true, Glide(settle))
			out = natural
			return
		}
		cur := ui.AnimateFloatSnap(c, natural, false, Glide(settle))
		*held = cur
		out = max(cur, natural)
	})
	return out
}
