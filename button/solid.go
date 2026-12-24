package button

import (
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var solidLook = s.Of(s.TextColor(s.Palette.AccentText), s.Background(s.Palette.Accent),
	s.Hover(s.Background(s.Palette.AccentHover)), s.Pressed(s.Background(s.Palette.AccentPressed)))

// Solid is an accent button with animated hover and press.
func Solid[L ui.StringValue](label L, onClick func()) ui.Element {
	return solid("Solid", label, onClick)
}

func solid[L ui.StringValue](name string, label L, onClick func()) ui.Element {
	return textButton(name, label, sound.Tap, onClick).Style(solidLook).Children(func() { words(label) })
}
