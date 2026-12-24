package layout

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Centered centers content in its room; the content scales in.
func Centered(content func()) ui.Element {
	need("Centered", "content", content)
	return ui.Column().Style(filled, s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		kit.Arrive(ui.Box(), kit.From{Scale: 0.96, Fade: 1}, 0).Children(content)
	})
}
