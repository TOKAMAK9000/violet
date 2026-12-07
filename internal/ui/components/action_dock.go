package components

import (
	"github.com/caelyreth/incipit/internal/ui/theme"
	"github.com/ekesti/etch/gfx/geom"
	"github.com/ekesti/etch/kit/focus"
	"github.com/ekesti/etch/kit/nav"
	"github.com/ekesti/etch/rt/motion"
	"github.com/ekesti/etch/sys/input"
	"github.com/ekesti/etch/ui"
)

type ActionGroup struct {
	Key     string
	Label   string
	Actions []func()
}

type ActionDock struct {
	Key     string
	Label   string
	Groups  []ActionGroup
	Room    float32
	Animate bool
	Joined  bool
	Bare    float32
	Move    bool
}

type actionDockWrapState struct {
	lineW   float32
	wrapped bool
}

func (d ActionDock) View(c *ui.Ctx, semantic theme.Theme) ui.Handle {
	scale := UIFontSize(c)
	metrics := theme.DefaultControls.Scaled(scale)
	gap := theme.Space06.DIPs(scale)
	if d.Joined {
		gap = 0
	}
	room := theme.Space04.DIPs(scale)
	keeps := 1 - max(0, min(d.Bare, 1))
	pad := room * keeps

	var ws *actionDockWrapState
	var dock ui.Handle
	ui.Key(c, d.Key, func() {
		ws = ui.Use(c, func() *actionDockWrapState {
			return &actionDockWrapState{}
		})
		ws.wrapped = d.Room > 0 && ws.lineW > d.Room

		dock = nav.Toolbar(c, nav.ToolbarOpts{
			Label:       d.Label,
			Orientation: focus.Horizontal,
		}, func(tb *nav.ToolbarScope) {
			ui.Provide(c, toolbarScopeKey, tb, func() {
				for index, group := range d.Groups {
					label := group.Label
					if label == "" {
						label = d.Label
					}
					groupKey := group.Key
					if groupKey == "" {
						groupKey = label
					}
					ui.Key(c, groupKey, func() {
						row := ui.Row(c).
							Shrink(0).
							Align(ui.AlignStart, ui.AlignCenter).
							Gap(gap).
							LayoutTransition(dockGroupSpring(d.Animate))
						if index > 0 {
							row = row.PadStart(gap)
						}
						row.Body(func() {
							if index > 0 {
								VerticalDivider(c, semantic)
							}
							ui.Row(c).
								Access(ui.Access{Role: input.RoleGroup, Label: label}).
								Align(ui.AlignStart, ui.AlignCenter).
								Gap(theme.Space02.DIPs(scale)).
								Body(func() {
									for _, action := range group.Actions {
										action()
									}
								})
						})
					})
				}
			})
		}).
			Align(ui.AlignStart, ui.AlignCenter).
			Clip(ui.ClipRounded).
			PadAll(pad).
			Radius(metrics.DockRadius-(room-pad)).
			Border(ui.Border{Width: keeps, Color: semantic.Border.Variant.WithAlpha(keeps)}).
			Bg(semantic.Surface.Panel).
			LayoutTransition(dockSpring(d.Animate)).
			OnLayout(func(bounds, _ geom.RectF) {
				if !ws.wrapped && bounds.W > 0 {
					ws.lineW = float32(bounds.W)
				}
			})
	})

	if ws.wrapped {
		dock = dock.MaxW(ui.Pct(1))
	}
	return dock
}

func dockGroupSpring(animate bool) ui.SpringSpec {
	if !animate {
		return motion.SpringSpec{Instant: true}
	}
	return Settle(MotionScene)
}

func dockSpring(animate bool) ui.SpringSpec {
	if !animate {
		return motion.SpringSpec{Instant: true}
	}
	return Settle(MotionScene)
}
