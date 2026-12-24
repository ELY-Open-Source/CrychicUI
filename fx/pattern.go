package fx

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
)

// PatternKind is the figure a Pattern repeats.
type PatternKind int

const (
	Stripes PatternKind = iota
	Checks
)

// PatternOptions are a Pattern's optional knobs.
type PatternOptions struct {
	// Kind follows; nil is Stripes.
	Kind func() PatternKind
}

// Pattern drifts stripes or checks in theme tints behind content.
func Pattern(o PatternOptions, content func()) ui.Element {
	kind := ui.NewMemo(func() PatternKind {
		if o.Kind == nil {
			return Stripes
		}
		k := o.Kind()
		if k != Stripes && k != Checks {
			panic(fmt.Sprintf("fx: unknown PatternKind %d", k))
		}
		return k
	})
	root := backdrop(content, 6*time.Second, func(p *ui.Painter, r ui.Rect, k float32) {
		t := p.Theme()
		col, size := t.Accent.Alpha(0.1), t.Space(4)
		if kind.Peek() == Checks {
			off := 2 * size * k
			for j := -2; float32(j)*size < r.H; j++ {
				for i := -2; float32(i)*size < r.W; i++ {
					if (i+j)%2 == 0 {
						p.Fill(ui.Rect{X: r.X + float32(i)*size + off, Y: r.Y + float32(j)*size + off, W: size, H: size}, col, 0)
					}
				}
			}
			return
		}
		for x := r.X - r.H - size + size*k; x < r.X+r.W; x += size {
			var band ui.Path
			band.MoveTo(x, r.Y+r.H).LineTo(x+r.H, r.Y).LineTo(x+r.H+size/2, r.Y).LineTo(x+size/2, r.Y+r.H)
			p.FillPath(band.Close(), col)
		}
	})
	ui.Effect(func() {
		kind.Get()
		root.Repaint()
	})
	return root
}
