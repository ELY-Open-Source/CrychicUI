package color

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// tone is a color's hue, saturation and value.
type tone struct{ h, s, v float64 }

// ShadePad sets saturation across and value up.
func ShadePad(label string, value *ui.Signal[s.Color]) ui.Element {
	if label == "" || value == nil {
		panic("color: ShadePad needs a label and a color")
	}
	col := follow(value)
	split := func(c s.Color) (t tone) {
		t.h, t.s, t.v = hsv(c)
		return t
	}
	made := col.Peek()
	now := ui.NewSignal(split(made))
	show := func(v, _ s.Color) {
		if v == made {
			return
		}
		made = v
		next := split(v)
		if next.s == 0 || next.v == 0 {
			next.h = now.Peek().h
		}
		now.Set(next)
	}
	ui.Watch(col.Get, show)
	root := ui.Box().BaseStyle(s.Size(192, 128)).Style(s.NoShrink(true), s.Radius(kit.Radius(1)), s.Cursor(s.CursorPointer)).
		Focusable().Role(ui.RoleSlider).Label(label).Range(0, 100, func() float64 { return now.Get().s * 100 })
	tenths := func(t tone) [2]int { return [2]int{int(t.s * 10), int(t.v * 10)} }
	bucket := tenths(now.Peek())
	set := func(ns, nv float64, keyed bool) {
		was := now.Peek()
		next := tone{was.h, max(0, min(ns, 1)), max(0, min(nv, 1))}
		if next == was {
			return
		}
		now.Set(next)
		if c := fromHSV(next.h, next.s, next.v, made.A); c != made {
			made = c
			value.Set(c)
			root.SetChanged()
			// The caller may have refused it.
			show(col.Peek(), c)
		}
		if b := tenths(next); keyed || b != bucket {
			bucket = b
			sound.Play(sound.Tick)
			kit.Log("ShadePad", "moved", "s", b[0], "v", b[1])
		}
	}
	root.OnKey(func(k ui.KeyEvent) bool {
		t := now.Peek()
		switch {
		case k.Mods != 0:
			return false
		case k.Key == ui.KeyRight:
			set(t.s+0.01, t.v, true)
		case k.Key == ui.KeyLeft:
			set(t.s-0.01, t.v, true)
		case k.Key == ui.KeyUp:
			set(t.s, t.v+0.01, true)
		case k.Key == ui.KeyDown:
			set(t.s, t.v-0.01, true)
		default:
			return false
		}
		return true
	})
	held := drag(root, func(ev ui.PointerEvent) {
		box := root.LayoutBounds()
		set(float64(ev.X/box.W), float64(1-ev.Y/box.H), false)
	})
	grip := gripped(held)
	ui.Effect(func() {
		now.Get()
		grip.Get()
		root.Repaint()
	})
	white, black := s.RGB(255, 255, 255), s.RGB(0, 0, 0)
	return kit.Arrive(root, kit.From{Scale: 0.96, Fade: 1}, 0).Draw(func(p *ui.Painter, r ui.Rect) {
		t := now.Peek()
		p.Clip(r, p.Theme().Radius, func() {
			p.FillGradient(r, ui.LinearGradient{From: white, To: fromHSV(t.h, 1, 1, 255), Angle: 90}, 0)
			p.FillGradient(r, ui.LinearGradient{From: black.Alpha(0), To: black, Angle: 180}, 0)
			var k ui.Path
			p.StrokePath(k.Circle(r.X+r.W*float32(t.s), r.Y+r.H*float32(1-t.v), r.H/16*(1+0.2*grip.Peek())), 2, white)
		})
	})
}
