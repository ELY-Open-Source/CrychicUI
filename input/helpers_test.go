package input

import (
	"image"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func text(v string) *ui.Signal[string] { return ui.NewSignal(v) }

func list(v ...string) *ui.Signal[[]string] { return ui.NewSignalFunc(v, nil) }

// show opens a field and counts what its OnChange hears.
func show(t *testing.T, w, h float32, field func() ui.Element) (*ui.Tester, *int) {
	t.Helper()
	heard := new(int)
	return uitest.Open(t, func() { field().OnChange(func() { *heard++ }) }, w, h), heard
}

// typeEach types one rune at a time.
func typeEach(tt *ui.Tester, text string) {
	for _, r := range text {
		tt.Type(string(r))
	}
}

func near(img *image.RGBA, x, y int, want s.Color) bool {
	p := img.RGBAAt(x, y)
	d := func(a, b uint8) bool { return a-b < 4 || b-a < 4 }
	return d(p.R, want.R) && d(p.G, want.G) && d(p.B, want.B)
}

func rectChanged(a, b *image.RGBA, x0, y0, x1, y1 int) bool {
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
				return true
			}
		}
	}
	return false
}

func textCount(tt *ui.Tester, want string) int {
	n := 0
	for _, s := range tt.Texts() {
		if s == want {
			n++
		}
	}
	return n
}
