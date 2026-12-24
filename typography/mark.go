package typography

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Mark fades in a search-match highlight.
func Mark[V ui.StringValue](text V) ui.Element {
	need("Mark", "", "text", text)
	fade := reveal(160*time.Millisecond, true)
	return ui.Text(text).Style(s.TextBackground(func() s.Color { return s.Palette.Warning.Alpha(0.35 * fade.Get()) }))
}
