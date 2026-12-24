package chat

import (
	"bytes"
	"image"
	"image/color"
	"testing"
	"time"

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

var red = photo(220, 40, 40, 64, 48)

var redInk = color.RGBA{220, 40, 40, 255}

var now = time.Date(2026, 10, 22, 9, 30, 0, 0, time.UTC)

func fixed[T any](v T) func() T { return func() T { return v } }

// open shows view padded.
func open(t *testing.T, view func(), w, h float32) *ui.Tester {
	t.Helper()
	return uitest.Open(t, uitest.Padded(view), w, h)
}

// counts counts e's edits in n.
func counts(e ui.Element, n *int) { e.OnChange(func() { *n++ }) }

// rejects checks that view panics with want.
func rejects(t *testing.T, want string, view func()) {
	t.Helper()
	uitest.Panics(t, want, func() { ui.NewTester(view, 500, 400).Close() })
}

// moves reports whether the frame changes over d.
func moves(tt *ui.Tester, d time.Duration) bool {
	a := bytes.Clone(tt.Image().Pix)
	tt.Advance(d)
	return !bytes.Equal(a, tt.Image().Pix)
}

func near(a, b uint8) bool { return a-b < 24 || b-a < 24 }

// at reports whether the pixel there is near c.
func at(tt *ui.Tester, x, y float32, c color.RGBA) bool {
	p := tt.Image().RGBAAt(int(x), int(y))
	return near(p.R, c.R) && near(p.G, c.G) && near(p.B, c.B)
}

func rgba(c s.Color) color.RGBA { return color.RGBA{c.R, c.G, c.B, 255} }

// hasInk scans r for a pixel near c.
func hasInk(tt *ui.Tester, r ui.Rect, c color.RGBA) bool {
	for y := int(r.Y); y < int(r.Y+r.H); y += 2 {
		for x := int(r.X); x < int(r.X+r.W); x += 2 {
			if at(tt, float32(x), float32(y), c) {
				return true
			}
		}
	}
	return false
}
