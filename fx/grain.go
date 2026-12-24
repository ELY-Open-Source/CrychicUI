package fx

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// Grain flickers faint dither dots over content.
func Grain(content func()) ui.Element {
	return veil(content, 4*time.Second, func(p *ui.Painter, r ui.Rect, k float32) {
		t, seed := p.Theme(), uint32(48*k)
		cell, dot := t.Space(3), t.Space(0.5)
		n := int(r.W * r.H / (cell * cell))
		for i := range n {
			x, y := r.X+rnd(i, seed)*r.W, r.Y+rnd(i, seed+100)*r.H
			p.Fill(ui.Rect{X: x, Y: y, W: dot, H: dot}, t.Text.Alpha(0.15), 0)
		}
	})
}
