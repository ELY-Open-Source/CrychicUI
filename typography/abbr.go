package typography

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Abbr is dotted text with a full-term tooltip.
func Abbr[A, F ui.StringValue](abbr A, full F) ui.Element {
	need("Abbr", "", "abbr", abbr)
	need("Abbr", abbr, "full", full)
	root := ui.Box().Style(hugged).Tooltip(full)
	dots := reveal(160*time.Millisecond, true)
	root.DrawOver(func(p *ui.Painter, r ui.Rect) {
		ink := s.Palette.TextMuted.Alpha(dots.Peek())
		for x := r.X; x < r.X+r.W; x += 3 {
			p.Fill(ui.Rect{X: x, Y: r.Y + r.H - 1, W: 1, H: 1}, ink, 0.5)
		}
	})
	repaints(root, dots)
	return root.Children(func() { ui.Text(abbr) })
}
