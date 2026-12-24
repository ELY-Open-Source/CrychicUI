package home

import (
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
	tt.Advance(2 * time.Second)
	return tt
}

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

// moves checks whether something still moves.
func moves(t *testing.T, tt *ui.Tester, what string, want bool) {
	t.Helper()
	if got := tt.Animating() || tt.FrameRequested(); got != want {
		t.Errorf("%s: moving %v, want %v", what, got, want)
	}
}

// refuses checks that view panics with want.
func refuses(t *testing.T, want string, view func()) {
	t.Helper()
	uitest.Panics(t, want, func() { ui.NewTester(view, 600, 600) })
}

// inside fails when r leaves left..right.
func inside(t *testing.T, name string, r ui.Rect, left, right float32) {
	t.Helper()
	if r.W <= 0 || r.X < left-0.5 || r.X+r.W > right+0.5 {
		t.Errorf("%s spans %.1f..%.1f, outside %.1f..%.1f", name, r.X, r.X+r.W, left, right)
	}
}

func bitmap() *ui.Bitmap { return ui.NewBitmap(picture()) }

func sig[T comparable](v T) *ui.Signal[T] { return ui.NewSignal(v) }

func lists[T any](v ...T) *ui.Signal[[]T] { return ui.NewSignalFunc(v, nil) }
