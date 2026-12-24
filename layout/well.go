package layout

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Well is a sunken box; its content fades in.
func Well(content func()) ui.Element {
	need("Well", "content", content)
	return ui.Column().BaseStyle(s.Padding(16)).
		Style(s.Background(s.Palette.Surface), s.Radius(kit.Radius(1)), s.Shadow(s.BoxShadow{Y: 1, Blur: 4, Color: kit.Shade(0.12), Inset: true})).
		Children(func() { kit.Arrive(ui.Column().BaseStyle(s.Gap(8)), kit.From{Fade: 1}, 0).Children(content) })
}
