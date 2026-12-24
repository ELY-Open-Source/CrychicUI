package overlay

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PiPBoxOptions tune a PiPBox.
type PiPBoxOptions struct {
	// Height is the area's height; zero gives the default.
	Height float32
}

// PiPBox is thrown to a corner, 0 to 3.
func PiPBox(label string, corner *ui.Signal[int], o PiPBoxOptions, content func()) ui.Element {
	bad := fmt.Sprintf("overlay: PiPBox %q needs a corner 0..3, a finite height and content", label)
	if label == "" || corner == nil || content == nil || !finite(o.Height) || o.Height < 0 {
		panic(bad)
	}
	ui.Effect(func() {
		if !valid(corner.Get(), 4) {
			panic(bad)
		}
	})
	root := area(o.Height)
	return root.Children(func() {
		box := ui.ButtonBase().BaseStyle(s.Size(160, 96)).Label(label)
		thrown(root, box, corner)
		box.Children(content)
	})
}

// thrown lets the pointer and arrows send box to corners.
func thrown(root, box ui.Element, at *ui.Signal[int]) {
	pad, w, h, size := kit.Space(3), kit.Space(40), kit.Space(24), root.Size()
	room, drag, held := &ui.Rect{}, ui.NewSignal(ui.Point{}), false
	spot := func(i int) ui.Point {
		return ui.Point{X: room.X + room.W*float32(i%2), Y: room.Y + room.H*float32(i/2)}
	}
	type place struct {
		room ui.Rect
		at   int
	}
	ui.Watch(func() place {
		a := size.Get()
		return place{ui.Rect{X: pad(), Y: pad(), W: max(0, a.Width-w()-2*pad()), H: max(0, a.Height-h()-2*pad())}, at.Get()}
	}, func(p, _ place) {
		*room = p.room
		drag.Set(spot(p.at))
	})
	land := func(i int) {
		at.Set(i)
		root.SetChanged()
		sound.Play(sound.Drop)
		kit.Log("PiPBox", "corner", "index", i)
	}
	box.Style(corner, popped, s.Radius(kit.Radius(1)), s.Overflow(s.Clip)).OnKey(func(k ui.KeyEvent) bool {
		to := at.Peek()
		switch {
		case k.Mods != 0:
			return false
		case k.Key == ui.KeyLeft:
			to &^= 1
		case k.Key == ui.KeyRight:
			to |= 1
		case k.Key == ui.KeyUp:
			to %= 2
		case k.Key == ui.KeyDown:
			to = to%2 + 2
		default:
			return false
		}
		if to != at.Peek() {
			land(to)
		}
		return true
	})
	box.Draggable(drag, ui.DraggableOptions{Animation: ui.Bouncy, Bounds: room,
		Snap:      func(p ui.Point) ui.Point { return ui.Nearest(spot(0), spot(1), spot(2), spot(3))(p) },
		OnDragEnd: func(ui.Point) { held = true },
		OnSettle: func(p ui.Point) {
			if !held {
				return
			}
			held = false
			for i := range 4 {
				if p == spot(i) && i != at.Peek() {
					land(i)
					return
				}
			}
		}})
}
