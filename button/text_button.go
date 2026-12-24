package button

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var linkLook = s.Of(s.Background(s.Palette.Background.Alpha(0)), s.TextColor(s.Palette.Accent),
	s.Hover(s.TextColor(s.Palette.AccentHover)), s.Pressed(s.TextColor(s.Palette.AccentPressed)))

// TextButton is an inline text action with animated color.
func TextButton[L ui.StringValue](label L, onClick func()) ui.Element {
	return textButton("TextButton", label, sound.Tap, onClick).Style(linkLook, s.Padding(kit.Space(1))).
		Children(func() { words(label) })
}
