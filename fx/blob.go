package fx

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

// Blob morphs a soft shape behind content.
func Blob(content func()) ui.Element {
	const n = 48
	return backdrop(content, 10*time.Second, func(p *ui.Painter, r ui.Rect, phase float32) {
		t, k := p.Theme(), 2*math.Pi*float64(phase)
		cx, cy, base := r.X+r.W/2, r.Y+r.H/2, min(r.W, r.H)*0.32
		var blob ui.Path
		for j := range n {
			a := 2 * math.Pi * float64(j) / n
			d := base * float32(1+0.12*math.Sin(3*a+k)+0.08*math.Sin(5*a-2*k))
			if x, y := cx+d*float32(math.Cos(a)), cy+d*float32(math.Sin(a)); j == 0 {
				blob.MoveTo(x, y)
			} else {
				blob.LineTo(x, y)
			}
		}
		p.FillPathGradient(blob.Close(), ui.LinearGradient{From: t.Accent.Alpha(0.35), To: t.Success.Alpha(0.25), Angle: 135})
	})
}
