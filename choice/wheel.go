package choice

import (
	"math"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	wheelBase = s.Of(s.Height(160), s.MinWidth(120))
	wheelLook = s.Of(s.Overflow(s.Clip), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	wheelBand = s.Of(s.Position(s.Absolute), s.Background(s.Palette.Surface))
	wheelRows = s.Of(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Cursor(s.CursorGrab))
)

// wheelPlace is what decides where a wheel rests.
type wheelPlace struct {
	n, at int
	row   float32
}

// wheelSpin is where a wheel shows and where it goes.
type wheelSpin struct {
	at, to ui.Point
	held   bool
}

// Wheel is a snapping picker wheel that ticks per row.
func Wheel[V ui.ListValue[string]](label string, items V, selected *ui.Signal[string]) ui.Element {
	read := options("Wheel", items)
	oneOf("Wheel needs a label and a valid selection", label, read, same, selected)
	row := kit.Space(8)
	index := func() int { return max(0, slices.Index(read(), selected.Get())) }
	place := func() wheelPlace { return wheelPlace{len(read()), index(), row()} }
	root := ui.Box().Focusable().Label(label).Role(ui.RoleSlider).BaseStyle(wheelBase).Style(wheelLook, s.Radius(kit.Radius(1)))
	ui.Effect(func() { root.Range(0, float64(len(read())-1), float64(index())).Step(1) })

	now := ui.Untrack(place)
	rest := func() ui.Point { return ui.Point{Y: -float32(now.at) * now.row} }
	reach := func() ui.Rect { return ui.Rect{Y: -float32(now.n-1) * now.row, H: float32(now.n-1) * now.row} }
	at := func(p ui.Point) int { return min(now.n-1, max(0, int(math.Round(float64(-p.Y/now.row))))) }
	bounds := reach()
	off, spun, held := ui.NewSignal(rest()), ui.NewSignal(rest()), ui.NewSignal(false)
	follow := func(p wheelPlace) {
		moved := p.at != now.at || p.row != now.row
		now = p
		bounds = reach()
		if moved {
			off.Set(rest())
		}
	}
	ui.Watch(place, func(p, _ wheelPlace) { follow(p) })

	user, tick := false, now.at
	turn := func(event string, i int) {
		selected.Set(ui.Untrack(read)[i])
		root.SetChanged()
		// The caller may have refused it.
		follow(ui.Untrack(place))
		user = spun.Peek() != off.Peek()
		kit.Log("Wheel", event, "index", i)
	}
	ui.Watch(func() wheelSpin { return wheelSpin{spun.Get(), off.Get(), held.Get()} }, func(w, _ wheelSpin) {
		user = user || w.held
		if i := at(w.at); i != tick {
			tick = i
			if user {
				sound.Play(sound.Tick)
			}
		}
		if w.held {
			return
		}
		if i := at(w.to); i != ui.Untrack(index) {
			now.at = i
			turn("dragged", i)
		}
		if w.at == w.to {
			user = false
		}
	})
	step := func(by int) {
		if i := min(now.n-1, max(0, now.at+by)); i != now.at {
			turn("keyed", i)
		}
	}
	var scrolled float32
	root.OnScroll(func(ev ui.ScrollEvent) bool {
		scrolled += ev.DY
		by := int(scrolled / now.row)
		scrolled -= float32(by) * now.row
		step(by)
		return true
	}).OnShortcut(0, ui.KeyDown, func() { step(1) }).OnShortcut(0, ui.KeyUp, func() { step(-1) })

	return root.Children(func() {
		side := kit.Space(1)
		ui.Box().BaseStyle(s.Height(32)).Style(wheelBand, s.Top(kit.Space(16)), s.Left(side), s.Right(side), s.Radius(kit.Radius(1)))
		rows := ui.Column().Style(wheelRows, s.Top(kit.Space(16))).Draggable(off, ui.DraggableOptions{
			Axis: s.Vertical, Bounds: &bounds, Animation: ui.Snappy, Dragging: held, Shown: spun,
			Snap: func(p ui.Point) ui.Point { return ui.Point{Y: -float32(at(p)) * now.row} },
		})
		rows.Children(func() {
			ui.For(read, same, func(item string) {
				i := ui.NewMemo(func() int { return slices.Index(read(), item) })
				away := func() float32 { return float32(math.Abs(float64(float32(i.Get())*row()+spun.Get().Y))) / row() }
				ui.Text(item).BaseStyle(s.Height(32), s.Padding(8, 12)).Style(single, s.TextAlign(s.Center),
					s.Opacity(func() float32 { return max(0.25, 1-0.3*away()) }), s.Scale(func() float32 { return max(0.8, 1-0.06*away()) }))
			})
		})
	})
}
