package game

import (
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// start shows view padded, without waiting for its arrival.
func start(t *testing.T, view func(), width, height float32) *ui.Tester {
	t.Helper()
	return uitest.Open(t, uitest.Padded(view), width, height)
}

// open shows view padded, once its arrival is over.
func open(t *testing.T, view func(), width, height float32) *ui.Tester {
	t.Helper()
	tt := start(t, view, width, height)
	uitest.Settles(t, tt, "arrival")
	return tt
}

// list is a caller's list; every Set wakes its readers.
func list[T any](items ...T) *ui.Signal[[]T] { return ui.NewSignalFunc(items, nil) }

func moving(tt *ui.Tester) bool { return tt.Animating() || tt.FrameRequested() }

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

// tryClick clicks what may be disabled or gone.
func tryClick(tt *ui.Tester, name string) {
	_ = tt.Click(name)
	tt.Frame()
}

// heard lists cues played since before, a Baseline.
func heard(before []sound.Cue) []sound.Cue {
	after, n := sound.Recent(), 0
	for !slices.Equal(before[n:], after[:len(after)-n]) {
		n++
	}
	return after[len(after)-n:]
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

// swapped sets l to its first two items exchanged.
func swapped[T any](l *ui.Signal[[]T]) {
	all := slices.Clone(l.Peek())
	all[0], all[1] = all[1], all[0]
	l.Set(all)
}

// fixed is a Rand that always answers n.
func fixed(n int) func(int) int { return func(int) int { return n } }

const flipTime = 100 * time.Millisecond
