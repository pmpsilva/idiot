package main

import (
	"image"
	"testing"

	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

// guiHarness drives the GUI without opening a window.
type guiHarness struct {
	*gui
	router input.Router
	ops    op.Ops
}

func (h *guiHarness) frame() {
	h.ops.Reset()
	h.layout(layout.Context{
		Ops:         &h.ops,
		Source:      h.router.Source(),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(image.Pt(760, 480)),
	})
	h.router.Frame(&h.ops)
}

func TestGUIEveryToolRendersAndRuns(t *testing.T) {
	h := &guiHarness{gui: newGUI()}
	for i, v := range h.views {
		t.Run(v.name, func(t *testing.T) {
			v.nav.Click()
			h.frame()
			if h.selected != i {
				t.Fatalf("selected = %d, want %d", h.selected, i)
			}
			v.runBtn.Click()
			h.frame()
			if v.result == "" && v.err == nil {
				t.Error("running the tool produced neither a result nor an error")
			}
		})
	}
}

func TestGUICopyWritesResultToClipboard(t *testing.T) {
	h := &guiHarness{gui: newGUI()}
	v := h.views[0]
	v.runBtn.Click()
	h.frame()
	v.copyBtn.Click()
	h.frame()

	_, got, ok := h.router.WriteClipboard()
	if !ok || string(got) != v.result {
		t.Errorf("clipboard = %q (ok=%v), want %q", got, ok, v.result)
	}
}

func TestGUIEnterRunsTool(t *testing.T) {
	h := &guiHarness{gui: newGUI()}
	for i, v := range h.views {
		if v.name == "Luhn: append" {
			h.selected = i
		}
	}
	v := h.views[h.selected]
	h.frame()
	h.router.Source().Execute(key.FocusCmd{Tag: &v.input})
	h.frame()
	h.router.Queue(key.EditEvent{Text: "12345"})
	h.frame()
	h.router.Queue(key.Event{Name: key.NameReturn, State: key.Press})
	h.frame()

	if v.result != "123455" {
		t.Errorf("result = %q (err %v), want 123455", v.result, v.err)
	}
}
