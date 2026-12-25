package game

import (
	"slices"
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

func TestInventorySwapsByKeys(t *testing.T) {
	slots := list(Item{ID: "a", Name: "Bolts", Icon: "gem", Count: 1}, Item{}, Item{}, Item{})
	changes := 0
	tt := uitest.Open(t, uitest.Padded(func() {
		Inventory(slots, InventoryOptions{Columns: 2}).OnChange(func() { changes++ })
	}), 400, 500)
	tt.Advance(2 * time.Second)
	tabTo(t, tt, "Bolts")
	at := func() int {
		return slices.IndexFunc(slots.Peek(), func(it Item) bool { return it.ID == "a" })
	}
	for i, c := range []struct {
		key  ui.Key
		want int
	}{{ui.KeyRight, 1}, {ui.KeyDown, 3}, {ui.KeyLeft, 2}, {ui.KeyUp, 0}} {
		before := uitest.Baseline()
		press(tt, ui.Alt, c.key)
		uitest.Cues(t, before, sound.Drop)
		if at() != c.want || changes != i+1 || !tt.Focused("Bolts") {
			t.Fatalf("step %d: slot %d, %d changes, focus kept %v", i, at(), changes, tt.Focused("Bolts"))
		}
	}
	press(tt, ui.Alt, ui.KeyLeft)
	press(tt, ui.Alt, ui.KeyUp)
	if at() != 0 || changes != 4 {
		t.Errorf("an edge moved: slot %d, %d changes", at(), changes)
	}
	clean(t, tt)
}
