package fx

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

// Fireworks rises shells that open into sparks when run changes.
func Fireworks(run func() uint64, content func()) ui.Element {
	if run == nil {
		panic("fx: Fireworks requires non-nil run")
	}
	const shells, sparks, climb = 3, 16, 0.35
	o := show{name: "Fireworks", event: "launched", life: 1800 * time.Millisecond}
	return burst(run, content, o, func(p *ui.Painter, r ui.Rect, k float32) {
		t := p.Theme()
		cols, dot, reach := palette(t), t.Space(0.75), t.Space(14)
		for i := range shells {
			u := min(max((k-float32(i)*0.15)/0.7, 0), 1)
			if u == 0 || u == 1 {
				continue
			}
			x, top := r.X+r.W*(0.25+0.25*float32(i)), r.Y+r.H*(0.25+0.1*rnd(i, 1))
			col := cols[i%len(cols)]
			if u < climb {
				f := ui.EaseOut(u / climb)
				var shell ui.Path
				p.FillPath(shell.Circle(x, r.Y+r.H-(r.Y+r.H-top)*f, dot), col)
				continue
			}
			e := ui.EaseOut((u - climb) / (1 - climb))
			for j := range sparks {
				a := 2 * math.Pi * float64(j) / sparks
				sx := x + reach*e*float32(math.Cos(a))
				sy := top + reach*e*float32(math.Sin(a)) + reach*0.5*e*e
				var spark ui.Path
				p.FillPath(spark.Circle(sx, sy, dot*(1-e*0.5)), col.Alpha(1-e))
			}
		}
	})
}
