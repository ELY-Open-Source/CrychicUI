package fx

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// Rainfall drops slanted streaks behind content.
func Rainfall(content func()) ui.Element {
	const n, slant = 60, 0.25
	return backdrop(content, 3*time.Second, func(p *ui.Painter, r ui.Rect, k float32) {
		t := p.Theme()
		long := t.Space(4)
		for i := range n {
			fall := float32(1 + int(rnd(i, 1)*2))
			y := r.Y - long + fract(rnd(i, 2)+fall*k)*(r.H+long)
			x := r.X + rnd(i, 3)*(r.W+r.H*slant) - (y-r.Y)*slant
			segment(p, x, y, x-long*slant, y+long, 1, t.Accent.Alpha(0.35))
		}
	})
}
