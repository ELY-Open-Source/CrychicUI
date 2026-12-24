package motion

import (
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WaveText bobs the letters of text in a travelling wave.
func WaveText[V ui.StringValue](text V) ui.Element {
	read, c, amp := words(text, "motion: WaveText needs text"), ui.Current(), kit.Space(1)
	line, start := letters(read), c.Now()
	root := ui.Box().Role(ui.RoleText).Label(read).
		Style(s.Width(func() float32 { return line.Get().w }), s.Height(func() float32 { return line.Get().h + 2*amp() }))
	ui.Effect(func() {
		line.Get()
		root.Repaint()
	})
	return root.Draw(func(p *ui.Painter, r ui.Rect) {
		phase, high := p.Now().Sub(start).Seconds()/1.2, p.Theme().Space(1)
		for i, g := range line.Peek().letters {
			var dy float32
			if !p.ReduceMotion() {
				dy = -high * float32(math.Sin(2*math.Pi*(phase-float64(i)*0.08)))
			}
			p.Text(g.shape, r.X+g.x, r.Y+high+dy, s.Palette.Text)
		}
		if !p.ReduceMotion() {
			p.AnimationFrame()
		}
	})
}
