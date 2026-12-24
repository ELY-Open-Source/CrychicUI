package devtools

import (
	"image"
	"slices"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// open shows view padded, once its arrival is over.
func open(t *testing.T, view func(), width, height float32) *ui.Tester {
	t.Helper()
	tt := uitest.Open(t, uitest.Padded(view), width, height)
	uitest.Settles(t, tt, "arrival")
	return tt
}

// list is a caller's list; every Set wakes its readers.
func list[T any](items ...T) *ui.Signal[[]T] { return ui.NewSignalFunc(items, nil) }

// fixed reads a value that never changes.
func fixed[T any](v T) func() T { return func() T { return v } }

// swap turns the first two items of a list around.
func swap[T any](all *ui.Signal[[]T]) {
	next := slices.Clone(all.Peek())
	next[0], next[1] = next[1], next[0]
	all.Set(next)
}

// shows checks for texts shown exactly so.
func shows(t *testing.T, tt *ui.Tester, texts ...string) {
	t.Helper()
	for _, s := range texts {
		if !tt.HasExactText(s) {
			t.Errorf("missing %q: %q", s, tt.Texts())
		}
	}
}

// lacks checks that no text reads exactly so.
func lacks(t *testing.T, tt *ui.Tester, texts ...string) {
	t.Helper()
	for _, s := range texts {
		if tt.HasExactText(s) {
			t.Errorf("still shows %q: %q", s, tt.Texts())
		}
	}
}

// panics checks the whole message as view is first built.
func panics(t *testing.T, want string, view func()) {
	t.Helper()
	uitest.Panics(t, want, func() { ui.Render(view, 600, 600, 1) })
}

// swapUnderPress presses name, reorders, then releases there.
func swapUnderPress(t *testing.T, tt *ui.Tester, name string, reorder func()) {
	t.Helper()
	at := uitest.Find(t, tt, name).Center()
	tt.PressButton(at, 0, 1)
	reorder()
	tt.Frame()
	tt.ReleaseButton(at, 0)
	tt.Frame()
}

// plain paints the page the card's color.
func plain(view func()) func() {
	return func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(10), s.Background(s.Palette.Background)).Children(view)
	}
}

// inked counts pixels in r unlike the page.
func inked(img *image.RGBA, r image.Rectangle) int {
	bg := img.RGBAAt(2, 2)
	n := 0
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			p := img.RGBAAt(x, y)
			if max(absDiff(p.R, bg.R), absDiff(p.G, bg.G), absDiff(p.B, bg.B)) > 8 {
				n++
			}
		}
	}
	return n
}

func absDiff(a, b uint8) int { return int(max(a, b) - min(a, b)) }

// atRest says that nothing moves or is about to.
func atRest(tt *ui.Tester) bool { return !tt.Animating() && !tt.FrameRequested() }
