package motion

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RingsOptions tune a Rings.
type RingsOptions struct {
	// Count is how many rings travel at once; 3.
	Count int
}

// Rings sends fading rings out from a center.
func Rings(o RingsOptions) ui.Element {
	if o.Count < 0 {
		panic("motion: Rings needs a positive Count")
	}
	if o.Count == 0 {
		o.Count = 3
	}
	k := ui.Loop(2400*time.Millisecond, ui.Linear)
	root := ui.Box().BaseStyle(s.Size(64)).Style(s.NoShrink(true))
	ui.Effect(func() {
		k.Get()
		root.Repaint()
	})
	return root.Draw(func(p *ui.Painter, r ui.Rect) {
		for i := range o.Count {
			f := float32(math.Mod(float64(k.Peek())+float64(i)/float64(o.Count), 1))
			var ring ui.Path
			p.StrokePath(ring.Circle(r.X+r.W/2, r.Y+r.H/2, f*r.W/2), p.Theme().Space(0.5), s.Palette.Accent.Alpha(1-f))
		}
	})
}
