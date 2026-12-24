package feedback

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Hint is muted help text with an info icon.
func Hint(text string) ui.Element {
	if text == "" {
		panic("feedback: Hint needs text")
	}
	root := ui.Box().BaseStyle(atTop, s.Gap(6)).Style(s.TextColor(s.Palette.TextMuted))
	return kit.Arrive(root, kit.From{Fade: 1}, 0).Children(func() {
		glyph("info").Style(atStart, s.MarginTop(kit.Space(0.25)))
		ui.Text(text).Style(s.FontSize(kit.Rem(0.85)))
	})
}
