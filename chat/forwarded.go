package chat

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ForwardedOptions word the header, "%s" taking the source.
type ForwardedOptions struct {
	From string
}

// Forwarded is a "forwarded from" header in a bubble.
func Forwarded(from string, m func() Message, o ForwardedOptions) ui.Element {
	if from == "" {
		panic("chat: Forwarded needs a source")
	}
	now := message("Forwarded", m)
	def(&o.From, "Forwarded from %s")
	return kit.Arrive(sided(now), rising, 0).Children(func() {
		ui.Box().BaseStyle(across, s.Gap(4)).Style(s.Opacity(0.75)).Children(func() {
			glyph("forward")
			ui.Text(sprintf(o.From, from)).Style(italic, oneLine, rem(0.75))
		})
		ui.Text(func() string { return now.Get().Text })
	})
}
