package main

import (
	"log"
	"os"
	"time"

	"github.com/caelyreth/incipit/internal/ui/components"
	"github.com/caelyreth/incipit/internal/ui/theme"
	"github.com/ekesti/etch"
	"github.com/ekesti/etch/gfx/geom"
	"github.com/ekesti/etch/gfx/paint"
	"github.com/ekesti/etch/rt/engine"
	"github.com/ekesti/etch/sys/input"
	"github.com/ekesti/etch/ui"
)

type devApp struct {
	settings  theme.Settings
	trans     theme.Transition
	lastDark  bool
	hasDark   bool
	switchOn  bool
	fieldText string
	numVal    int
	selected  int
	toolOpen  string
	toolSettle components.ToolSettle
	boldOn    bool
	italicOn  bool
	markDrawn float32
	markStart time.Time
	scroll    *ui.ScrollState
}

func main() {
	app := &devApp{
		settings:  theme.DefaultSettings(),
		switchOn:  true,
		fieldText: "The quick brown fox",
		numVal:    16,
		markDrawn: 1,
		scroll:    ui.NewScrollState(),
	}
	app.trans.Jump(app.settings.Semantic())

	etch.App.SetName("Incipit Dev")
	var rt *engine.Runtime
	etch.App.WhenReady(func() {
		rt = engine.NewRuntime(engine.RuntimeOptions{
			Backend: os.Getenv("ETCH_BACKEND"),
		})
		view := ui.NewView(rt, func(c *ui.Ctx) {
			app.render(c)
		}, ui.ViewOptions{})
		w := etch.NewWindow(etch.WindowOptions{
			Title:         "Incipit Components Showcase",
			Width:         1080,
			Height:        780,
			MinWidth:      720,
			MinHeight:     540,
			TitleBarStyle: etch.TitleBarHiddenInset,
			Content:       view.Content(),
		})
		w.OnClose(func(_ *etch.CloseEvent) {
			etch.App.Quit()
		})
	})
	defer func() {
		if rt != nil {
			rt.Close()
		}
	}()
	if err := etch.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func (a *devApp) render(c *ui.Ctx) {
	now := c.Now()
	env := c.Env()
	if !a.hasDark {
		a.hasDark = true
		a.lastDark = env.Dark
	} else if env.Dark != a.lastDark {
		a.lastDark = env.Dark
		if env.Dark {
			a.settings.Appearance = theme.Starfield
		} else {
			a.settings.Appearance = theme.Daybreak
		}
		a.retarget(now)
	}

	semantic, moving := a.trans.At(a.settings, now)
	if moving {
		c.RequestFrame()
	}

	if !a.markStart.IsZero() {
		t := float32(now.Sub(a.markStart).Seconds() / 0.85)
		if t >= 1 {
			a.markDrawn = 1
			a.markStart = time.Time{}
		} else {
			a.markDrawn = components.Smoothstep(t)
			c.RequestFrame()
		}
	}

	scale := a.settings.Normalized().UIFontSize
	titleTop := float32(env.TitleBar.Height)
	if titleTop < 28 {
		titleTop = 28
	}

	theme.Provide(c, a.settings, semantic, func() {
		ui.Col(c).Fill().Bg(semantic.Surface.Background).Body(func() {
			// Header bar with Wordmark, Appearance toggle, and Accent swatches.
			ui.Row(c).W(ui.Pct(1)).Shrink(0).
				Pad(ui.PadTRBL(titleTop+8, 24, 14, 24)).
				Border(ui.Border{Width: 1, Color: semantic.Border.Variant}).
				Bg(semantic.Surface.Panel).
				Align(ui.AlignSpaceBetween, ui.AlignCenter).
				Body(func() {
					ui.Row(c).Align(ui.AlignStart, ui.AlignCenter).Gap(16).Body(func() {
						components.Wordmark(c, "wordmark", semantic, 22)
						components.Segmented{
							Key:     "appearance",
							Label:   "Appearance",
							Animate: true,
							Options: []components.SegmentOption{
								{
									Key: "starfield", Label: "Starfield",
									Selected: a.settings.Appearance == theme.Starfield,
									Action: func() {
										a.settings.Appearance = theme.Starfield
										a.retarget(c.Now())
									},
								},
								{
									Key: "daybreak", Label: "Daybreak",
									Selected: a.settings.Appearance == theme.Daybreak,
									Action: func() {
										a.settings.Appearance = theme.Daybreak
										a.retarget(c.Now())
									},
								},
							},
						}.View(c, semantic)
					})

					ui.Row(c).Align(ui.AlignEnd, ui.AlignCenter).Gap(8).Body(func() {
						for _, acc := range theme.AllAccents {
							acc := acc
							tmp := a.settings
							tmp.Accent = acc
							swatch := tmp.Semantic().Accent.Foreground
							b := ui.Border{Width: 1.5, Color: ui.Transparent}
							if a.settings.Accent == acc {
								b = ui.Border{Width: 2, Color: semantic.Text.Default}
							}
							ui.Box(c.KeyStr("acc-"+acc.Label())).
								Size(ui.Px(22), ui.Px(22)).
								Radius(11).
								Bg(swatch).
								Border(b).
								Focusable().
								Cursor(input.CursorPointer).
								AccessLabel(input.RoleButton, acc.Label()).
								OnClick(func(*ui.InputEvent) {
									a.settings.Accent = acc
									a.retarget(c.Now())
								})
						}
						components.Button{
							Key:     "replay-mark",
							Label:   "Soak",
							Style:   components.SubtleButton,
							Size:    components.CompactButton,
							Animate: true,
							Action: func() {
								a.markDrawn = 0.01
								a.markStart = c.Now()
								c.RequestFrame()
							},
						}.View(c, semantic)
					})
				})

			// Body two-column showcase inside vertical scroll container.
			ui.Col(c).W(ui.Pct(1)).H(ui.Flex(1)).MinH(ui.Px(0)).
				ScrollState(a.scroll, ui.ScrollOpts{Axes: ui.ScrollVertical}).
				PadAll(24).Gap(24).
				Body(func() {
					ui.Row(c).W(ui.Pct(1)).Gap(24).Align(ui.AlignStart, ui.AlignStart).Body(func() {
						// Left column: settings, inputs, docks.
						ui.Col(c).W(ui.Flex(1.1)).MinW(ui.Px(340)).Gap(16).Body(func() {
							components.SectionHeader{
								Label:       "Controls & Inputs",
								Description: "Cosmofi materials, optical label alignment, and spring transitions.",
							}.View(c, semantic)

							components.SettingGroup{
								Key:   "group-controls",
								Label: "Controls",
								Children: func() {
									components.SettingRow{
										Label:       "Smart pairs",
										Description: "Automatically balance delimiters",
										Control: func() {
											components.Switch{
												Key:      "pairs",
												Label:    "Smart pairs",
												Selected: a.switchOn,
												Animate:  true,
												Action:   func(v bool) { a.switchOn = v },
											}.View(c, semantic)
										},
									}.View(c, semantic)

									components.SettingRow{
										Label:       "Type size",
										Description: "Base prose point size",
										Control: func() {
											components.NumberField{
												Key:         "type-size",
												Label:       "Type size",
												Value:       intStr(a.numVal),
												CanDecrease: a.numVal > 12,
												CanIncrease: a.numVal < 24,
												Animate:     true,
												Decrease:    func() { a.numVal-- },
												Increase:    func() { a.numVal++ },
											}.View(c, semantic)
										},
									}.View(c, semantic)

									components.SettingRow{
										Label: "Filter query",
										Last:  true,
										Control: func() {
											ui.Box(c).W(ui.Px(220)).Body(func() {
												components.TextField{
													Key:         "query",
													Label:       "Filter",
													Placeholder: "Search...",
													Value:       &a.fieldText,
													ClearIcon:   components.IconClose.SVG(),
													Animate:     true,
												}.View(c, semantic)
											})
										},
									}.View(c, semantic)
								},
							}.View(c, semantic)

							ui.Row(c).Gap(8).Align(ui.AlignStart, ui.AlignCenter).Body(func() {
								components.Button{Key: "btn-filled", Label: "Publish", Style: components.FilledButton, Animate: true}.View(c, semantic)
								components.Button{Key: "btn-primary", Label: "Preview", Style: components.PrimaryButton, Animate: true}.View(c, semantic)
								components.Button{Key: "btn-outlined", Label: "Export", Style: components.OutlinedButton, Animate: true}.View(c, semantic)
								components.Button{Key: "btn-subtle", Label: "Cancel", Style: components.SubtleButton, Animate: true}.View(c, semantic)
								components.IconButton{Key: "ib-search", Label: "Search", Binding: "⌘F", Icon: components.IconSearch.SVG(), Style: components.SubtleButton, Animate: true}.View(c, semantic)
							})

							components.ToolBar{
								Key:     "dev-toolbar",
								Label:   "Format",
								Room:    460,
								Animate: true,
								Side:    components.HintBelow,
								Open:    &a.toolOpen,
								Settle:  &a.toolSettle,
								Run: func(id string) {
									switch id {
									case "bold":
										a.boldOn = !a.boldOn
									case "italic":
										a.italicOn = !a.italicOn
									}
								},
								Groups: []components.ToolGroup{
									{
										Key:   "block",
										Label: "Block",
										Shape: components.ToolChoice,
										Tools: []components.Tool{
											{ID: "p", Label: "Paragraph", Enabled: true, On: true},
											{ID: "h1", Label: "Heading 1", Enabled: true},
											{ID: "h2", Label: "Heading 2", Enabled: true},
										},
									},
									{
										Key:   "marks",
										Label: "Marks",
										Shape: components.ToolToggles,
										Tools: []components.Tool{
											{ID: "bold", Label: "Bold", Binding: "⌘B", Icon: components.IconBold, Enabled: true, On: a.boldOn},
											{ID: "italic", Label: "Italic", Binding: "⌘I", Icon: components.IconItalic, Enabled: true, On: a.italicOn},
										},
									},
								},
							}.View(c, semantic)
						})

						// Right column: BrandMark Metal shader, Specimens, ProgressRings, CreateArea.
						ui.Col(c).W(ui.Flex(0.9)).MinW(ui.Px(300)).Gap(16).Body(func() {
							components.SectionHeader{
								Label:       "Brand & Specimens",
								Description: "Custom Metal ink-soak stamp shader and Cosmofi previews.",
							}.View(c, semantic)

							ui.Row(c).W(ui.Pct(1)).PadAll(20).Radius(theme.DefaultControls.Scaled(scale).PanelRadius).
								Bg(semantic.Surface.Panel).Border(ui.Border{Width: 1, Color: semantic.Border.Variant}).
								Align(ui.AlignSpaceAround, ui.AlignCenter).Gap(16).Body(func() {
								var mark components.BrandMark
								mark.View(c, 130, 124, semantic.Text.Default, a.markDrawn)
								ui.Col(c).Gap(12).Align(ui.AlignCenter, ui.AlignCenter).Body(func() {
									ui.Row(c).Gap(12).Align(ui.AlignCenter, ui.AlignCenter).Body(func() {
										components.ProgressRing(c, "pr-1", 28, 3, 0.35, semantic.Border.Default, semantic.Accent.Foreground, "Step 1")
										components.ProgressRing(c, "pr-2", 28, 3, 0.72, semantic.Border.Default, semantic.Accent.Foreground, "Step 2")
										components.ProgressRing(c, "pr-3", 28, 3, 1.0, semantic.Border.Default, semantic.Accent.Foreground, "Done")
									})
									components.Label(c, "Metal Shader", theme.TextSmall, semantic.Text.Muted)
								})
							})

							ui.Row(c).W(ui.Pct(1)).Gap(12).Body(func() {
								ui.Box(c).W(ui.Flex(1)).Body(func() {
									components.Specimen{
										Key:      "spec-a",
										Title:    "Minimal",
										Caption:  "Focused prose",
										Selected: a.selected == 0,
										Animate:  true,
										Action:   func() { a.selected = 0 },
									}.View(c, semantic, func() {
										ui.Box(c).W(ui.Pct(1)).H(ui.Px(64)).Bg(semantic.Surface.Background).Draw(func(p *paint.Painter, b geom.RectF) {
											p.FillRoundedRect(geom.RectF{X: 12, Y: 14, W: b.W * 0.55, H: 8}, 4, semantic.Text.Heading.Paint())
											p.FillRoundedRect(geom.RectF{X: 12, Y: 30, W: b.W * 0.75, H: 6}, 3, semantic.Text.Muted.WithAlpha(0.55).Paint())
											p.FillRoundedRect(geom.RectF{X: 12, Y: 42, W: b.W * 0.65, H: 6}, 3, semantic.Text.Muted.WithAlpha(0.4).Paint())
										})
									})
								})
								ui.Box(c).W(ui.Flex(1)).Body(func() {
									components.Specimen{
										Key:      "spec-b",
										Title:    "Structured",
										Caption:  "Cards & lanes",
										Selected: a.selected == 1,
										Animate:  true,
										Seed:     0.4,
										Action:   func() { a.selected = 1 },
									}.View(c, semantic, func() {
										ui.Box(c).W(ui.Pct(1)).H(ui.Px(64)).Bg(semantic.Surface.Panel).Draw(func(p *paint.Painter, b geom.RectF) {
											w := (b.W - 32) / 2
											p.FillRoundedRect(geom.RectF{X: 12, Y: 12, W: w, H: 40}, 6, semantic.Surface.Page.Paint())
											p.FillRoundedRect(geom.RectF{X: 20 + w, Y: 12, W: w, H: 40}, 6, semantic.Surface.Page.Paint())
										})
									})
								})
							})

							components.CreateArea{
								Key:     "create-demo",
								Label:   "New draft",
								Text:    "Create note",
								Animate: true,
							}.View(c, semantic)
						})
					})
				})
		})
	})
}

func (a *devApp) retarget(now time.Time) {
	a.trans.Retarget(a.settings.Semantic(), now)
}

func intStr(v int) string {
	if v == 0 {
		return "0"
	}
	var buf [12]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	return string(buf[i:])
}
