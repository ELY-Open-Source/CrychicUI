package button

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// IconButton is a square icon button with a required label.
func IconButton[L ui.StringValue](label L, iconName string, onClick func()) ui.Element {
	if blank(label) {
		panic("button: IconButton needs a label")
	}
	needs("IconButton", label, "onClick", onClick)
	b := square(label).Style(surface, reacting, s.Radius(kit.Radius(1)))
	return kit.OnClick(b, sound.Tap, onClick).Children(func() { glyph(iconName) })
}
