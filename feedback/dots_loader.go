package feedback

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DotsLoader is three dots bouncing in turn.
func DotsLoader(label string) ui.Element {
	return loader("DotsLoader", label, 40, 24, func(p *ui.Painter, r ui.Rect) {
		d, ms := r.W/5, float64(p.Now().UnixMilli()%1200)
		for i := range 3 {
			phase := math.Mod(ms/1200-float64(i)*0.15+1, 1)
			lift := float32(math.Max(0, math.Sin(phase*2*math.Pi))) * d
			x := r.X + float32(i)*d*2
			p.Fill(ui.Rect{X: x, Y: r.Y + d*2 - lift, W: d, H: d}, s.Palette.Accent.Alpha(0.5+0.5*lift/d), d/2)
		}
	})
}
