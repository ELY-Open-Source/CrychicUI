package fx

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// GridBackdrop draws faint grid lines drifting behind content.
func GridBackdrop(content func()) ui.Element {
	return backdrop(content, 8*time.Second, func(p *ui.Painter, r ui.Rect, k float32) {
		t := p.Theme()
		cell := t.Space(6)
		off := cell * k
		for x := r.X - cell + off; x < r.X+r.W; x += cell {
			p.Line(x, r.Y, x, r.Y+r.H, 1, t.Border)
		}
		for y := r.Y - cell + off; y < r.Y+r.H; y += cell {
			p.Line(r.X, y, r.X+r.W, y, 1, t.Border)
		}
	})
}
