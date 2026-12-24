package fx

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// GradientBackdrop fills behind content from accent to surface, turning slowly.
func GradientBackdrop(content func()) ui.Element {
	return scene(content).Draw(loops(20*time.Second, func(p *ui.Painter, r ui.Rect, k float32) {
		t := p.Theme()
		p.FillGradient(r, ui.LinearGradient{From: mix(t, t.Accent, t.Surface, 0.7), To: t.Surface, Angle: 135 + 360*k,
			Oklab: true}, t.Radius)
	})).Children(content)
}
