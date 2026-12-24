package layout

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Showcase centers content on a surface stage; content scales in.
func Showcase(content func()) ui.Element {
	need("Showcase", "content", content)
	return ui.Column().BaseStyle(s.Padding(40)).
		Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Radius(kit.Radius(1)), s.Background(s.Palette.Surface)).
		Children(func() { kit.Arrive(ui.Box(), kit.From{Scale: 0.96, Fade: 1}, 0).Children(content) })
}
