package feedback

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// change sets a value from outside and shows a frame.
func change[T any](tt *ui.Tester, sig *ui.Signal[T], v T) {
	sig.Set(v)
	tt.Frame()
}

// loops checks that frames keep coming.
func loops(t *testing.T, tt *ui.Tester, what string) {
	t.Helper()
	tt.Advance(3 * time.Second)
	if !tt.Animating() && !tt.FrameRequested() {
		t.Errorf("%s: loop stopped", what)
	}
}

// panics checks that view panics with the whole message.
func panics(t *testing.T, want string, view func()) {
	t.Helper()
	uitest.Panics(t, want, func() { ui.Render(view, 200, 200, 1) })
}

// panicsLater checks that a later value panics with the message.
func panicsLater[T any](t *testing.T, want string, good, bad T, view func(v *ui.Signal[T])) {
	t.Helper()
	sig := ui.NewSignalFunc(good, nil)
	tt := ui.NewTester(func() { view(sig) }, 300, 200)
	defer func() {
		// The Tester may be broken by the panic it had.
		defer func() { _ = recover() }()
		tt.Close()
	}()
	uitest.Panics(t, want, func() { change(tt, sig, bad) })
}

// tinted reports whether the frame pixel is exactly k.
func tinted(tt *ui.Tester, x, y int, k s.Color) bool {
	p := tt.Image().RGBAAt(x, y)
	return p.R == k.R && p.G == k.G && p.B == k.B
}

// count is how many pixels of r are exactly k.
func count(tt *ui.Tester, r ui.Rect, k s.Color) int {
	img, n := tt.Image(), 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if p := img.RGBAAt(x, y); p.R == k.R && p.G == k.G && p.B == k.B {
				n++
			}
		}
	}
	return n
}

// wide lays view out in a column width wide.
func wide(width float32, view func()) func() {
	return func() { ui.Column().Style(s.Width(width), s.Gap(8)).Children(view) }
}

// missing is the panic text of a nil parameter.
func missing(component, label, what string) string {
	var text string
	func() {
		defer func() { text = recover().(string) }()
		needed(component, label, what, (func())(nil))
	}()
	return text
}
