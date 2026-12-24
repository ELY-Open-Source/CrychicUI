package chat

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var dividerBase = s.Of(across, s.Gap(12))

// DayDivider is a day label between two lines; fades in.
func DayDivider(label string) ui.Element {
	if label == "" {
		panic("chat: DayDivider needs a label")
	}
	root := ui.Box().BaseStyle(dividerBase).Style(filled)
	return kit.Arrive(root, fadingIn, 0).Children(func() {
		rule(s.Palette.Border)
		note(label, 0.8).Style(bold, oneLine)
		rule(s.Palette.Border)
	})
}
