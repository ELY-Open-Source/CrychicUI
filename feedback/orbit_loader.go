package feedback

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// OrbitLoader is a dot orbiting a ring.
func OrbitLoader(label string) ui.Element {
	return loader("OrbitLoader", label, 32, 32, func(p *ui.Painter, r ui.Rect) {
		d := r.W / 4
		g := ring{r.X + r.W/2, r.Y + r.H/2, r.W/2 - d/2, 1}
		g.arc(p, 0, 1, s.Palette.Border)
		x, y := g.at(g.r, float64(p.Now().UnixMilli()%1100)/1100*360-90)
		p.Fill(ui.Rect{X: x - d/2, Y: y - d/2, W: d, H: d}, s.Palette.Accent, d/2)
	})
}
