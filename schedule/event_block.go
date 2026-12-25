package schedule

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	blockBase = s.Of(across, s.Gap(8), s.Padding(6, 8, 6, 12))
	lifted    = s.Of(s.Scale(1.02), s.Shadow(s.BoxShadow{Y: 6, Blur: 16, Color: kit.Shade(0.14)}))
)

// EventBlock moves by drag or Up and Down; cue Drop.
func EventBlock(event *ui.Signal[Event]) ui.Element {
	if event == nil {
		panic("schedule: EventBlock needs an event")
	}
	e := followEvent("EventBlock", event.Get).Get
	ink, hourH := tintOf(e), kit.Space(12)
	held, visualY := ui.NewSignal(false), ui.NewSignal(float32(0))
	root := ui.Box().Role(ui.RoleGroup).Label(func() string { return e().Title })
	root.Focusable().Value(func() string { return eventText(e(), zone(e())) })
	shift := func(hours int) {
		v, delta := event.Peek(), time.Duration(hours)*time.Hour
		v.Start, v.End = v.Start.Add(delta), v.End.Add(delta)
		event.Set(v)
		root.SetChanged()
	}
	dropped := func() {
		sound.Play(sound.Drop)
		kit.Log("EventBlock", "moved", "start", event.Peek().Start.Format("15:04"))
	}
	step := func(hours int) func() {
		return func() {
			shift(hours)
			dropped()
		}
	}
	root.OnShortcut(0, ui.KeyUp, step(-1)).OnShortcut(0, ui.KeyDown, step(1))
	var dragY float32
	moved := false
	dragged(root, func(dy float32) {
		held.Set(true)
		dragY += dy
		visualY.Set(visualY.Peek() + dy)
		hour := hourH()
		steps := int(dragY / hour)
		if steps == 0 {
			return
		}
		shift(steps)
		dragY -= float32(steps) * hour
		moved = true
	}, func() {
		dragY = 0
		held.Set(false)
		visualY.Set(0)
		if moved {
			moved = false
			dropped()
		}
	})
	root.BaseStyle(blockBase).Style(filled, eased, s.Radius(kit.Radius(1)), s.Overflow(s.Clip), s.Cursor(s.CursorGrab),
		s.Height(func() float32 { return float32(e().End.Sub(e().Start)) / float32(time.Hour) * hourH() }),
		s.Dynamic(func() s.Attr {
			lit := s.Background(ink().Alpha(0.24))
			if held.Get() {
				return lit
			}
			return s.Of(s.Background(ink().Alpha(0.14)), s.Hover(lit))
		}), s.Y(visualY), s.When(held, lifted))
	return barred(root, 1, ink).Children(func() {
		ui.Column().BaseStyle(s.Gap(2)).Style(flexible, s.TextColor(blend(ink, 0.35))).Children(func() {
			ui.Text(func() string { return e().Title }).Style(rem(0.8), bold, oneLine)
			kit.Numeric(func() string { return eventText(e(), zone(e())) }).Style(rem(0.7))
			ui.Show(func() bool { return e().Place != "" }, func() {
				ui.Text(func() string { return e().Place }).Style(rem(0.7), oneLine, s.Opacity(0.8))
			})
		})
		glyph("grip-vertical", 14).Style(s.TextColor(ink))
	})
}

// dragged runs move per step, zero at the press.
func dragged(el ui.Element, move func(dy float32), end func()) {
	down, last := false, float32(0)
	el.OnPointer(func(ev ui.PointerEvent) {
		switch {
		case ev.Kind == ui.PointerPress && ev.Button == 0:
			down, last = true, ev.Window.Y
			move(0)
		case ev.Kind == ui.PointerMove && down:
			dy := ev.Window.Y - last
			last = ev.Window.Y
			move(dy)
		case down && (ev.Kind == ui.PointerRelease || ev.Kind == ui.PointerCancel):
			down = false
			end()
		}
	})
}
