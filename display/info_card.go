package display

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	infoBase   = s.Of(s.Gap(8), s.Padding(16))
	footerBase = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Padding(8, 0, 0, 0))
)

// InfoCard is a card with title, body and footer slots.
func InfoCard(title, body string, footer func()) ui.Element {
	return kit.Lift(kit.Card().BaseStyle(infoBase).Style(s.Width(s.Fill))).Children(func() {
		ui.Text(title).Style(s.FontWeight(s.Bold))
		kit.Muted(body)
		if footer != nil {
			ui.Box().BaseStyle(footerBase).Children(footer)
		}
	})
}
