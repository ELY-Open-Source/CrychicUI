package learn

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// tabTo presses Tab until name holds the focus.
func tabTo(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	for range 30 {
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if tt.Focused(name) {
			return
		}
	}
	t.Fatalf("Tab never reaches %q", name)
}

// press sends one key and lets its effects show.
func press(tt *ui.Tester, mods ui.Modifiers, key ui.Key) {
	tt.Key(mods, key)
	tt.Advance(time.Second)
}

// clean fails on MyGo's diagnostics.
func clean(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if n := len(tt.Untracked()) + len(tt.OwnedWrites()) + len(tt.StaticEffects()) + len(tt.StoreWrites()); n != 0 {
		t.Errorf("diagnostics: %v %v %v %v", tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects(), tt.StoreWrites())
	}
}

func TestOrderStepsByKeys(t *testing.T) {
	a, b := Step{ID: "a", Text: "Wedge"}, Step{ID: "b", Text: "Center"}
	steps, changes := list(b, a), 0
	tt := uitest.Open(t, uitest.Padded(func() {
		OrderSteps(steps, []Step{a, b}, OrderStepsOptions{}).OnChange(func() { changes++ })
	}), 500, 300)
	tt.Advance(2 * time.Second)
	tabTo(t, tt, "Wedge")
	before := uitest.Baseline()
	press(tt, ui.Alt, ui.KeyUp)
	uitest.Cues(t, before, sound.Drop)
	press(tt, ui.Alt, ui.KeyUp)
	if steps.Peek()[0] != a || changes != 1 || !tt.Focused("Wedge") {
		t.Errorf("steps %v, %d changes, focus kept %v", steps.Peek(), changes, tt.Focused("Wedge"))
	}
	press(tt, ui.Alt, ui.KeyDown)
	press(tt, ui.Alt, ui.KeyDown)
	if steps.Peek()[1] != a || changes != 2 {
		t.Errorf("steps %v, %d changes", steps.Peek(), changes)
	}
	clean(t, tt)
}
