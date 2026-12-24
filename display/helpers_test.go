package display

import (
	"fmt"
	"image"
	stdcolor "image/color"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func near(img *image.RGBA, x, y int, want s.Color) bool {
	p := img.RGBAAt(x, y)
	d := func(a, b uint8) bool { return a-b < 4 || b-a < 4 }
	return d(p.R, want.R) && d(p.G, want.G) && d(p.B, want.B)
}

// painted counts the pixels of r in color want.
func painted(tt *ui.Tester, r ui.Rect, want s.Color) int {
	img, n := tt.Image(), 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if near(img, x, y, want) {
				n++
			}
		}
	}
	return n
}

// shape lists what r shows on the background.
func shape(tt *ui.Tester, r ui.Rect) string {
	img, box := tt.Image(), image.Rectangle{}
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if !near(img, x, y, ui.LightTheme().Background) {
				box = box.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	out := fmt.Sprint(box.Size())
	for y := box.Min.Y; y < box.Max.Y; y++ {
		for x := box.Min.X; x < box.Max.X; x++ {
			out += fmt.Sprint(img.RGBAAt(x, y))
		}
	}
	return out
}

// glyph is the shape of a plain icon.
func glyph(t *testing.T, name string, size float32, c s.Color) string {
	t.Helper()
	tt := uitest.Open(t, func() {
		ui.Icon(icon.Must(name)).BaseStyle(s.Size(size, s.Length(size)), s.TextColor(c))
	}, 100, 100)
	return shape(tt, ui.Rect{W: 100, H: 100})
}

// measures checks the range and value that a gauge tells.
func measures(t *testing.T, tt *ui.Tester, role ui.AccessRole, name string, most, now float64) ui.AccessInfo {
	t.Helper()
	got, ok := tt.AccessByRole(role, name)
	if !ok || got.Min != 0 || got.Max != most || got.Now != now {
		t.Errorf("gauge %q found %v, at %v of %v to %v, want %v of 0 to %v", name, ok, got.Now, got.Min, got.Max, now, most)
	}
	return got
}

// all is the whole of a small window.
var all = ui.Rect{W: 300, H: 200}

// change sets a signal from outside and draws a frame.
func change[T any](tt *ui.Tester, sig *ui.Signal[T], v T) {
	sig.Set(v)
	tt.Frame()
}

// refuses checks that making view panics with want.
func refuses(t *testing.T, want string, view func()) {
	t.Helper()
	uitest.Panics(t, want, func() { ui.NewTester(view, 200, 100).Close() })
}

// later checks that a followed value that turns bad panics.
func later[T any](t *testing.T, want string, sig *ui.Signal[T], bad, good T) {
	t.Helper()
	uitest.Panics(t, want, func() { sig.Set(bad) })
	uitest.Panics(t, "<nil>", func() { sig.Set(good); panic("<nil>") })
}

func shows(t *testing.T, tt *ui.Tester, want ...string) {
	t.Helper()
	for _, text := range want {
		if !tt.HasExactText(text) {
			t.Errorf("%q not shown in %q", text, tt.Texts())
		}
	}
}

func bitmap(c stdcolor.RGBA) *ui.Bitmap {
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for y := range 4 {
		for x := range 4 {
			img.Set(x, y, c)
		}
	}
	return ui.NewBitmap(img)
}

var (
	violet  = s.RGB(120, 40, 200)
	orange  = s.RGB(240, 120, 20)
	picture = bitmap(stdcolor.RGBA{R: 120, G: 40, B: 200, A: 255})
	other   = bitmap(stdcolor.RGBA{R: 240, G: 120, B: 20, A: 255})
)

func testBitmap() *ui.Bitmap { return picture }

func fixed[T any](v T) func() T { return func() T { return v } }
