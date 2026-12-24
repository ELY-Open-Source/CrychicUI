package layout

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Frame clips content to the theme radius; content fades in.
func Frame(content func()) ui.Element {
	need("Frame", "content", content)
	return ui.Box().Style(s.Overflow(s.Clip), s.Radius(kit.Radius(1))).Children(func() {
		kit.Arrive(ui.Box(), kit.From{Fade: 1}, 0).Children(content)
	})
}
