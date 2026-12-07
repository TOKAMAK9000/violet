package components

import (
	"github.com/caelyreth/incipit/internal/ui/theme"
	"github.com/ekesti/etch/sys/input"
	"github.com/ekesti/etch/ui"
)

// HintSide is where a hint stands by its control: toward the open space
// beside it, so it never covers a neighbour.
type HintSide uint8

const (
	// HintAbove stands over the control, centred, or under it where there
	// is no room above.
	HintAbove HintSide = iota
	// HintBelow stands under it, as for what stands on the title line.
	HintBelow
	// HintAfter stands past its trailing edge, as for the field lane's.
	HintAfter
	// HintBefore stands before its leading edge, as for the desk lane's.
	HintBefore
)

type hintState struct {
	hovered *ui.State[bool]
	shown   *ui.State[bool]
}

// Hint attaches a virtual-clock delayed hover tooltip in the shell's raised
// hairline material to el without disturbing focus or layout wrappers.
func Hint(c *ui.Ctx, semantic theme.Theme, el ui.Handle, label, binding string, side HintSide) ui.Handle {
	if label == "" || c == nil {
		return el
	}
	trigKey := el.Key()
	if trigKey == 0 {
		return el
	}
	scale := UIFontSize(c)
	k := scale / theme.DefaultUIFontSize
	gap := 6 * k

	var anchor ui.AnchorOpts
	switch side {
	case HintBelow:
		anchor = ui.AnchorOpts{Side: ui.AnchorBottom, Align: ui.AnchorCenter, Offset: gap, Margin: 6}
	case HintAfter:
		anchor = ui.AnchorOpts{Side: ui.AnchorRight, Align: ui.AnchorCenter, Offset: gap, Margin: 6}
	case HintBefore:
		anchor = ui.AnchorOpts{Side: ui.AnchorLeft, Align: ui.AnchorCenter, Offset: gap, Margin: 6}
	default:
		anchor = ui.AnchorOpts{Side: ui.AnchorTop, Align: ui.AnchorCenter, Offset: gap, Margin: 6}
	}

	ui.ScopeWhen(c.Key(uint64(trigKey)^0x68696e74), true, func(c *ui.Ctx) {
		st := ui.Use(c, func() *hintState {
			return &hintState{
				hovered: ui.NewState(false),
				shown:   ui.NewState(false),
			}
		})
		hovered := st.hovered.Get(c)
		shown := st.shown.Get(c)

		el = el.AddOnHover(func(entered bool) {
			st.hovered.Set(entered)
			if !entered {
				st.shown.Set(false)
			}
		})

		ui.After(c.KeyStr("hint-delay"), hovered && !shown, theme.TooltipDelay, func() {
			if st.hovered.Peek() {
				st.shown.Set(true)
			}
		})

		ui.Presence(c.KeyStr("hint-presence"), shown, PopoverTransition(scale, true), func(c *ui.Ctx, ps ui.PresenceState) {
			ElevatedSurface(
				ui.Box(c.KeyStr("hint-box")).
					AnchorTo(trigKey, anchor).
					Portal(ui.PortalOpts{ZOrder: 200}).PassThrough().
					PadXY(8*k, 4*k).
					Shadow(ui.Shadow{OffsetY: 2 * k, Blur: 10 * k, Color: ui.RGBA(0, 0, 0, 0.14)}).
					Opacity(ps.Progress).
					Access(ui.Access{Role: input.RoleTooltip, Label: label}),
				semantic, scale, PopoverElevation,
			).Border(ui.Border{Width: 1, Color: semantic.Border.Variant}).
				Body(func() {
					ui.Row(c).Align(ui.AlignStart, ui.AlignCenter).Gap(8 * k).Body(func() {
						CenteredLabel(c, label, theme.TextSmall, semantic.Text.Default)
						if binding != "" {
							CenteredLabel(c, binding, theme.TextSmall, semantic.Text.Muted)
						}
					})
				})
		})
	})
	return el
}
