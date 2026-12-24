package overlay

import (
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// bump returns a func that counts its calls into n.
func bump(n *int) func() { return func() { *n++ } }

// heard counts the IDs reported into n.
func heard(n *int) func(string) { return func(string) { *n++ } }

// panics checks that view panics with the whole text.
func panics(t *testing.T, text string, view func()) {
	t.Helper()
	uitest.Panics(t, text, func() { ui.NewTester(view, 400, 600) })
}

func middle(r ui.Rect) ui.Point { return ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2} }

// block is a labeled button of a fixed size.
func block(label string, w, h float32) ui.Element {
	return ui.ButtonBase().Label(label).Style(s.Width(w), s.Height(h))
}

// toggle is a button turning open for a test overlay.
func toggle(label string, open *ui.Signal[bool]) ui.Element {
	return block(label, 100, 32).OnClick(func() { open.Set(!open.Peek()) }).Children(func() { ui.Text(label) })
}

// turn sets open from the app and draws a frame.
func turn(tt *ui.Tester, open *ui.Signal[bool], on bool) {
	open.Set(on)
	tt.Frame()
}

// is reports whether the pixel there has color c.
func is(tt *ui.Tester, x, y float32, c s.Color) bool {
	p := tt.Image().RGBAAt(int(x), int(y))
	return p.R == c.R && p.G == c.G && p.B == c.B
}

func gone(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	if _, ok := tt.Find(name); ok {
		t.Fatalf("%q still shown in %q", name, tt.Texts())
	}
}
