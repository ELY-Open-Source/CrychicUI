package display

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PictureOptions tune a Picture.
type PictureOptions struct {
	// Fit is Contain, Cover or FillBox.
	Fit ui.Fit
}

// Picture is a rounded fading image with Fit.
func Picture(image func() *ui.Bitmap, o PictureOptions) ui.Element {
	const bad = "display: Picture needs an image and valid fit"
	if image == nil || o.Fit < ui.Contain || o.Fit > ui.FillBox {
		panic(bad)
	}
	photo := checked(image, func(b *ui.Bitmap) bool { return b != nil }, bad)
	size := func() (w, h float32) {
		x, y := photo.Get().Size()
		return float32(x), float32(max(y, 1))
	}
	img := ui.Image(func() ui.ImageSource { return photo.Get() }).Fit(o.Fit).ContentTransition(ui.ContentTransition{}).
		Style(s.Size(s.Auto, s.Auto), s.MaxWidth(s.Percent(100)), s.AspectRatio(func() float32 { w, h := size(); return w / h }),
			s.Radius(kit.Radius(1)), s.Overflow(s.Clip))
	return kit.Arrive(img, kit.From{Fade: 1}, 0).Children(func() {
		// Its own width, where no parent stretches it.
		ui.Box().Style(s.Width(func() float32 { w, _ := size(); return w }))
	})
}
