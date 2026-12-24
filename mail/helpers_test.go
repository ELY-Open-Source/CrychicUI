package mail

import (
	"maps"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// open shows view inset, two seconds after it came.
func open(t *testing.T, view func(), width, height float32) *ui.Tester {
	t.Helper()
	tt := uitest.Open(t, uitest.Padded(view), width, height)
	settles(tt)
	return tt
}

func settles(tt *ui.Tester) { tt.Advance(2 * time.Second) }

// clicked clicks name and checks the cues it plays.
func clicked(t *testing.T, tt *ui.Tester, name string, want ...sound.Cue) {
	t.Helper()
	before := uitest.Baseline()
	uitest.Click(t, tt, name)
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

// still checks that nothing moves any more.
func still(t *testing.T, tt *ui.Tester, what string) {
	t.Helper()
	if tt.Animating() || tt.FrameRequested() {
		t.Errorf("%s: still animates", what)
	}
}

// refuses checks that view panics with want.
func refuses(t *testing.T, want string, view func()) {
	t.Helper()
	uitest.Panics(t, want, func() { ui.NewTester(view, 600, 600) })
}

func sig[T comparable](v T) *ui.Signal[T] { return ui.NewSignal(v) }

func lists[T any](v ...T) *ui.Signal[[]T] { return ui.NewSignalFunc(v, nil) }

func flags(on ...string) *ui.Signal[map[string]bool] {
	all := map[string]bool{}
	for _, id := range on {
		all[id] = true
	}
	return ui.NewSignalFunc(all, maps.Equal)
}

// swap2 turns a list's first two round.
func swap2[T any](v *ui.Signal[[]T]) {
	all := append([]T(nil), v.Peek()...)
	all[0], all[1] = all[1], all[0]
	v.Set(all)
}

// swapUnderPress presses name, reorders the data, then releases there.
func swapUnderPress(t *testing.T, tt *ui.Tester, name string, reorder func()) {
	t.Helper()
	at := uitest.Find(t, tt, name).Center()
	tt.Press(at, 0)
	reorder()
	tt.Frame()
	tt.Release(at)
	tt.Frame()
}

// followPress presses name, reorders, and releases where it went.
func followPress(t *testing.T, tt *ui.Tester, name string, reorder func()) {
	t.Helper()
	tt.Press(uitest.Find(t, tt, name).Center(), 0)
	tt.Frame()
	reorder()
	tt.Frame()
	tt.Release(uitest.Find(t, tt, name).Center())
	tt.Frame()
}

func testMail() Mail {
	return Mail{ID: "m1", Sender: "Ana", Subject: "Release", Preview: "Notes", Body: "Ready", Time: "10:00", Unread: true}
}

func twoMails() []Mail {
	a := Mail{ID: "a", Sender: "Maya Chen", Subject: "Launch", Time: "9:42", Unread: true}
	b := Mail{ID: "b", Sender: "Daniel Okafor", Subject: "Crash fix", Time: "9:10"}
	return []Mail{a, b}
}

// now is where a tester's clock starts.
func now() time.Time { return time.Unix(1_000_000, 0) }
