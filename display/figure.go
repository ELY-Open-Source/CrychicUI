package display

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Figure is an image with a caption fading in.
func Figure(image func() *ui.Bitmap, caption string) ui.Element {
	const bad = "display: Figure needs an image"
	if image == nil {
		panic(bad)
	}
	photo := checked(image, func(b *ui.Bitmap) bool { return b != nil }, bad)
	return ui.Column().BaseStyle(stackBase, s.MaxWidth(s.Percent(100))).Children(func() {
		Picture(photo.Get, PictureOptions{})
		kit.Arrive(kit.Muted(caption).Style(s.FontSize(kit.Rem(0.85))), kit.From{Fade: 1}, 60*time.Millisecond)
	})
}
