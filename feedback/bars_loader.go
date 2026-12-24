package feedback

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BarsLoader is equalizer bars rising and falling.
func BarsLoader(label string) ui.Element {
	return loader("BarsLoader", label, 36, 24, func(p *ui.Painter, r ui.Rect) {
		w, at := r.W/9, float64(p.Now().UnixMilli())/1000
		for i := range 5 {
			k := float32(0.3 + 0.7*(0.5+0.5*math.Sin(at*2*math.Pi*(0.9+0.23*float64(i))+float64(i))))
			h := r.H * k
			p.Fill(ui.Rect{X: r.X + float32(i)*w*2, Y: r.Y + r.H - h, W: w, H: h}, s.Palette.Accent, w/2)
		}
	})
}
