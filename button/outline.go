package button

import (
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var outlineLook = s.Of(edge, s.TextColor(s.Palette.Text), s.Background(s.Palette.Background),
	s.Hover(s.BorderColor(s.Palette.Accent)), s.Pressed(s.BorderColor(s.Palette.AccentPressed)))

// Outline is a bordered button with animated border color.
func Outline[L ui.StringValue](label L, onClick func()) ui.Element {
	return textButton("Outline", label, sound.Tap, onClick).Style(outlineLook).Children(func() { words(label) })
}
