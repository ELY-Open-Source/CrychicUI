package color

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// wheel turns through the pure hues, back to the first.
var wheel = func() []ui.GradientStop {
	stops := make([]ui.GradientStop, 7)
	for i := range stops {
		stops[i] = ui.GradientStop{Color: fromHSV(float64(i)*60, 1, 1, 255), At: float32(i) / 6}
	}
	return stops
}()

// HueRing sets a hue by dragging round a ring.
func HueRing(label string, hue *ui.Signal[float64]) ui.Element {
	bad := func(h float64) bool { return !(h >= 0 && h < 360) }
	need := fmt.Sprintf("color: HueRing %q needs a hue from 0 to 360", label)
	if label == "" || hue == nil || bad(hue.Peek()) {
		panic(need)
	}
	root := ui.Box().BaseStyle(s.Size(144, 144)).Style(s.NoShrink(true), s.Cursor(s.CursorPointer)).
		Focusable().Role(ui.RoleSlider).Label(label).Range(0, 360, hue).Step(1)
	step := int(hue.Peek() / 15)
	set := func(h float64, keyed bool) {
		if h = math.Mod(h+360, 360); h == hue.Peek() {
			return
		}
		hue.Set(h)
		root.SetChanged()
		if n := int(h / 15); keyed || n != step {
			step = n
			sound.Play(sound.Tick)
			kit.Log("HueRing", "turned", "step", n)
		}
	}
	root.OnKey(func(k ui.KeyEvent) bool {
		switch {
		case k.Mods != 0:
			return false
		case k.Key == ui.KeyRight || k.Key == ui.KeyUp:
			set(math.Floor(hue.Peek())+1, true)
		case k.Key == ui.KeyLeft || k.Key == ui.KeyDown:
			set(math.Ceil(hue.Peek())-1, true)
		default:
			return false
		}
		return true
	})
	held := drag(root, func(ev ui.PointerEvent) {
		mid := root.LayoutBounds().W / 2
		set(math.Atan2(float64(ev.X-mid), float64(mid-ev.Y))*180/math.Pi, false)
	})
	grip := gripped(held)
	ui.Effect(func() {
		if bad(hue.Get()) {
			panic(need)
		}
		grip.Get()
		root.Repaint()
	})
	// 999 makes the box a circle.
	return kit.Arrive(root, kit.From{Scale: 0.9, Fade: 1}, 0).Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		w := r.W / 9
		cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, r.W/2-w/2
		var band ui.Path
		p.StrokePathConicGradient(band.Circle(cx, cy, rad), w, ui.ConicGradient{Stops: wheel})
		var core ui.Path
		p.FillPath(core.Circle(cx, cy, rad-w), fromHSV(hue.Peek(), 1, 1, 255))
		a := hue.Peek() * math.Pi / 180
		kx, ky := cx+rad*float32(math.Sin(a)), cy-rad*float32(math.Cos(a))
		var k ui.Path
		p.FillPath(k.Circle(kx, ky, (w/2-1)*(0.87+0.13*grip.Peek())), s.Palette.Background)
		p.StrokePath(&k, 2, s.Palette.Text)
	}))
}
