package fx

import (
	"hash/fnv"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func empty() {}

func at2(x, y float32) ui.Point { return ui.Point{X: x, Y: y} }

func render(view func()) { ui.Render(view, 200, 200, 1) }

// shot hashes the last frame.
func shot(tt *ui.Tester) uint64 {
	h := fnv.New64a()
	h.Write(tt.Image().Pix)
	return h.Sum64()
}

func busy(tt *ui.Tester) bool { return tt.Animating() || tt.FrameRequested() }

// moves checks the frame changes soon and keeps changing.
func moves(t *testing.T, tt *ui.Tester, what string) {
	t.Helper()
	a, changed := shot(tt), false
	for range 6 {
		tt.Advance(100 * time.Millisecond)
		changed = changed || shot(tt) != a
	}
	tt.Advance(3 * time.Second)
	if !changed || !busy(tt) {
		t.Errorf("%s: changed %v, still drawing %v", what, changed, busy(tt))
	}
}

// holds checks reduced motion stops the frames and the picture.
func holds(t *testing.T, tt *ui.Tester, what string) {
	t.Helper()
	tt.SetReduceMotion(true)
	tt.Frame()
	tt.Advance(time.Second)
	a := shot(tt)
	tt.Advance(time.Second)
	if busy(tt) || shot(tt) != a {
		t.Errorf("%s: moves under reduced motion", what)
	}
}

// pixels counts those in r that ok takes.
func pixels(tt *ui.Tester, r ui.Rect, ok func(c s.Color) bool) int {
	img, n := tt.Image(), 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if p := img.RGBAAt(x, y); ok(s.RGB(p.R, p.G, p.B)) {
				n++
			}
		}
	}
	return n
}

func same(a, b s.Color) bool { return a.R == b.R && a.G == b.G && a.B == b.B }

// count is how many pixels in r are exactly k.
func count(tt *ui.Tester, r ui.Rect, k s.Color) int {
	return pixels(tt, r, func(c s.Color) bool { return same(c, k) })
}

// ink counts pixels in r off the background.
func ink(tt *ui.Tester, r ui.Rect) int {
	bg := ui.LightTheme().Background
	return pixels(tt, r, func(c s.Color) bool { return !same(c, bg) })
}

// weight sums how far r's pixels sit from bg.
func weight(tt *ui.Tester, r ui.Rect, bg s.Color) int {
	n := 0
	pixels(tt, r, func(c s.Color) bool {
		n += abs(int(c.R)-int(bg.R)) + abs(int(c.G)-int(bg.G)) + abs(int(c.B)-int(bg.B))
		return false
	})
	return n
}

func abs(v int) int { return max(v, -v) }

// pixel is the color at x, y.
func pixel(tt *ui.Tester, x, y int) s.Color {
	p := tt.Image().RGBAAt(x, y)
	return s.RGB(p.R, p.G, p.B)
}

// lit reports whether the pixel is off the background.
func lit(tt *ui.Tester, x, y int, bg s.Color) bool { return !same(pixel(tt, x, y), bg) }

// near reports whether p matches k within 2 per channel.
func near(p, k s.Color) bool {
	return abs(int(p.R)-int(k.R)) <= 2 && abs(int(p.G)-int(k.G)) <= 2 && abs(int(p.B)-int(k.B)) <= 2
}
