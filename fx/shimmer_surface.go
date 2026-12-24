package fx

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ShimmerSurface passes a slow sheen over a surface behind content.
func ShimmerSurface(content func()) ui.Element {
	return backdrop(content, 4*time.Second, func(p *ui.Painter, r ui.Rect, k float32) {
		t, w := p.Theme(), r.W/2
		g := ui.LinearGradient{Angle: 110, Stops: []ui.GradientStop{at(t.AccentText.Alpha(0), 0),
			at(t.AccentText.Alpha(0.35), 0.5), at(t.AccentText.Alpha(0), 1)}}
		p.FillGradient(ui.Rect{X: r.X - w + (r.W+2*w)*k, Y: r.Y, W: w, H: r.H}, g, 0)
	}).Style(s.Background(s.Palette.Surface))
}
