package geo

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// open shows view inset in its own window.
func open(t *testing.T, view func(), width, height float32) *ui.Tester {
	t.Helper()
	return uitest.Open(t, uitest.Padded(view), width, height)
}

func moving(tt *ui.Tester) bool { return tt.Animating() || tt.FrameRequested() }

func settles(t *testing.T, tt *ui.Tester) {
	t.Helper()
	uitest.Rests(t, tt, "geo")
}

func click(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	uitest.Click(t, tt, name)
	tt.Frame()
}

func baseline() []sound.Cue { return uitest.Baseline() }

func cues(t *testing.T, before []sound.Cue, want ...sound.Cue) {
	t.Helper()
	uitest.Cues(t, before, want...)
}

func exact(tt *ui.Tester, text string) bool { return slices.Contains(tt.Texts(), text) }

// expect checks that every text shows.
func expect(t *testing.T, tt *ui.Tester, texts ...string) {
	t.Helper()
	for _, text := range texts {
		if !exact(tt, text) {
			t.Errorf("missing %q in %q", text, tt.Texts())
		}
	}
}

// recovers checks that fn panics with want in its text.
func recovers(t *testing.T, want string, fn func()) {
	t.Helper()
	defer func() {
		t.Helper()
		if r := recover(); r == nil || !strings.Contains(fmt.Sprint(r), want) {
			t.Errorf("panic %v, want %q", r, want)
		}
	}()
	fn()
}

func panics(t *testing.T, want string, view func()) {
	t.Helper()
	recovers(t, want, func() { ui.Render(view, 600, 600, 1) })
}

func rectOf(t *testing.T, tt *ui.Tester, name string) ui.Rect {
	t.Helper()
	return uitest.Find(t, tt, name)
}

func press(tt *ui.Tester, x, y float32) {
	tt.PressButton(ui.Point{X: x, Y: y}, 0, 1)
	tt.Frame()
}

func release(tt *ui.Tester, x, y float32) {
	tt.ReleaseButton(ui.Point{X: x, Y: y}, 0)
	tt.Frame()
}

// swapUnderPress presses name, reorders, then releases there.
func swapUnderPress(t *testing.T, tt *ui.Tester, name string, reorder func()) {
	t.Helper()
	at := rectOf(t, tt, name).Center()
	press(tt, at.X, at.Y)
	reorder()
	tt.Frame()
	release(tt, at.X, at.Y)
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

// listOf is a caller's list; every Set wakes its readers.
func listOf[T any](items ...T) *ui.Signal[[]T] { return ui.NewSignalFunc(items, nil) }

// swapFirst exchanges the first two items of a list.
func swapFirst[T any](list *ui.Signal[[]T]) {
	next := slices.Clone(list.Peek())
	next[0], next[1] = next[1], next[0]
	list.Set(next)
}
