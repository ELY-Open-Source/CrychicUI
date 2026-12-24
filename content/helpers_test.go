package content

import (
	"bytes"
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

// refuses checks that a later set panics with want.
func refuses(t *testing.T, tt *ui.Tester, want string, set func()) {
	t.Helper()
	uitest.Panics(t, want, func() {
		set()
		tt.Frame()
	})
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

func within(w float32, view func()) func() {
	return func() { ui.Column().Style(s.Width(w)).Children(view) }
}

// inside fails when r leaves left..right.
func inside(t *testing.T, name string, r ui.Rect, left, right float32) {
	t.Helper()
	if r.W <= 0 || r.X < left-0.5 || r.X+r.W > right+0.5 {
		t.Errorf("%s spans %.1f..%.1f, outside %.1f..%.1f", name, r.X, r.X+r.W, left, right)
	}
}

// pixels copies what the window shows in r.
func pixels(tt *ui.Tester, r ui.Rect) []byte {
	img := tt.Image()
	var out []byte
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		from := img.PixOffset(int(r.X), y)
		out = append(out, img.Pix[from:from+4*int(r.W)]...)
	}
	return out
}

// redraws checks that change alters the pixels in r.
func redraws(t *testing.T, tt *ui.Tester, what string, r ui.Rect, change func()) {
	t.Helper()
	before := pixels(tt, r)
	change()
	tt.Frame()
	uitest.Rests(t, tt, what)
	if bytes.Equal(before, pixels(tt, r)) {
		t.Errorf("%s looks as before", what)
	}
}

// edits counts the caller's OnChange calls on root.
func edits(root ui.Element) *int {
	n := new(int)
	root.OnChange(func() { *n++ })
	return n
}

// changed checks how often the caller heard an edit.
func changed(t *testing.T, n *int, want int) {
	t.Helper()
	if *n != want {
		t.Errorf("%d changes reported, want %d", *n, want)
	}
}

// keeps checks a signal's value.
func keeps[T comparable](t *testing.T, what string, v *ui.Signal[T], want T) {
	t.Helper()
	if v.Peek() != want {
		t.Errorf("%s is %v, want %v", what, v.Peek(), want)
	}
}

// checked asks what assistive technology hears of name.
func checked(t *testing.T, tt *ui.Tester, name string, want bool) {
	t.Helper()
	if tt.Checked(name) != want {
		t.Errorf("%q checked is %v, want %v", name, !want, want)
	}
}

func fixed[T any](v T) func() T { return func() T { return v } }
