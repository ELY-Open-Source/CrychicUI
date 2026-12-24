package fx

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// RetroGrid scrolls a perspective grid toward the viewer behind content.
func RetroGrid(content func()) ui.Element {
	const rows = 10
	return backdrop(content, 2*time.Second, func(p *ui.Painter, r ui.Rect, k float32) {
		t := p.Theme()
		horizon, cx := r.Y+r.H*0.4, r.X+r.W/2
		depth := r.Y + r.H - horizon
		for i := range rows {
			z := fract((float32(i) + k) / rows)
			y := horizon + depth*z*z
			p.Line(r.X, y, r.X+r.W, y, 1, t.Accent.Alpha(0.5*z))
		}
		for x := float32(0); x <= r.W; x += t.Space(12) {
			segment(p, cx, horizon, cx+x*2, r.Y+r.H, 1, t.Accent.Alpha(0.5))
			segment(p, cx, horizon, cx-x*2, r.Y+r.H, 1, t.Accent.Alpha(0.5))
		}
	})
}
