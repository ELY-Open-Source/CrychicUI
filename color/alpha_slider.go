package color

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	alphaBase  = s.Of(s.Justify(s.Center), s.Width(256), s.Height(24), s.Padding(0, 12))
	alphaTrack = s.Of(s.Direction(s.Horizontal), s.Height(12))
)

// AlphaSlider sets a color's opacity over a checkered track.
func AlphaSlider(label string, value *ui.Signal[s.Color]) ui.Element {
	if label == "" || value == nil {
		panic("color: AlphaSlider needs a label and a color")
	}
	col := follow(value)
	share := func(a uint8) float64 { return float64(a) / 255 }
	alpha := func(a float64) uint8 { return uint8(a*255 + 0.5) }
	a, step := ui.NewSignal(share(col.Peek().A)), int(col.Peek().A)/13
	// An edit the caller refused changes a alone.
	ui.Watch(func() [2]uint8 { return [2]uint8{alpha(a.Get()), col.Get().A} }, func(v, _ [2]uint8) {
		if v[0] != v[1] {
			a.Set(share(v[1]))
		}
	})
	root := ui.SliderBase(a, 0, 1, ui.SliderOptions{Step: 0.01}).BaseStyle(alphaBase).Label(label)
	held := drag(root, func(ui.PointerEvent) {})
	root.OnChange(func() {
		next := col.Peek()
		next.A = alpha(a.Peek())
		value.Set(next)
		if n := int(next.A) / 13; !held.Peek() || n != step {
			step = n
			sound.Play(sound.Tick)
			kit.Log("AlphaSlider", "moved", "step", n)
		}
	})
	// The empty head marks the track's start, right or left.
	var track, head ui.Element
	root.Children(func() {
		track = ui.Box().BaseStyle(alphaTrack).Style(s.Width(s.Fill)).Children(func() { head = ui.Box() })
	})
	shown := ui.AnimateTo(func() float32 { return float32(a.Get()) }, ui.Snappy)
	grip := gripped(held)
	ui.Effect(func() {
		col.Get()
		shown.Get()
		grip.Get()
		root.Repaint()
	})
	return root.Draw(func(p *ui.Painter, r ui.Rect) {
		box, line := root.LayoutBounds(), track.LayoutBounds()
		bar := ui.Rect{X: r.X + line.X - box.X, Y: r.Y + line.Y - box.Y, W: line.W, H: line.H}
		to, at := col.Peek(), shown.Peek()
		to.A = 255
		from := to.Alpha(0)
		if head.LayoutBounds().X > line.X {
			from, to, at = to, from, 1-at
		}
		p.Clip(bar, bar.H/2, func() {
			checker(p, bar)
			p.FillGradient(bar, ui.LinearGradient{From: from, To: to, Angle: 90}, 0)
		})
		var k ui.Path
		p.FillPath(k.Circle(bar.X+bar.W*at, r.Y+r.H/2, (r.H/2-1)*(0.85+0.15*grip.Peek())), s.Palette.Background)
		p.StrokePath(&k, 1, s.Palette.Border)
	})
}
