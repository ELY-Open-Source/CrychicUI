package fx

import (
	"math"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// still renders an empty scene 300 by 160 at rest.
func still(t *testing.T, view func(content func()) ui.Element) *ui.Tester {
	t.Helper()
	return uitest.Open(t, func() { view(empty).Style(s.Height(160)) }, 300, 160)
}

func TestWavesSpanTheWidth(t *testing.T) {
	tt := still(t, Waves)
	if ink(tt, ui.Rect{W: 6, H: 160}) == 0 || ink(tt, ui.Rect{X: 294, W: 6, H: 160}) == 0 {
		t.Error("lines do not reach both edges")
	}
}

func TestBlobSitsInTheMiddle(t *testing.T) {
	tt := still(t, Blob)
	if ink(tt, ui.Rect{X: 145, Y: 75, W: 10, H: 10}) != 100 || ink(tt, ui.Rect{W: 60, H: 30}) != 0 {
		t.Error("blob not centered")
	}
}

func TestOrbitRingsDrawRings(t *testing.T) {
	tt := still(t, OrbitRings)
	for i := range 3 {
		d := 80 * float32(i+1) / 3.5
		if ink(tt, ui.Rect{X: 150 - d - 1, Y: 79, W: 3, H: 3}) == 0 || ink(tt, ui.Rect{X: 149, Y: 80 + d - 1, W: 3, H: 3}) == 0 {
			t.Errorf("ring %d missing at radius %.1f", i, d)
		}
	}
	if ink(tt, ui.Rect{X: 140, Y: 70, W: 4, H: 4}) != 0 {
		t.Error("ink between the center and the first ring")
	}
}

func TestDotGlobeIsRound(t *testing.T) {
	tt := still(t, DotGlobe)
	if ink(tt, ui.Rect{W: 80, H: 160}) != 0 || ink(tt, ui.Rect{X: 100, W: 100, H: 160}) == 0 {
		t.Error("dots fall outside the sphere")
	}
}

func TestBeam(t *testing.T) {
	th := ui.LightTheme()
	tt := still(t, func(content func()) ui.Element { return Beam(at2(0.1, 0.8), at2(0.9, 0.8), content) })
	if !lit(tt, 30, 128, th.Background) || !lit(tt, 270, 128, th.Background) {
		t.Error("anchors not drawn")
	}
	lightest := 0
	for range 10 {
		tt.Advance(250 * time.Millisecond)
		lightest = max(lightest, count(tt, ui.Rect{W: 300, H: 160}, th.Accent))
	}
	if lightest == 0 {
		t.Error("no light ran along the beam")
	}
	nan := float32(math.NaN())
	uitest.Panics(t, "fx: Beam anchor {1.2 0} outside 0 to 1", func() { render(func() { Beam(at2(1.2, 0), at2(0, 0), empty) }) })
	uitest.Panics(t, "fx: Beam anchor {NaN 0} outside 0 to 1", func() { render(func() { Beam(at2(0, 0), at2(nan, 0), empty) }) })
}

func TestShimmerSurfaceSheen(t *testing.T) {
	tt := still(t, ShimmerSurface)
	k := ui.LightTheme().Surface
	if !near(pixel(tt, 150, 80), k) {
		t.Fatalf("surface %v at rest", pixel(tt, 150, 80))
	}
	tt.Advance(1900 * time.Millisecond)
	if p := pixel(tt, 150, 80); int(p.R)+int(p.G)+int(p.B) <= int(k.R)+int(k.G)+int(k.B) {
		t.Errorf("sheen %v did not lift the surface", p)
	}
}

func TestGrainIsFaintAndSparse(t *testing.T) {
	n := ink(still(t, Grain), ui.Rect{W: 300, H: 160})
	if n == 0 || n > 300*160/4 {
		t.Errorf("%d grain pixels", n)
	}
}

func TestVignetteDarkensCorners(t *testing.T) {
	tt := still(t, Vignette)
	bg := ui.LightTheme().Background
	if !near(pixel(tt, 150, 80), bg) || !(weight(tt, ui.Rect{X: 12, Y: 12, W: 4, H: 4}, bg) > 16*30) {
		t.Error("edges not darker than the middle")
	}
}

func TestScanlinesAreLevel(t *testing.T) {
	tt := still(t, Scanlines)
	tt.Advance(time.Second)
	img := tt.Image()
	for y := 10; y < 150; y++ {
		if img.RGBAAt(20, y) != img.RGBAAt(280, y) {
			t.Fatalf("row %d differs across", y)
		}
	}
	if ink(tt, ui.Rect{X: 20, W: 1, H: 160}) == 0 {
		t.Error("no lines")
	}
}

func TestHalftoneFollowsItsGradient(t *testing.T) {
	tt := still(t, Halftone)
	if l, r := ink(tt, ui.Rect{W: 75, H: 160}), ink(tt, ui.Rect{X: 225, W: 75, H: 160}); l >= r {
		t.Errorf("left %d px, right %d px: dots should grow rightward", l, r)
	}
}

func TestPatternKinds(t *testing.T) {
	kind := ui.NewSignal(Stripes)
	tt := still(t, func(content func()) ui.Element { return Pattern(PatternOptions{Kind: kind.Get}, content) })
	tt.SetReduceMotion(true)
	tt.Frame()
	plain := still(t, func(content func()) ui.Element { return Pattern(PatternOptions{}, content) })
	stripes := shot(tt)
	if shot(plain) != stripes {
		t.Error("no kind is not stripes")
	}
	kind.Set(Checks)
	tt.Frame()
	if shot(tt) == stripes || ink(tt, ui.Rect{W: 300, H: 160}) == 0 {
		t.Error("kinds look alike")
	}
	const want = "fx: unknown PatternKind 7"
	uitest.Panics(t, want, func() { kind.Set(7) })
	uitest.Panics(t, want, func() {
		render(func() { Pattern(PatternOptions{Kind: func() PatternKind { return 7 }}, empty) })
	})
}

func TestMatrixRainIsGreen(t *testing.T) {
	tt := still(t, MatrixRain)
	img, n := tt.Image(), 0
	for y := range 160 {
		for x := range 300 {
			if p := img.RGBAAt(x, y); int(p.G) > int(p.R)+20 && int(p.G) > int(p.B)+20 {
				n++
			}
		}
	}
	if n < 20 {
		t.Errorf("%d green glyph pixels", n)
	}
}

func TestLightRaysFanFromTheCorner(t *testing.T) {
	tt := still(t, LightRays)
	bg := ui.LightTheme().Background
	if a, b := weight(tt, ui.Rect{X: 4, Y: 4, W: 30, H: 30}, bg), weight(tt, ui.Rect{X: 266, Y: 126, W: 30, H: 30}, bg); a <= b {
		t.Errorf("corner %d, far %d", a, b)
	}
}

func TestConicSpinTurns(t *testing.T) {
	tt := still(t, ConicSpin)
	a := tt.Image().RGBAAt(150, 20)
	tt.Advance(2500 * time.Millisecond)
	if b := tt.Image().RGBAAt(150, 20); a == b {
		t.Errorf("top stayed %v after a quarter turn", a)
	}
}

func TestPlasmaFillsCells(t *testing.T) {
	tt := still(t, Plasma)
	img := tt.Image()
	if img.RGBAAt(10, 18) != img.RGBAAt(14, 22) {
		t.Error("one cell holds two colors")
	}
	if img.RGBAAt(100, 40) == img.RGBAAt(220, 120) && img.RGBAAt(100, 40) == img.RGBAAt(40, 120) {
		t.Error("cells share one color")
	}
}

func TestMeshCornersDiffer(t *testing.T) {
	img := still(t, Mesh).Image()
	tl, br := img.RGBAAt(10, 10), img.RGBAAt(290, 150)
	if tl == br {
		t.Errorf("corners both %v", tl)
	}
}
