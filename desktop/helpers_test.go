package desktop

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// show opens view, padded, and waits for its arrival.
func show(t *testing.T, view func(), width, height float32) *ui.Tester {
	t.Helper()
	tt := uitest.Open(t, uitest.Padded(view), width, height)
	uitest.Settles(t, tt, "arrival")
	return tt
}

// click clicks name and lets the change rest.
func click(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	uitest.Click(t, tt, name)
	tt.Frame()
}

func exact(tt *ui.Tester, s string) bool { return slices.Contains(tt.Texts(), s) }

// panics checks that building view panics with want inside.
func panics(t *testing.T, want string, view func()) {
	t.Helper()
	defer func() {
		t.Helper()
		if r := recover(); r == nil || !strings.Contains(fmt.Sprint(r), want) {
			t.Errorf("panic %v, want %q", r, want)
		}
	}()
	ui.NewTester(view, 600, 600).Close()
}

// refuses checks that a later bad value panics too.
func refuses(t *testing.T, want string, set func()) {
	t.Helper()
	defer func() {
		t.Helper()
		if r := recover(); r == nil || !strings.Contains(fmt.Sprint(r), want) {
			t.Errorf("later panic %v, want %q", r, want)
		}
	}()
	set()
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

// checked tells whether name shows as checked.
func checked(t *testing.T, tt *ui.Tester, name string, want bool) {
	t.Helper()
	if got := tt.Checked(name); got != want {
		t.Errorf("%q checked %v, want %v", name, got, want)
	}
}

func list[T any](items ...T) *ui.Signal[[]T] { return ui.NewSignalFunc(items, nil) }

func nothing() {}
