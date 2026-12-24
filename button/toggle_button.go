package button

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var toggleLook = s.Of(surface, reacting, s.TextColor(s.Palette.Text),
	s.Checked(s.Background(s.Palette.Accent.Alpha(0.16)), s.TextColor(s.Palette.Accent)))

// ToggleButton stays pressed with an animated tint.
func ToggleButton[L ui.StringValue](label L, on *ui.Signal[bool]) ui.Element {
	if on == nil {
		panic("button: ToggleButton needs state")
	}
	b := textBase("ToggleButton", label).Checked(on).Style(toggleLook)
	return toggles(b, on, "ToggleButton", "on").Children(func() { words(label) })
}
