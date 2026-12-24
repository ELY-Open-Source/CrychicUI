package datetime

import (
	"hash/fnv"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// open shows a component and counts its OnChange.
func open(t *testing.T, w, h float32, view func() ui.Element) (*ui.Tester, *int) {
	t.Helper()
	changes := new(int)
	return uitest.Open(t, func() { view().OnChange(func() { *changes++ }) }, w, h), changes
}

// show opens a view that nobody edits.
func show(t *testing.T, w, h float32, view func()) *ui.Tester {
	t.Helper()
	return uitest.Open(t, view, w, h)
}

func changed(t *testing.T, got *int, want int) {
	t.Helper()
	if *got != want {
		t.Errorf("%d changes, want %d", *got, want)
	}
}

func find(t *testing.T, tt *ui.Tester, name string) ui.Rect {
	t.Helper()
	return uitest.Find(t, tt, name)
}

func click(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	uitest.Click(t, tt, name)
	tt.Frame()
}

// panics checks the whole message of a view that panics.
func panics(t *testing.T, want string, view func()) {
	t.Helper()
	uitest.Panics(t, want, func() { ui.NewTester(view, 400, 600).Close() })
}

func moving(tt *ui.Tester) bool { return tt.Animating() || tt.FrameRequested() }

func settles(t *testing.T, tt *ui.Tester, what string) {
	t.Helper()
	uitest.Rests(t, tt, what)
}

// outside sets sig as the app does.
func outside[T any](tt *ui.Tester, sig *ui.Signal[T], v T) {
	sig.Set(v)
	tt.Frame()
}

// onMinute steps tt just past the next whole minute.
func onMinute(tt *ui.Tester) {
	n := tt.Now()
	tt.Advance(time.Minute - time.Duration(n.Second())*time.Second - time.Duration(n.Nanosecond()) + 10*time.Millisecond)
}

// fixed is a time that never changes.
func fixed(at time.Time) func() time.Time { return func() time.Time { return at } }

// shot hashes the last frame.
func shot(tt *ui.Tester) uint64 {
	h := fnv.New64a()
	h.Write(tt.Image().Pix)
	return h.Sum64()
}

func abs(v int) int { return max(v, -v) }

// tally counts pixels near col in r, or everywhere.
func tally(tt *ui.Tester, r ui.Rect, col s.Color) int {
	img, n := tt.Image(), 0
	b := img.Bounds()
	if r == (ui.Rect{}) {
		r = ui.Rect{W: float32(b.Dx()), H: float32(b.Dy())}
	}
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			p := img.RGBAAt(x, y)
			if abs(int(p.R)-int(col.R)) < 12 && abs(int(p.G)-int(col.G)) < 12 && abs(int(p.B)-int(col.B)) < 12 {
				n++
			}
		}
	}
	return n
}

// middleOf is a 4 DIP square around a point.
func middleOf(x, y float32) ui.Rect { return ui.Rect{X: x - 2, Y: y - 2, W: 4, H: 4} }
