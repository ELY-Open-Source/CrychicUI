package motion

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var redraw = replay(450*time.Millisecond, ui.EaseOut)

// DrawCheck draws a check stroke each time run changes.
func DrawCheck(label string, run func() uint64) ui.Element {
	if label == "" {
		panic("motion: DrawCheck needs a label")
	}
	k := ui.NewAnimated(0, ui.Animation{})
	onChange("DrawCheck", run, func(run uint64) {
		k.Play(redraw)
		sound.Play(sound.Success)
		kit.Log("DrawCheck", "drawn", "run", run)
	})
	root := ui.Box().BaseStyle(s.Size(48)).Style(s.NoShrink(true)).Role(ui.RoleImage).Label(label)
	ui.Effect(func() {
		k.Get()
		root.Repaint()
	})
	return root.Draw(func(p *ui.Painter, r ui.Rect) {
		t, k := p.Theme(), k.Peek()
		w := t.Space(1)
		cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, (r.W-w)/2
		var ring, mark ui.Path
		p.StrokePath(ring.Circle(cx, cy, rad), w, t.Resolve(t.Success).Mix(t.Resolve(t.Border), 1-k))
		if k > 0 {
			mark.MoveTo(r.X+0.28*r.W, r.Y+0.52*r.H).LineTo(r.X+0.44*r.W, r.Y+0.68*r.H).LineTo(r.X+0.72*r.W, r.Y+0.36*r.H)
			p.StrokePath(mark.Trim(0, k), w, t.Success)
		}
	})
}
