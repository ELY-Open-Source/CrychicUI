package feedback

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// InlineMessage is tone icon and text fading in.
func InlineMessage(tone Tone, text string) ui.Element {
	if text == "" {
		panic("feedback: InlineMessage needs text")
	}
	col, mark := look(tone)
	root := ui.Box().BaseStyle(across, s.Gap(6)).Style(atStart).Role(ui.RoleStatus).Label(text)
	return kit.Arrive(root, kit.From{Fade: 1}, 0).Children(func() {
		glyph(mark).Style(s.TextColor(col))
		ui.Text(text).Style(s.TextColor(mix(s.Palette.Text, col, 0.35)))
	})
}
