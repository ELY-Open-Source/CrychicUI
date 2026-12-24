package fx

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Sparkles blinks small stars around content.
func Sparkles(content func()) ui.Element {
	if content == nil {
		panic("fx: Sparkles needs content")
	}
	const n = 8
	root := ui.Box().BaseStyle(s.Padding(16)).Style(s.AlignSelf(s.Start))
	return root.Children(content).DrawOver(loops(2400*time.Millisecond, func(p *ui.Painter, r ui.Rect, k float32) {
		t := p.Theme()
		big := t.Space(1.5)
		for i := range n {
			lit := float32(math.Max(0, math.Sin(2*math.Pi*(float64(1+i%3)*float64(k)+float64(rnd(i, 1))))))
			if lit == 0 {
				continue
			}
			x, y := r.X+big+rnd(i, 2)*(r.W-2*big), r.Y+big+rnd(i, 3)*(r.H-2*big)
			o, in := big*lit, big*lit*0.3
			var star ui.Path
			star.MoveTo(x, y-o).LineTo(x+in, y-in).LineTo(x+o, y).LineTo(x+in, y+in).LineTo(x, y+o).
				LineTo(x-in, y+in).LineTo(x-o, y).LineTo(x-in, y-in).Close()
			p.FillPath(&star, t.Warning)
		}
	}))
}
