package chat

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	timeBase = s.Of(s.Direction(s.Horizontal), s.Align(s.End), s.Gap(8))
	timeLook = s.Of(kept, snappy, s.Opacity(0), s.GroupHover(s.Opacity(1)))
)

// MessageTime shows a message's time on hover.
func MessageTime(at time.Time, content func()) ui.Element {
	if at.IsZero() || content == nil {
		panic("chat: MessageTime needs a time and content")
	}
	return ui.Box().BaseStyle(timeBase).Style(filled).Group().Children(func() {
		content()
		note(when(at), 0.75).Style(timeLook)
	})
}
