package display

import (
	"image"
	stdcolor "image/color"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// stripes is violet with an orange band at both sides.
func stripes() *ui.Bitmap {
	img := image.NewRGBA(image.Rect(0, 0, 400, 100))
	for y := range 100 {
		for x := range 400 {
			c := stdcolor.RGBA{R: 120, G: 40, B: 200, A: 255}
			if x < 60 || x >= 340 {
				c = stdcolor.RGBA{R: 240, G: 120, B: 20, A: 255}
			}
			img.Set(x, y, c)
		}
	}
	return ui.NewBitmap(img)
}

func TestPicture(t *testing.T) {
	const bad = "display: Picture needs an image and valid fit"
	image := ui.NewSignal(picture)
	tt := uitest.Open(t, func() { Picture(image.Get, PictureOptions{Fit: ui.Cover}).Style(s.Size(60, 40)) }, 300, 200)
	uitest.Settles(t, tt, "Picture")
	change(tt, image, other)
	uitest.Settles(t, tt, "Picture swap")
	if n := painted(tt, all, orange); n < 2300 || n > 2400 {
		t.Errorf("the new picture covers %d of 2400 pixels, less round corners", n)
	}
	later(t, bad, image, nil, picture)
	refuses(t, bad, func() { Picture(nil, PictureOptions{}) })
	for _, fit := range []ui.Fit{ui.FillBox + 1} {
		refuses(t, bad, func() { Picture(testBitmap, PictureOptions{Fit: fit}) })
	}
}

func TestPictureKeepsItsRatio(t *testing.T) {
	wide := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 80, 40)))
	photo := ui.NewSignal(wide)
	show := func(name string) { Picture(photo.Get, PictureOptions{}).Label(name) }
	tt := uitest.Open(t, func() {
		ui.Column().Children(func() { show("column") })
		ui.Row().Children(func() { show("row") })
		ui.Row().Style(s.Width(50)).Children(func() { show("narrow row") })
		ui.Column().Style(s.Width(50)).Children(func() { Figure(photo.Get, "i").Label("figure") })
		ui.Column().Style(s.Width(50), s.Align(s.Start)).Children(func() { show("start") })
		ui.Box().Style(s.Width(50), s.Align(s.Center), s.Justify(s.Center)).Children(func() { show("center") })
	}, 200, 400)
	check := func(want map[string][2]float32) {
		t.Helper()
		for name, size := range want {
			if r := uitest.Find(t, tt, name); r.W != size[0] || size[1] != 0 && r.H != size[1] {
				t.Errorf("%s is %v by %v, want %v", name, r.W, r.H, size)
			}
		}
	}
	check(map[string][2]float32{"column": {200, 100}, "row": {80, 40}, "narrow row": {50, 25}, "figure": {50, 0},
		"start": {50, 25}, "center": {50, 25}})
	change(tt, photo, picture)
	check(map[string][2]float32{"column": {200, 200}, "row": {4, 4}, "narrow row": {4, 4}, "start": {4, 4}, "center": {4, 4}})
	change(tt, photo, ui.NewBitmap(image.NewRGBA(image.Rectangle{})))
	check(map[string][2]float32{"row": {0, 0}})
}

func TestThumbnail(t *testing.T) {
	const bad = "display: Thumbnail needs an image or icon"
	image, muted := ui.NewSignal[*ui.Bitmap](nil), ui.LightTheme().TextMuted
	tt := uitest.Open(t, func() { Thumbnail(image.Get, "image") }, 300, 200)
	uitest.Settles(t, tt, "Thumbnail fallback")
	if painted(tt, all, muted) == 0 {
		t.Error("no icon without an image")
	}
	change(tt, image, picture)
	uitest.Settles(t, tt, "Thumbnail image")
	if painted(tt, all, muted) != 0 || painted(tt, all, violet) < 1300 {
		t.Error("the image does not replace the icon")
	}
	bare := ui.NewSignal(picture)
	uitest.Open(t, func() { Thumbnail(bare.Get, "") }, 300, 200)
	later(t, bad, bare, nil, picture)
	refuses(t, bad, func() { Thumbnail(nil, "") })
}

func TestFigure(t *testing.T) {
	const bad = "display: Figure needs an image"
	image := ui.NewSignal(picture)
	tt := uitest.Open(t, func() { Figure(image.Get, "A caption") }, 300, 200)
	uitest.Settles(t, tt, "Figure")
	shows(t, tt, "A caption")
	later(t, bad, image, nil, other)
	refuses(t, bad, func() { Figure(nil, "A caption") })
}
