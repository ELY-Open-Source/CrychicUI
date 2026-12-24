package fx

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// mark is where the pointer was, and when.
type mark struct {
	x, y float32
	at   time.Time
}

// Trail leaves dots fading behind the pointer over content.
func Trail(content func()) ui.Element {
	const life, most = 600 * time.Millisecond, 32
	c, root := ui.Current(), scene(content)
	var marks []mark
	last := ui.Point{X: -1, Y: -1}
	root.OnPointerMove(func(x, y float32) {
		if (ui.Point{X: x, Y: y}) == last {
			return
		}
		last = ui.Point{X: x, Y: y}
		marks = append(marks, mark{x, y, c.Now()})
		marks = marks[max(0, len(marks)-most):]
		root.Repaint()
	})
	return root.Children(content).DrawOver(inside(func(p *ui.Painter, r ui.Rect) {
		marks = young(p, marks, life, func(m mark) time.Time { return m.at })
		for t, i := p.Theme(), 0; i < len(marks); i++ {
			m := marks[i]
			f := 1 - float32(p.Now().Sub(m.at))/float32(life)
			var dot ui.Path
			p.FillPath(dot.Circle(r.X+m.x, r.Y+m.y, t.Space(1.5)*f), t.Accent.Alpha(0.5*f))
		}
	}))
}
