package fx

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

// Aurora moves soft bands of theme colors behind content.
func Aurora(content func()) ui.Element {
	return backdrop(content, 12*time.Second, func(p *ui.Painter, r ui.Rect, k float32) {
		t := p.Theme()
		amp, step := t.Space(5), t.Space(2)
		for i, col := range palette(t)[:3] {
			base := r.Y + r.H*(0.25+0.15*float32(i))
			var band ui.Path
			band.MoveTo(r.X, r.Y+r.H)
			n := max(1, int(math.Ceil(float64(r.W/step))))
			for j := range n + 1 {
				f := float32(j) / float32(n)
				w := math.Sin(2 * math.Pi * (float64(f)*1.2 + float64(k) + float64(i)/3))
				band.LineTo(r.X+r.W*f, base+amp*float32(w))
			}
			band.LineTo(r.X+r.W, r.Y+r.H).Close()
			p.FillPathGradient(&band, ui.LinearGradient{From: col.Alpha(0.3), To: col.Alpha(0), Angle: 180})
		}
	})
}
