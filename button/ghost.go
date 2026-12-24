package button

import (
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var ghostLook = s.Of(s.TextColor(s.Palette.Text), s.Background(s.Palette.Background.Alpha(0)), reacting)

// Ghost is transparent until hovered or pressed.
func Ghost[L ui.StringValue](label L, onClick func()) ui.Element {
	return textButton("Ghost", label, sound.Tap, onClick).Style(ghostLook).Children(func() { words(label) })
}
