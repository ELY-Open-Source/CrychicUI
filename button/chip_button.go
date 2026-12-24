package button

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var chipLook = s.Of(surface, s.Radius(999), s.TextColor(s.Palette.Text),
	s.Checked(s.Background(s.Palette.Accent.Alpha(0.16)), s.TextColor(s.Palette.Accent)))

// ChipButton is a filter chip toggling with a growing check.
func ChipButton[L ui.StringValue](label L, on *ui.Signal[bool]) ui.Element {
	if on == nil {
		panic("button: ChipButton needs state")
	}
	b := textBase("ChipButton", label).Checked(on).Style(chipLook)
	return toggles(b, on, "ChipButton", "on").Children(func() {
		show := ui.AnimateTo(func() float32 { return unit(on.Get()) }, ui.Snappy)
		glyph("check").Style(ui.LivePose(ui.AnimatedPose{Scale: show}), ui.LiveOpacity(show))
		words(label)
	})
}
