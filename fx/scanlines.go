package fx

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// Scanlines rolls faint lines and a band down over content.
func Scanlines(content func()) ui.Element {
	return veil(content, 4*time.Second, func(p *ui.Painter, r ui.Rect, k float32) {
		t := p.Theme()
		gap := t.Space(1)
		for y := r.Y - gap + fract(8*k)*gap; y < r.Y+r.H; y += gap {
			p.Fill(ui.Rect{X: r.X, Y: y, W: r.W, H: 1}, t.Text.Alpha(0.08), 0)
		}
		band := r.H / 5
		g := ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{at(t.Text.Alpha(0), 0), at(t.Text.Alpha(0.06), 0.5),
			at(t.Text.Alpha(0), 1)}}
		p.FillGradient(ui.Rect{X: r.X, Y: r.Y - band + (r.H+band)*k, W: r.W, H: band}, g, 0)
	})
}
