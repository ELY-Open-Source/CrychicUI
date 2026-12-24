package fx

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// rimmed is the hairline card the moving borders run on.
var rimmed = s.Of(s.AlignSelf(s.Start), s.BorderWidth(1), s.BorderColor(s.Palette.Border))

// BorderBeam runs a light segment around content's border.
func BorderBeam(content func()) ui.Element {
	if content == nil {
		panic("fx: BorderBeam needs content")
	}
	root := ui.Box().BaseStyle(s.Padding(16)).Style(rimmed, s.Radius(kit.Radius(1)))
	return root.Children(content).DrawOver(loops(4*time.Second, func(p *ui.Painter, r ui.Rect, k float32) {
		t := p.Theme()
		none := t.Accent.Alpha(0)
		line, width := rim(p, r, 1)
		p.StrokePathConicGradient(line, width, ui.ConicGradient{Angle: 360 * k,
			Stops: []ui.GradientStop{at(none, 0), at(none, 0.8), at(t.Accent, 0.95), at(none, 1)}})
	}))
}
