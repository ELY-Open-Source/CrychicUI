package display

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScoreOptions tune a Score.
type ScoreOptions struct {
	// Max is the full ring; zero is 100.
	Max float64
}

var scoreBase = s.Of(s.AlignSelf(s.Start), s.Size(64, 64), s.Align(s.Center), s.Justify(s.Center))

// Score draws a number ring to its value.
func Score[V ui.FloatValue](value V, o ScoreOptions) ui.Element {
	if o.Max == 0 {
		o.Max = 100
	}
	const bad = "display: Score value must fit Max"
	if !finite(o.Max) || o.Max <= 0 {
		panic(bad)
	}
	at := checked(number(value, "Score", "value"), func(v float64) bool { return v >= 0 && v <= o.Max }, bad)
	shown := ui.AnimateTo(func() float32 { return float32(at.Get() / o.Max) }, ui.Snappy)
	label := formatNumber(at.Get)
	root := ui.Box().BaseStyle(scoreBase).Role(ui.RoleMeter).Range(0, o.Max, at).Value(label)
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		// The stroke is 2 of the ring's 64 DIPs.
		stroke := r.W / 32
		ring := (&ui.Path{}).Circle(r.X+r.W/2, r.Y+r.H/2, r.W/2-stroke)
		p.StrokePath(ring, stroke, s.Palette.Border)
		if to := shown.Peek(); to > 0 {
			p.StrokePath(ring.Trim(0, to), stroke, s.Palette.Accent)
		}
	})
	ui.Effect(func() {
		shown.Get()
		root.Repaint()
	})
	return root.Children(func() { kit.Numeric(label).Style(s.FontWeight(s.Bold)) })
}
