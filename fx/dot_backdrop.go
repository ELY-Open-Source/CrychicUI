package fx

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// DotBackdrop draws a dot grid drifting behind content.
func DotBackdrop(content func()) ui.Element {
	return backdrop(content, 10*time.Second, func(p *ui.Painter, r ui.Rect, k float32) {
		t := p.Theme()
		cell, rad := t.Space(5), t.Space(0.375)
		off := cell * k
		for y := r.Y - cell + off; y < r.Y+r.H+cell; y += cell {
			for x := r.X - cell + off; x < r.X+r.W+cell; x += cell {
				var dot ui.Path
				p.FillPath(dot.Circle(x, y, rad), t.TextMuted.Alpha(0.35))
			}
		}
	})
}
