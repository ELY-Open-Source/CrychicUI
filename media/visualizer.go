package media

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VisualizerOptions tune a Visualizer.
type VisualizerOptions struct {
	// Bars counts the bands; zero gives 48.
	Bars int
	// Size is the ring's width; zero gives the default.
	Size float32
}

// Visualizer rings moving bars around a cover while playing.
func Visualizer[B ui.BoolValue](label string, art *ui.Bitmap, playing B, o VisualizerOptions) ui.Element {
	if label == "" || o.Bars < 0 {
		panic(fmt.Sprintf("media: Visualizer %q needs a label and bars not negative", label))
	}
	if o.Bars == 0 {
		o.Bars = 48
	}
	on, side := flag("Visualizer", label, playing), size("Visualizer", label, o.Size, 56)
	hs := bands(o.Bars, on)
	box := ui.Box().BaseStyle(center).Style(s.Size(side)).Role(ui.RoleImage).Label(label)
	repaints(box, hs...)
	box.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		t, r0, reach := p.Theme(), r.W*0.3, r.W*0.17
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		bw := float32(2*math.Pi) * r0 / float32(len(hs)) * 0.55
		for i, h := range hs {
			a := 2*math.Pi*float64(i)/float64(len(hs)) - math.Pi/2
			dx, dy := float32(math.Cos(a)), float32(math.Sin(a))
			l := max(t.Space(0.5), h.Peek()*reach)
			var bar ui.Path
			bar.MoveTo(cx+dx*r0, cy+dy*r0).LineTo(cx+dx*(r0+l), cy+dy*(r0+l))
			p.StrokePath(&bar, bw, blend(t, float32(i)/float32(len(hs))))
		}
	}))
	return box.Children(func() {
		cover(art, times(side, 0.3*1.76)).Style(pill, snappy, s.When(on, s.Scale(1.04)))
	})
}
