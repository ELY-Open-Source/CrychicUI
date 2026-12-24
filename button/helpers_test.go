package button

import (
	"image"
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func show(t *testing.T, view func()) *ui.Tester {
	t.Helper()
	return uitest.Open(t, view, 300, 200)
}

// heard counts the edits el reports into n.
func heard(n *int, el ui.Element) { el.OnChange(func() { *n++ }) }

func counts(n *int) func() { return func() { *n++ } }

func nothing() {}

func middle(r ui.Rect) ui.Point { return ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2} }

func at(x, y float32) ui.Point { return ui.Point{X: x, Y: y} }

// box returns where the element named name lies.
func box(t *testing.T, tt *ui.Tester, name string) ui.Rect {
	t.Helper()
	a, ok := tt.AccessNamed(name)
	if !ok {
		t.Fatalf("%q is no name in %q", name, tt.Texts())
	}
	return a.UnclippedBounds
}

func access(t *testing.T, tt *ui.Tester, name string) ui.AccessInfo {
	t.Helper()
	a, ok := tt.AccessNamed(name)
	if !ok {
		t.Fatalf("%q is no name in %q", name, tt.Texts())
	}
	return a
}

func has(tt *ui.Tester, name string) bool {
	_, ok := tt.AccessNamed(name)
	return ok
}

func near(img *image.RGBA, x, y int, want s.Color) bool {
	p := img.RGBAAt(x, y)
	d := func(a, b uint8) bool { return a-b < 4 || b-a < 4 }
	return d(p.R, want.R) && d(p.G, want.G) && d(p.B, want.B)
}

func rest(tt *ui.Tester) *image.RGBA {
	tt.Frame()
	tt.Advance(2 * time.Second)
	return tt.Image()
}

// moves counts the steps, of ten, that change the picture.
func moves(tt *ui.Tester) int {
	n, last := 0, tt.Image()
	for range 10 {
		tt.Advance(100 * time.Millisecond)
		img := tt.Image()
		if !same(img, last) {
			n++
		}
		last = img
	}
	return n
}

func same(a, b *image.RGBA) bool { return a.Rect == b.Rect && slices.Equal(a.Pix, b.Pix) }

// items are choices with IDs unlike their labels.
func items(labels ...string) []Item {
	var out []Item
	for _, l := range labels {
		out = append(out, Item{ID: "id-" + l, Label: l})
	}
	return out
}

// open builds view alone, for its panic.
func open(view func()) func() { return func() { ui.NewTester(view, 300, 200).Close() } }
