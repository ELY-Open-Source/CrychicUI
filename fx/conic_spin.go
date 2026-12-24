package fx

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// ConicSpin turns a soft conic gradient behind content.
func ConicSpin(content func()) ui.Element {
	return scene(content).Draw(loops(10*time.Second, func(p *ui.Painter, r ui.Rect, k float32) {
		t := p.Theme()
		cols := palette(t)
		for i, col := range cols {
			cols[i] = mix(t, col, t.Surface, 0.6)
		}
		p.FillConicGradient(r, ui.ConicGradient{Angle: 360 * k, Stops: wheel(cols), Oklab: true}, t.Radius)
	})).Children(content)
}
