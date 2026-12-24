package navigation

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

// open shows view in a window of w by h.
func open(t *testing.T, view func(), w, h float32) *ui.Tester {
	t.Helper()
	return uitest.Open(t, view, w, h)
}

// panics checks that building view panics with want.
func panics(t *testing.T, want string, view func()) {
	t.Helper()
	uitest.Panics(t, want, func() { ui.NewTester(view, 400, 600).Close() })
}

func moving(tt *ui.Tester) bool { return tt.Animating() || tt.FrameRequested() }

func middle(r ui.Rect) ui.Point { return ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2} }

// tally counts an element's OnChange.
func tally(n *int) func() { return func() { *n++ } }

// scrolls is Settles plus the scroll bar's later fade.
func scrolls(t *testing.T, tt *ui.Tester, what string) {
	t.Helper()
	if !moving(tt) {
		t.Errorf("%s: no animation", what)
	}
	tt.Advance(time.Second)
	uitest.Rests(t, tt, what)
}
