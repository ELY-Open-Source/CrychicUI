package fx

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

// Waves moves layered sine lines behind content.
func Waves(content func()) ui.Element {
	return backdrop(content, 8*time.Second, func(p *ui.Painter, r ui.Rect, k float32) {
		t := p.Theme()
		amp, step := t.Space(3), t.Space(2)
		n := max(1, int(math.Ceil(float64(r.W/step))))
		for i, col := range palette(t)[:3] {
			base := r.Y + r.H*(0.35+0.15*float32(i))
			var line ui.Path
			for j := range n + 1 {
				f := float32(j) / float32(n)
				w := math.Sin(2 * math.Pi * (float64(f)*(1+0.5*float64(i)) + float64(k)*float64(i+1)))
				if x, y := r.X+r.W*f, base+amp*float32(w); j == 0 {
					line.MoveTo(x, y)
				} else {
					line.LineTo(x, y)
				}
			}
			p.StrokePath(&line, t.Space(0.375), col.Alpha(0.6))
		}
	})
}
