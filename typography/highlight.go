package typography

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Highlight sweeps a marker behind its text.
func Highlight[V ui.StringValue](text V) ui.Element {
	need("Highlight", "", "text", text)
	root := ui.Box().Style(hugged)
	sweep := reveal(200*time.Millisecond, false)
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		if w := sweep.Peek(); w > 0 {
			p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H*0.35, W: r.W * w, H: r.H * 0.65}, s.Palette.Warning.Alpha(0.35), 0)
		}
	})
	repaints(root, sweep)
	return root.Children(func() { ui.Text(text) })
}
