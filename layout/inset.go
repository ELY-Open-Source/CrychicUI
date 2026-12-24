package layout

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var insetLook = s.Of(s.Background(s.Palette.Surface), ui.Animate(&ui.Transition{Animation: ui.Smooth, Colors: true}))

// Inset is a recessed surface whose color follows the theme.
func Inset(content func()) ui.Element {
	need("Inset", "content", content)
	return ui.Column().BaseStyle(s.Gap(8), s.Padding(12)).Style(insetLook, s.Radius(kit.Radius(1))).Children(content)
}
