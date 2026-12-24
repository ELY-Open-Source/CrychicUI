package button

import (
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var softLook = s.Of(s.TextColor(s.Palette.Accent), s.Background(s.Palette.Accent.Alpha(0.12)),
	s.Hover(s.Background(s.Palette.Accent.Alpha(0.18))), s.Pressed(s.Background(s.Palette.Accent.Alpha(0.24))))

// Soft is an accent-tinted button with animated hover and press.
func Soft[L ui.StringValue](label L, onClick func()) ui.Element {
	return textButton("Soft", label, sound.Tap, onClick).Style(softLook).Children(func() { words(label) })
}
