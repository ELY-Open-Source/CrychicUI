package marketing

import (
	"image"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// open shows view inset, two seconds after it came.
func open(t *testing.T, view func(), width, height float32) *ui.Tester {
	t.Helper()
	return settled(uitest.Open(t, uitest.Padded(view), width, height))
}

// within shows view as wide as the window.
func within(t *testing.T, view func(), width, height float32) *ui.Tester {
	t.Helper()
	return settled(uitest.Open(t, fixed(width, view), width, height))
}

func fixed(width float32, view func()) func() {
	return func() { ui.Column().Style(s.Width(width)).Children(view) }
}

func settled(tt *ui.Tester) *ui.Tester {
	tt.Advance(2 * time.Second)
	return tt
}

// clicked clicks name and checks the cues it plays.
func clicked(t *testing.T, tt *ui.Tester, name string, want ...sound.Cue) {
	t.Helper()
	before := uitest.Baseline()
	uitest.Click(t, tt, name)
	tt.Frame()
	uitest.Cues(t, before, want...)
}

// typed clicks the field name and types text into it.
func typed(t *testing.T, tt *ui.Tester, name, text string) {
	t.Helper()
	uitest.Click(t, tt, name)
	tt.Type(text)
	tt.Frame()
}

// entered presses Enter and checks the cues it plays.
func entered(t *testing.T, tt *ui.Tester, want ...sound.Cue) {
	t.Helper()
	before := uitest.Baseline()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	uitest.Cues(t, before, want...)
}

// shows checks that each text shows, whole.
func shows(t *testing.T, tt *ui.Tester, want ...string) {
	t.Helper()
	for _, s := range want {
		if !tt.HasExactText(s) {
			t.Errorf("no %q in %q", s, tt.Texts())
		}
	}
}

func hides(t *testing.T, tt *ui.Tester, gone ...string) {
	t.Helper()
	for _, s := range gone {
		if tt.HasExactText(s) {
			t.Errorf("%q in %q", s, tt.Texts())
		}
	}
}

func holds[T comparable](t *testing.T, what string, v *ui.Signal[T], want T) {
	t.Helper()
	if got := v.Peek(); got != want {
		t.Errorf("%s: %v, want %v", what, got, want)
	}
}

// refuses checks that view panics with want.
func refuses(t *testing.T, want string, view func()) {
	t.Helper()
	uitest.Panics(t, want, func() { ui.NewTester(view, 600, 600) })
}

func count(tt *ui.Tester, s string) int {
	n := 0
	for _, x := range tt.Texts() {
		if x == s {
			n++
		}
	}
	return n
}

// swapUnderPress presses name, reorders, then releases there.
func swapUnderPress(t *testing.T, tt *ui.Tester, name string, reorder func()) {
	t.Helper()
	at := uitest.Find(t, tt, name).Center()
	tt.Press(at, 0)
	reorder()
	tt.Frame()
	tt.Release(at)
	tt.Frame()
}

// inside fails when r leaves left..right.
func inside(t *testing.T, name string, r ui.Rect, left, right float32) {
	t.Helper()
	if r.W <= 0 || r.X < left-0.5 || r.X+r.W > right+0.5 {
		t.Errorf("%s spans %.1f..%.1f, outside %.1f..%.1f", name, r.X, r.X+r.W, left, right)
	}
}

func photo() *ui.Bitmap { return ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 8, 6))) }

func nothing() {}

func sig[T comparable](v T) *ui.Signal[T] { return ui.NewSignal(v) }

func lists[T any](v ...T) *ui.Signal[[]T] { return ui.NewSignalFunc(v, nil) }

func newForm() ContactForm { return ContactForm{sig(""), sig(""), sig("")} }
