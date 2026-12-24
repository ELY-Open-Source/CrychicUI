package button

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// outside counts pixels just outside r unlike back.
func outside(tt *ui.Tester, r ui.Rect, back s.Color) int {
	img, n := tt.Image(), 0
	for y := int(r.Y) - 5; y < int(r.Y+r.H)+5; y++ {
		for x := int(r.X) - 5; x < int(r.X+r.W)+5; x++ {
			in := x >= int(r.X)-1 && x <= int(r.X+r.W)+1 && y >= int(r.Y)-1 && y <= int(r.Y+r.H)+1
			if p := img.RGBAAt(x, y); !in && (p.R != back.R || p.G != back.G || p.B != back.B) {
				n++
			}
		}
	}
	return n
}

func framed(t *testing.T, view func()) *ui.Tester {
	t.Helper()
	return uitest.Open(t, func() { ui.Column().Style(s.Padding(40)).Children(view) }, 300, 160)
}

func TestRippleStaysInside(t *testing.T) {
	tt := framed(t, func() { RippleButton("Ripple", nothing) })
	r := box(t, tt, "Ripple")
	tt.ClickAt(at(r.X+4, r.Y+r.H/2))
	for range 4 {
		tt.Advance(60 * time.Millisecond)
		if n := outside(tt, r, ui.LightTheme().Background); n != 0 {
			t.Fatalf("ripple paints %d pixels outside the button", n)
		}
	}
}

func TestShimmerStaysInside(t *testing.T) {
	tt := framed(t, func() { ShimmerButton("Shimmer", nothing) })
	tt.SetDark(true)
	tt.Frame()
	r, moved := box(t, tt, "Shimmer"), false
	last := tt.Image()
	for range 30 {
		tt.Advance(100 * time.Millisecond)
		if n := outside(tt, r, ui.DarkTheme().Background); n != 0 {
			t.Fatalf("shimmer paints %d pixels outside the button", n)
		}
		img := tt.Image()
		moved, last = moved || !same(img, last), img
	}
	if !moved {
		t.Error("no sheen is painted")
	}
}

func TestDownloadFillKeepsCorners(t *testing.T) {
	progress := ui.NewSignal(0.0)
	tt := framed(t, func() { DownloadButton("Download", progress, nothing) })
	r := box(t, tt, "Download")
	corner := tt.Image().RGBAAt(int(r.X), int(r.Y))
	progress.Set(0.999)
	if p := rest(tt).RGBAAt(int(r.X), int(r.Y)); p != corner {
		t.Errorf("a fill paints the rounded corner: %v, was %v", p, corner)
	}
	progress.Set(1)
	img := rest(tt)
	r = box(t, tt, "Download")
	if p := img.RGBAAt(int(r.X), int(r.Y)); p != corner {
		t.Errorf("full fill paints the rounded corner: %v, was %v", p, corner)
	}
}
