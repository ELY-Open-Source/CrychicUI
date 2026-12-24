package chat

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BubbleOptions tune a Bubble.
type BubbleOptions struct {
	// ShowTime shows the message time under the text.
	ShowTime bool
}

// Bubble is one message, mine on the right in accent.
func Bubble(m func() Message, o BubbleOptions) ui.Element {
	now := message("Bubble", m)
	return kit.Arrive(sided(now), rising, 0).Children(func() {
		ui.Text(func() string { return now.Get().Text })
		if o.ShowTime {
			write := hours()
			ui.Text(func() string { return write(now.Get().At) }).ContentTransition(ui.ContentTransition{}).
				Style(rem(0.75), s.AlignSelf(s.End), s.Opacity(0.7))
		}
	})
}
