package game

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// JoystickOptions word the stick.
type JoystickOptions struct{ Label string }

var (
	thumbBase = s.Of(centered, s.Size(56))
	thumbLook = s.Of(placed, pill, eased, s.Cursor(s.CursorGrab), s.Background(s.Palette.Accent), s.Hover(s.Background(s.Palette.AccentHover)),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: s.Palette.Text.Alpha(0.12)}))
	thumbHeld = s.Of(s.Background(s.Palette.AccentHover), s.Shadow(s.BoxShadow{Y: 4, Blur: 9, Color: s.Palette.Text.Alpha(0.2)}))
)

// Joystick drags a thumb in a circle; release springs home.
func Joystick(x, y *ui.Signal[float32], o JoystickOptions) ui.Element {
	def(&o.Label, "Joystick")
	bad := fmt.Sprintf("game: Joystick %q needs x and y in -1..1", o.Label)
	if x == nil || y == nil {
		panic(bad)
	}
	held, reach := ui.NewSignal(false), kit.Space(11)
	type goal struct {
		x, y float32
		held bool
	}
	at := ui.NewMemo(func() goal {
		v := goal{x.Get(), y.Get(), held.Get()}
		// Written as in-range tests so NaN fails them.
		if !(v.x >= -1 && v.x <= 1 && v.y >= -1 && v.y <= 1) {
			panic(bad)
		}
		return goal{v.x * reach(), v.y * reach(), v.held}
	})
	start := ui.Untrack(at.Get)
	px, py := ui.NewAnimated(start.x, ui.Bouncy), ui.NewAnimated(start.y, ui.Bouncy)
	ui.Watch(at.Get, func(v, _ goal) {
		spring := ui.Bouncy
		if v.held {
			spring = ui.Snappy
		}
		px.Animate(v.x, spring)
		py.Animate(v.y, spring)
	})
	root := ui.Box().BaseStyle(s.Size(144)).Style(kept).Role(ui.RoleGroup)
	root.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		cx, cy, u := r.X+r.W/2, r.Y+r.H/2, r.W/36
		p.FillPath(ring(cx, cy, r.W/2), s.Palette.SurfaceHover)
		p.StrokePath(ring(cx, cy, r.W/2-u/2), u/2, s.Palette.Border)
		p.StrokePath(ring(cx, cy, 5.5*u), u/4, s.Palette.Border.Alpha(0.6))
		if dx, dy := px.Peek(), py.Peek(); dx != 0 || dy != 0 {
			var arm ui.Path
			arm.MoveTo(cx, cy).LineTo(cx+dx, cy+dy)
			p.StrokePath(&arm, 1.5*u, s.Palette.Accent.Alpha(0.3))
		}
	}))
	repaint(root, px.Get)
	repaint(root, py.Get)
	var last, off ui.Point
	drag := func(to ui.Point) {
		nx, ny, most := off.X+to.X-last.X, off.Y+to.Y-last.Y, ui.Untrack(reach)
		last = to
		if d := float32(math.Hypot(float64(nx), float64(ny))); d > most {
			nx, ny = nx*most/d, ny*most/d
		}
		if (ui.Point{X: nx, Y: ny}) == off {
			return
		}
		off = ui.Point{X: nx, Y: ny}
		x.Set(max(-1, min(1, nx/most)))
		y.Set(max(-1, min(1, ny/most)))
		root.SetChanged()
	}
	release := func() {
		held.Set(false)
		if x.Peek() == 0 && y.Peek() == 0 {
			return
		}
		x.Set(0)
		y.Set(0)
		root.SetChanged()
		sound.Play(sound.Tick)
		kit.Log("Joystick", "released")
	}
	return root.Children(func() {
		ui.ButtonBase().BaseStyle(thumbBase).Label(o.Label).Style(thumbLook, s.Left(reach), s.Top(reach), s.When(held, thumbHeld),
			ui.LivePose(ui.AnimatedPose{X: px, Y: py})).OnPointer(func(ev ui.PointerEvent) {
			switch {
			case ev.Kind == ui.PointerPress && ev.Button == 0:
				v := at.Peek()
				last, off = ev.Window, ui.Point{X: v.x, Y: v.y}
				held.Set(true)
			case !held.Peek():
			case ev.Kind == ui.PointerMove:
				drag(ev.Window)
			case ev.Kind == ui.PointerCancel || ev.Kind == ui.PointerRelease && ev.Button == 0:
				release()
			}
		})
	})
}
