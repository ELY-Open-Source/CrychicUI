package typography

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	quoteBase = s.Of(s.Direction(s.Horizontal), s.Align(s.Stretch), s.Gap(12))
	barLook   = s.Of(s.Height(s.Fill), s.Background(s.Palette.Accent), s.Origin(0.5, 0))
)

// Blockquote is a quote beside a growing accent bar.
func Blockquote[V ui.StringValue](quote V) ui.Element {
	need("Blockquote", "", "quote", quote)
	return ui.Row().BaseStyle(quoteBase).Style(filled).Children(func() {
		grow := reveal(200*time.Millisecond, false)
		ui.Box().BaseStyle(s.Width(2)).Style(barLook, s.ScaleY(grow.Get))
		ui.Text(quote)
	})
}
