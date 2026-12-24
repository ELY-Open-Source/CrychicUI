package fx

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ConicBorder rings content with a turning conic gradient.
func ConicBorder(content func()) ui.Element {
	if content == nil {
		panic("fx: ConicBorder needs content")
	}
	root := ui.Box().BaseStyle(s.Padding(16)).Style(s.AlignSelf(s.Start), s.Radius(kit.Radius(1)),
		s.BorderWidth(kit.Space(0.5)), s.BorderColor(s.Transparent))
	return root.Children(content).Draw(loops(6*time.Second, func(p *ui.Painter, r ui.Rect, k float32) {
		line, width := rim(p, r, 0)
		p.StrokePathConicGradient(line, width, ui.ConicGradient{Angle: 360 * k, Stops: wheel(palette(p.Theme())), Oklab: true})
	}))
}
