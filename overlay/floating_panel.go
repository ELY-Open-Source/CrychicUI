package overlay

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FloatingPanelOptions tune a FloatingPanel.
type FloatingPanelOptions struct {
	// Height is the area's height; zero gives the default.
	Height float32
}

// FloatingPanel drags anywhere and springs back inside.
func FloatingPanel(title string, at *ui.Signal[ui.Point], o FloatingPanelOptions, content func()) ui.Element {
	bad := fmt.Sprintf("overlay: FloatingPanel %q needs a finite place, height and content", title)
	if title == "" || at == nil || content == nil || !finite(o.Height) || o.Height < 0 {
		panic(bad)
	}
	ui.Effect(func() {
		if p := at.Get(); !finite(p.X) || !finite(p.Y) {
			panic(bad)
		}
	})
	root := area(o.Height)
	return root.Children(func() {
		panel := ui.Column().BaseStyle(s.Width(240), s.Padding(12), s.Gap(8)).Style(corner, popped, s.Radius(kit.Radius(1)))
		// No bounds hold it until both are laid out.
		room, rest, held := &ui.Rect{W: 1e6, H: 1e6}, at.Peek(), false
		space, size := root.Size(), panel.Size()
		ui.Watch(func() ui.Rect {
			a, p := space.Get(), size.Get()
			if a.Width == 0 || p.Width == 0 {
				return *room
			}
			return ui.Rect{W: max(0, a.Width-p.Width), H: max(0, a.Height-p.Height)}
		}, func(r, _ ui.Rect) {
			*room = r
			p := at.Peek()
			at.Set(ui.Point{X: min(max(p.X, 0), r.W), Y: min(max(p.Y, 0), r.H)})
		})
		panel.Role(ui.RoleGroup).Label(title).Draggable(at, ui.DraggableOptions{Animation: ui.Bouncy, Bounds: room,
			OnDragEnd: func(ui.Point) { held = true },
			OnSettle: func(p ui.Point) {
				moved := held && p != rest
				held, rest = false, p
				if moved {
					root.SetChanged()
					sound.Play(sound.Drop)
					kit.Log("FloatingPanel", "moved")
				}
			}})
		panel.Focusable().OnKey(func(k ui.KeyEvent) bool {
			step, ok := arrows[k.Key]
			// Arrows inside the content are the content's.
			if !ok || k.Mods != 0 || !panel.Focused() {
				return false
			}
			p := at.Peek()
			to := ui.Point{X: min(max(p.X+step.X, 0), room.W), Y: min(max(p.Y+step.Y, 0), room.H)}
			if to != p {
				rest = to
				at.Set(to)
				root.SetChanged()
				sound.Play(sound.Drop)
				kit.Log("FloatingPanel", "moved")
			}
			return true
		})
		panel.Children(func() {
			ui.Box().BaseStyle(line, s.Gap(8)).Style(filled).Children(func() {
				glyph("grip-horizontal").Style(s.TextColor(s.Palette.TextMuted))
				ui.Text(title).Style(bold, single)
			})
			content()
		})
	})
}

// arrows are the steps the keys move a panel by.
var arrows = map[ui.Key]ui.Point{ui.KeyLeft: {X: -8}, ui.KeyRight: {X: 8}, ui.KeyUp: {Y: -8}, ui.KeyDown: {Y: 8}}

var corner = s.Of(s.Position(s.Absolute), s.Left(0), s.Top(0))

// area is where a draggable moves; 0 means the default.
func area(height float32) ui.Element {
	root := ui.Box().BaseStyle(s.Height(320)).Style(filled, edged, s.Background(s.Palette.Surface), s.Radius(kit.Radius(1)))
	if height > 0 {
		root.Style(s.Height(height))
	}
	return root
}
