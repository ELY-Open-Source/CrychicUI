package motion

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	pathX = []ui.Keyframe{{Value: 0}, {At: 600 * time.Millisecond, Value: 1, Ease: ui.EaseInOut}, {At: 1200 * time.Millisecond, Value: 1},
		{At: 1800 * time.Millisecond, Value: 0, Ease: ui.EaseInOut}, {At: 2400 * time.Millisecond, Value: 0}}
	pathY = []ui.Keyframe{{Value: 0}, {At: 600 * time.Millisecond, Value: 0}, {At: 1200 * time.Millisecond, Value: 1, Ease: ui.EaseInOut},
		{At: 1800 * time.Millisecond, Value: 1}, {At: 2400 * time.Millisecond, Value: 0, Ease: ui.EaseInOut}}
)

// KeyPath loops a dot around a rectangle of keyframes.
func KeyPath() ui.Element {
	// The dot is 3 spaces wide, in 40 by 16.
	w, h := kit.Space(40-3), kit.Space(16-3)
	x, y := ui.Keyframes(pathX, forever), ui.Keyframes(pathY, forever)
	root := ui.Box().BaseStyle(s.Size(160, 64)).Style(s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		var track ui.Path
		d := p.Theme().Space(3)
		x0, y0, x1, y1 := r.X+d/2, r.Y+d/2, r.X+r.W-d/2, r.Y+r.H-d/2
		p.StrokePath(track.MoveTo(x0, y0).LineTo(x1, y0).LineTo(x1, y1).LineTo(x0, y1).Close(), 1, s.Palette.Border)
	})
	return root.Children(func() {
		ui.Box().BaseStyle(s.Size(12)).Style(over, s.Top(0), s.Left(0), s.Radius(999), s.Background(s.Palette.Accent),
			ui.LivePose(func() s.Transform { return s.Transform{X: x.Get() * w(), Y: y.Get() * h()} }))
	})
}
