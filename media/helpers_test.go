package media

import (
	"image"
	"image/color"
	"slices"
	"strconv"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// photo is a solid w×h bitmap of one color.
func photo(r, g, b uint8, w, h int) *ui.Bitmap {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.SetRGBA(x, y, color.RGBA{r, g, b, 255})
		}
	}
	return ui.NewBitmap(img)
}

var (
	red   = photo(220, 40, 40, 64, 48)
	green = photo(40, 180, 60, 64, 48)
	blue  = photo(40, 70, 220, 64, 48)
)

// shots gives each image its place from 1 as ID.
func shots(images ...*ui.Bitmap) []Photo {
	out := make([]Photo, len(images))
	for i, b := range images {
		out[i] = Photo{strconv.Itoa(i + 1), b}
	}
	return out
}

func self(i int) int { return i }

func click(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	uitest.Click(t, tt, name)
	tt.Frame()
}

// rejects checks that building view panics with want.
func rejects(t *testing.T, want string, view func()) {
	t.Helper()
	uitest.Panics(t, want, func() { ui.Render(view, 500, 400, 1) })
}

// stirs reports whether a frame is still due.
func stirs(tt *ui.Tester) bool { return tt.Animating() || tt.FrameRequested() }

func shows(tt *ui.Tester, text string) bool { return slices.Contains(tt.Texts(), text) }

func rgba(c s.Color) color.RGBA {
	c = ui.LightTheme().Resolve(c)
	return color.RGBA{c.R, c.G, c.B, 255}
}

func accent() color.RGBA { return rgba(ui.LightTheme().Accent) }

func near(a, b uint8) bool { return a-b < 24 || b-a < 24 }

func absDiff(a, b uint8) int { return max(int(a)-int(b), int(b)-int(a)) }

// at reports whether the pixel there is near c.
func at(tt *ui.Tester, x, y float32, c color.RGBA) bool {
	p := tt.Image().RGBAAt(int(x), int(y))
	return near(p.R, c.R) && near(p.G, c.G) && near(p.B, c.B)
}

// inkNear finds c within 3 DIP of x.
func inkNear(tt *ui.Tester, x, y float32, c color.RGBA) bool {
	for dx := float32(-3); dx <= 3; dx++ {
		if at(tt, x+dx, y, c) {
			return true
		}
	}
	return false
}

// pull drags right from (x, y) through each offset.
func pull(tt *ui.Tester, x, y float32, offsets ...float32) {
	tt.Press(ui.Point{X: x, Y: y}, 0)
	for _, dx := range offsets {
		tt.MoveTo(ui.Point{X: x + dx, Y: y})
		tt.Frame()
	}
	tt.Release(ui.Point{X: x + offsets[len(offsets)-1], Y: y})
	tt.Frame()
}

var (
	redInk   = color.RGBA{220, 40, 40, 255}
	greenInk = color.RGBA{40, 180, 60, 255}
	blueInk  = color.RGBA{40, 70, 220, 255}
)
