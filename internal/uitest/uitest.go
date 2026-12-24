// Package uitest holds the helpers component tests share.
package uitest

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Open shows view and checks its reports at the end.
func Open(t testing.TB, view func(), width, height float32) *ui.Tester {
	t.Helper()
	return OpenAt(t, time.Time{}, view, width, height)
}

// OpenAt is Open with the clock starting at now.
func OpenAt(t testing.TB, now time.Time, view func(), width, height float32) *ui.Tester {
	t.Helper()
	tt := ui.NewTesterWith(view, width, height, ui.TesterOptions{Now: now})
	t.Cleanup(func() {
		t.Helper()
		for _, r := range []struct {
			name string
			at   []string
		}{{"Untracked", tt.Untracked()}, {"OwnedWrites", tt.OwnedWrites()}, {"StaticEffects", tt.StaticEffects()}, {"StoreWrites", tt.StoreWrites()}} {
			if len(r.at) > 0 {
				t.Errorf("%s: %q", r.name, r.at)
			}
		}
		tt.Close()
	})
	return tt
}

// Padded lays view out in a column, 10 DIP in.
func Padded(view func()) func() {
	return func() { ui.Column().Style(s.Padding(10), s.Gap(8)).Children(view) }
}

// Find returns where the element labeled or showing name is.
func Find(t testing.TB, tt *ui.Tester, name string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(name)
	if !ok {
		t.Fatalf("%q not shown in %q", name, tt.Texts())
	}
	return r
}

// Click clicks the element labeled or showing name.
func Click(t testing.TB, tt *ui.Tester, name string) {
	t.Helper()
	if err := tt.Click(name); err != nil {
		t.Fatalf("click %q: %v", name, err)
	}
}

func atRest(tt *ui.Tester) bool { return !tt.Animating() && !tt.FrameRequested() }

// Settles checks that something moves now, then rests.
func Settles(t testing.TB, tt *ui.Tester, what string) {
	t.Helper()
	if atRest(tt) {
		t.Errorf("%s: no animation", what)
	}
	Rests(t, tt, what)
}

// Rests checks that nothing moves two seconds from now.
func Rests(t testing.TB, tt *ui.Tester, what string) {
	t.Helper()
	tt.Advance(2 * time.Second)
	if !atRest(tt) {
		t.Errorf("%s: animation never settled", what)
	}
}

// Panics checks that fn panics with the whole message want.
func Panics(t testing.TB, want string, fn func()) {
	t.Helper()
	defer func() {
		t.Helper()
		if r := recover(); r == nil || fmt.Sprint(r) != want {
			t.Errorf("panic %v, want %q", r, want)
		}
	}()
	fn()
}

// Baseline fills sound.Recent, so that Cues finds later cues.
func Baseline() []sound.Cue {
	all := sound.Cues()
	for i := range 2 * len(all) {
		sound.Play(all[i%len(all)])
	}
	return sound.Recent()
}

// Cues checks the cues played since before, a Baseline.
func Cues(t testing.TB, before []sound.Cue, want ...sound.Cue) {
	t.Helper()
	after := sound.Recent()
	if len(before) != len(after) {
		t.Fatalf("%d cues before, %d after: before is no Baseline", len(before), len(after))
	}
	n := 0
	for !slices.Equal(before[n:], after[:len(after)-n]) {
		n++
	}
	if got := after[len(after)-n:]; !slices.Equal(got, want) {
		t.Errorf("cues %v, want %v", got, want)
	}
}
