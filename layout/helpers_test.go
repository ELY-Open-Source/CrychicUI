package layout

import (
	"image"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const time2s = 2 * time.Second

func same[T any](v T) T { return v }

func label(v string) { ui.Text(v) }

func text(v string) func() { return func() { ui.Text(v) } }

func none() {}

// solid is a 100 by h box of color.
func solid(h float32, color s.Color) { ui.Box().Style(s.Size(100, s.Length(h)), s.Background(color)) }

func lum(img *image.RGBA, x, y int) int {
	p := img.RGBAAt(x, y)
	return int(p.R)*2126 + int(p.G)*7152 + int(p.B)*722
}

func abs(v float32) float32 { return max(v, -v) }

// inked finds ink in a column span of pixels.
func inked(tt *ui.Tester, x int, y0, y1 float32) bool {
	img := tt.Image()
	for y := max(int(y0), 0); y <= min(int(y1), img.Bounds().Dy()-1); y++ {
		if lum(img, x, y) < lum(img, 299, 199)-20000 {
			return true
		}
	}
	return false
}

// ink is how dark the darkest pixel in r is.
func ink(img *image.RGBA, r ui.Rect) int {
	paper, most := lum(img, 299, 199), 0
	for y := max(int(r.Y), 0); y < min(int(r.Y+r.H), img.Bounds().Dy()); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			most = max(most, paper-lum(img, x, y))
		}
	}
	return most
}

// crop is the pixels of r, to compare two pictures.
func crop(img *image.RGBA, r ui.Rect) string {
	var all []byte
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		at := img.PixOffset(int(r.X), y)
		all = append(all, img.Pix[at:at+4*int(r.W)]...)
	}
	return string(all)
}

// rejects checks that showing view panics with want.
func rejects(t *testing.T, want string, view func()) {
	t.Helper()
	uitest.Panics(t, want, func() { ui.NewTester(view, 100, 100).Close() })
}

// spaced sets another spacing on a shown window.
func spaced(tt *ui.Tester, setTheme func(*ui.Theme), spacing float32) {
	th := ui.LightTheme()
	th.Spacing = spacing
	setTheme(th)
	tt.Frame()
	tt.Advance(time2s)
}
