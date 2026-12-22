package main

import (
	"image"
	"image/color"
	"io"
	"log"
	"os"
	"strings"

	"gioui.org/app"
	"gioui.org/font"
	"gioui.org/font/gofont"
	"gioui.org/io/clipboard"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

var (
	sidebarColor = color.NRGBA{R: 0xF1, G: 0xF3, B: 0xF7, A: 0xFF}
	borderColor  = color.NRGBA{R: 0xB8, G: 0xBE, B: 0xCA, A: 0xFF}
	errorColor   = color.NRGBA{R: 0xB3, G: 0x26, B: 0x1E, A: 0xFF}
	noColor      = color.NRGBA{}
)

// toolView is the widget state of one tool. Each tool keeps its own input
// and result when the user switches between them.
type toolView struct {
	tool
	nav, runBtn, copyBtn     widget.Clickable
	input                    widget.Editor
	letters, digits, special widget.Bool
	output                   widget.Selectable
	result                   string
	err                      error
}

type gui struct {
	theme    *material.Theme
	views    []*toolView
	selected int
	navList  widget.List
	content  widget.List
}

func newGUI() *gui {
	th := material.NewTheme()
	th.Shaper = text.NewShaper(text.WithCollection(gofont.Collection()))

	g := &gui{theme: th}
	g.navList.Axis = layout.Vertical
	g.content.Axis = layout.Vertical
	for _, t := range tools {
		v := &toolView{tool: t}
		v.input.SingleLine = true
		v.input.Submit = true
		v.input.Filter = t.inputFilter
		v.input.SetText(t.defaultText)
		v.letters.Value, v.digits.Value, v.special.Value = true, true, true
		g.views = append(g.views, v)
	}
	return g
}

// runGUI opens the window and blocks until the process exits.
func runGUI() {
	go func() {
		w := new(app.Window)
		w.Option(
			app.Title("idiot"),
			app.Size(unit.Dp(760), unit.Dp(480)),
			app.MinSize(unit.Dp(560), unit.Dp(360)),
		)
		if err := newGUI().loop(w); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

func (g *gui) loop(w *app.Window) error {
	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			g.layout(gtx)
			e.Frame(gtx.Ops)
		}
	}
}

func (g *gui) layout(gtx layout.Context) layout.Dimensions {
	g.update(gtx)
	return layout.Flex{}.Layout(gtx,
		layout.Rigid(g.layoutSidebar),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(unit.Dp(24)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return g.layoutTool(gtx, g.views[g.selected])
			})
		}),
	)
}

// update applies pending clicks and key presses before drawing.
func (g *gui) update(gtx layout.Context) {
	for i, v := range g.views {
		if v.nav.Clicked(gtx) {
			g.selected = i
		}
	}
	g.views[g.selected].update(gtx)
}

func (g *gui) layoutSidebar(gtx layout.Context) layout.Dimensions {
	width := gtx.Dp(unit.Dp(180))
	gtx.Constraints = layout.Exact(image.Pt(width, gtx.Constraints.Max.Y))
	paint.FillShape(gtx.Ops, sidebarColor, clip.Rect{Max: gtx.Constraints.Max}.Op())

	return layout.UniformInset(unit.Dp(8)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return material.List(g.theme, &g.navList).Layout(gtx, len(g.views), func(gtx layout.Context, i int) layout.Dimensions {
			v := g.views[i]
			btn := material.Button(g.theme, &v.nav, v.name)
			if i != g.selected {
				btn.Background = noColor
				btn.Color = g.theme.Fg
			}
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return layout.Inset{Bottom: unit.Dp(4)}.Layout(gtx, btn.Layout)
		})
	})
}

func (v *toolView) update(gtx layout.Context) {
	run := v.runBtn.Clicked(gtx)
	for {
		e, ok := v.input.Update(gtx)
		if !ok {
			break
		}
		if _, submitted := e.(widget.SubmitEvent); submitted {
			run = true
		}
	}
	if run {
		v.execute()
	}
	if v.copyBtn.Clicked(gtx) && v.result != "" {
		gtx.Execute(clipboard.WriteCmd{
			Type: "application/text",
			Data: io.NopCloser(strings.NewReader(v.result)),
		})
	}
}

func (v *toolView) execute() {
	v.result, v.err = v.run(toolInput{
		text:    strings.TrimSpace(v.input.Text()),
		letters: v.letters.Value,
		digits:  v.digits.Value,
		special: v.special.Value,
	})
}

func (g *gui) layoutTool(gtx layout.Context, v *toolView) layout.Dimensions {
	th := g.theme
	rows := []layout.Widget{
		material.H5(th, v.name).Layout,
		material.Body1(th, v.description).Layout,
	}
	if v.inputLabel != "" {
		rows = append(rows, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(material.Body2(th, v.inputLabel).Layout),
				layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return bordered(gtx, material.Editor(th, &v.input, "").Layout)
				}),
			)
		})
	}
	if v.charOptions {
		rows = append(rows, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{}.Layout(gtx,
				layout.Rigid(material.CheckBox(th, &v.letters, "Letters").Layout),
				layout.Rigid(material.CheckBox(th, &v.digits, "Digits").Layout),
				layout.Rigid(material.CheckBox(th, &v.special, "Special").Layout),
			)
		})
	}
	rows = append(rows, material.Button(th, &v.runBtn, v.action).Layout)

	switch {
	case v.err != nil:
		msg := material.Body1(th, v.err.Error())
		msg.Color = errorColor
		rows = append(rows, msg.Layout)
	case v.result != "":
		rows = append(rows, func(gtx layout.Context) layout.Dimensions {
			return bordered(gtx, func(gtx layout.Context) layout.Dimensions {
				out := material.Body1(th, v.result)
				out.Font = font.Font{Typeface: "Go Mono"}
				out.WrapPolicy = text.WrapGraphemes
				out.State = &v.output
				return out.Layout(gtx)
			})
		}, material.Button(th, &v.copyBtn, "Copy").Layout)
	}

	return material.List(th, &g.content).Layout(gtx, len(rows), func(gtx layout.Context, i int) layout.Dimensions {
		return layout.Inset{Bottom: unit.Dp(14)}.Layout(gtx, rows[i])
	})
}

// bordered draws w inside a full-width outlined box.
func bordered(gtx layout.Context, w layout.Widget) layout.Dimensions {
	border := widget.Border{Color: borderColor, CornerRadius: unit.Dp(4), Width: unit.Dp(1)}
	return border.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return layout.UniformInset(unit.Dp(10)).Layout(gtx, w)
	})
}
