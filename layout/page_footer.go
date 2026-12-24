package layout

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PageFooter is a muted footer row; it fades in.
func PageFooter(content func()) ui.Element {
	need("PageFooter", "content", content)
	foot := ui.Box().BaseStyle(rowed, s.Gap(16), s.Padding(16, 0)).
		Style(s.Width(s.Fill), s.TextColor(s.Palette.TextMuted), s.FontSize(kit.Rem(0.85)))
	return kit.Arrive(foot, kit.From{Fade: 1}, 0).Children(content)
}
