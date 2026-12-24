package display

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var chipBase = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.AlignSelf(s.Start), s.Gap(8), s.Padding(4, 8), s.Radius(999),
	s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))

// Chip is an avatar and text pill lifting on hover.
func Chip(label string, avatar func() *ui.Bitmap) ui.Element {
	const bad = "display: Chip needs an avatar"
	if avatar == nil {
		panic(bad)
	}
	photo := checked(avatar, func(b *ui.Bitmap) bool { return b != nil }, bad)
	return kit.Lift(ui.Box().BaseStyle(chipBase)).Children(func() {
		avatarCircle(func() string { return label }, photo.Get, 24)
		ui.Text(label)
	})
}
