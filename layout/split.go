package layout

import (
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// split sets two panes around a divider that drags.
func split(name string, vertical bool, size *ui.Signal[float32], first, second func()) ui.Element {
	bad := "layout: " + name + " needs a finite, non-negative size"
	switch {
	case size == nil:
		panic(bad)
	case first == nil:
		panic("layout: " + name + " requires non-nil first")
	case second == nil:
		panic("layout: " + name + " requires non-nil second")
	}
	lay, back, forth := ui.Split, ui.KeyLeft, ui.KeyRight
	if vertical {
		lay, back, forth = ui.SplitVertical, ui.KeyUp, ui.KeyDown
	}
	c, gutter := ui.Current(), kit.Space(2)
	var left, right ui.Element
	root := lay(size,
		func() { left = ui.Column().Style(filled).Children(first) },
		func() { right = ui.Column().Style(filled).Children(second) })
	root.Collapsed(func() bool { return size.Get() == 0 }).Style(filled)
	ui.Effect(func() { root.Gap(gutter()).Handle(gutter()) })
	ui.Effect(func() {
		if v := size.Get(); !(v >= 0 && v <= math.MaxFloat32) {
			panic(bad)
		}
	})
	// divider is the gap between the panes, in root's box.
	divider := func() ui.Rect {
		a, b, box := left.LayoutBounds(), right.LayoutBounds(), root.LayoutBounds()
		if vertical {
			y := a.Y + a.H
			return ui.Rect{X: a.X - box.X, Y: y - box.Y, W: a.W, H: b.Y - y}
		}
		x := min(a.X+a.W, b.X+b.W)
		return ui.Rect{X: x - box.X, Y: a.Y - box.Y, W: max(a.X, b.X) - x, H: a.H}
	}
	ended := func() {
		sound.Play(sound.Tick)
		kit.Log(name, "resized", "size", size.Peek())
	}
	// press is the last one, zero unless on the divider.
	var last, press ui.InputEvent
	grabbed, moved := false, false
	root.ObserveInput(func(e ui.InputEvent) {
		last = e
		root.Repaint()
		switch {
		case e.Kind == ui.InputPointerDown && !grabbed:
			press = ui.InputEvent{}
			if e.Button == 0 && divider().Contains(ui.Point{X: e.X, Y: e.Y}) {
				// A finger may scroll: the next paint tells.
				press, grabbed = e, e.Pointer != ui.PointerTouch
			}
		case e.Kind == ui.InputPointerUp:
			moved = !e.Canceled && (moved || grabbed && (e.X != press.X || e.Y != press.Y))
			grabbed = false
		}
	})
	// A pane that leaves still paints its exit.
	ui.OnCleanup(func() { grabbed, moved = false, false })
	root.OnChange(func() {
		arrow := last.Kind == ui.InputKeyDown && (last.Key == back || last.Key == forth)
		if arrow && !last.Repeat {
			ended()
		}
		moved = moved || !arrow
	})
	return root.Draw(func(p *ui.Painter, r ui.Rect) {
		// The first read makes root take the pointer for good.
		over := p.Hovered()
		// A later change is no longer this key's.
		last = ui.InputEvent{}
		if size.Peek() > 0 {
			// Split draws its line only while hovered or dragged.
			d := divider()
			line := ui.Rect{X: r.X + d.X + (d.W-1)/2, Y: r.Y + d.Y, W: 1, H: d.H}
			if vertical {
				line = ui.Rect{X: r.X + d.X, Y: r.Y + d.Y + (d.H-1)/2, W: d.W, H: 1}
			}
			p.Fill(line, s.Palette.Border, 0)
		}
		// Split tells no drag end; the paint after it does.
		if p.Pressed() {
			grabbed = press.Kind != 0
			moved = moved || grabbed && !over
			return
		}
		// Outside is a release there; a finger may have scrolled.
		if moved || grabbed && !over && !p.Disabled() && press.Pointer != ui.PointerTouch {
			c.Post(ended)
		}
		grabbed, moved = false, false
	})
}
