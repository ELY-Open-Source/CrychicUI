package fx

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ShineBorder passes a sheen along content's border.
func ShineBorder(content func()) ui.Element {
	if content == nil {
		panic("fx: ShineBorder needs content")
	}
	const w = 0.15
	inside := func(v float32) float32 { return min(max(v, 0), 1) }
	root := ui.Box().BaseStyle(s.Padding(16)).Style(rimmed, s.Radius(kit.Radius(1)))
	return root.Children(content).DrawOver(loops(3*time.Second, func(p *ui.Painter, r ui.Rect, k float32) {
		t, mid := p.Theme(), -0.2+1.4*k
		none := t.Accent.Alpha(0)
		line, width := rim(p, r, 1)
		p.StrokePathGradient(line, width, ui.LinearGradient{Angle: 120, Stops: []ui.GradientStop{
			at(none, 0), at(none, inside(mid-w)), at(t.Accent, inside(mid)), at(none, inside(mid+w)), at(none, 1)}})
	}))
}
