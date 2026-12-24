package display

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var thumbBase = s.Of(s.AlignSelf(s.Start), s.Size(40, 40), s.Align(s.Center), s.Justify(s.Center), s.Overflow(s.Clip),
	s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))

// Thumbnail is a small image with an icon fallback.
func Thumbnail(image func() *ui.Bitmap, iconName string) ui.Element {
	photo := checked(func() *ui.Bitmap {
		if image == nil {
			return nil
		}
		return image()
	}, func(b *ui.Bitmap) bool { return b != nil || iconName != "" }, "display: Thumbnail needs an image or icon")
	root := ui.Box().BaseStyle(thumbBase).Style(s.Radius(kit.Radius(1))).Children(func() {
		ui.Show(func() bool { return photo.Get() != nil }, func() { cover(photo) }, func() {
			fallback := ui.Icon(icon.Must(iconName)).Style(s.Size(16, 16), s.TextColor(s.Palette.TextMuted))
			kit.Arrive(fallback, kit.From{Fade: 1}, 0)
		})
	})
	return kit.Arrive(root, kit.From{Fade: 1}, 0)
}
