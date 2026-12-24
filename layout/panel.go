package layout

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Panel is a bordered surface box; its size animates.
func Panel(content func()) ui.Element {
	need("Panel", "content", content)
	return ui.Column().BaseStyle(s.Gap(8), s.Padding(16)).
		Style(sized, s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(kit.Radius(1))).
		Children(content)
}
