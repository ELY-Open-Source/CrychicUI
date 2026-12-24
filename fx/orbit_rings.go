package fx

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

// OrbitRings turns dots on concentric rings behind content.
func OrbitRings(content func()) ui.Element {
	return backdrop(content, 12*time.Second, func(p *ui.Painter, r ui.Rect, k float32) {
		t := p.Theme()
		cols := palette(t)[:3]
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		for i, col := range cols {
			d := min(r.W, r.H) / 2 * float32(i+1) / (float32(len(cols)) + 0.5)
			var ring ui.Path
			p.StrokePath(ring.Circle(cx, cy, d), 1, t.Border)
			turns := float64(len(cols) - i)
			if i%2 == 1 {
				turns = -turns
			}
			a := 2 * math.Pi * (float64(rnd(i, 1)) + float64(k)*turns)
			var dot ui.Path
			p.FillPath(dot.Circle(cx+d*float32(math.Cos(a)), cy+d*float32(math.Sin(a)), t.Space(1)), col)
		}
	})
}
