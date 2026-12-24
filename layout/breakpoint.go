package layout

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Breakpoint shows compact under 40 rem, regular under 64.
func Breakpoint(compact, regular, wide func()) ui.Element {
	need("Breakpoint", "compact", compact)
	need("Breakpoint", "regular", regular)
	need("Breakpoint", "wide", wide)
	size, small, medium := ui.Current().Size(), kit.Rem(40), kit.Rem(64)
	return ui.Box().Style(s.Width(s.Fill)).Children(func() {
		ui.DynamicOn(func() int {
			switch w := size.Get().Width; {
			case w < small():
				return 0
			case w < medium():
				return 1
			}
			return 2
		}, func(i int) {
			slot := ui.Column().Style(s.Width(s.Fill), ui.Animate(&ui.Transition{Animation: brisk, Size: true}), s.Exit(s.Opacity(0)))
			kit.Arrive(slot, kit.From{Fade: 1}, 0).Children([]func(){compact, regular, wide}[i])
		})
	})
}
