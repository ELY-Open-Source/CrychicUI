package project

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

func TestChecklistTitlesAreNamed(t *testing.T) {
	items := ui.NewSignalFunc([]ChecklistItem{{ID: "a", Title: "Write notes"}}, nil)
	tt := uitest.Open(t, uitest.Padded(func() { Checklist(items, ChecklistOptions{}) }), 500, 400)
	tt.Advance(2 * time.Second)
	for _, a := range tt.AccessAll() {
		if a.Focusable && a.Name == "" {
			t.Errorf("unnamed focusable at %v", a.UnclippedBounds)
		}
	}
	clean(t, tt)
}

func TestTimelineResizesByKeys(t *testing.T) {
	tasks := ui.NewSignalFunc([]TimelineTask{{ID: "beta", Title: "Beta", Start: 0.5, End: 0.95}}, nil)
	changes := 0
	tt := uitest.Open(t, uitest.Padded(func() { Timeline(tasks, TimelineOptions{}).OnChange(func() { changes++ }) }), 600, 200)
	tt.Advance(2 * time.Second)
	tabTo(t, tt, "Beta")
	before := uitest.Baseline()
	press(tt, 0, ui.KeyRight)
	uitest.Cues(t, before, sound.Tick)
	if got := tasks.Peek()[0].End; got != 1 || changes != 1 {
		t.Errorf("end %v, %d changes", got, changes)
	}
	before = uitest.Baseline()
	press(tt, 0, ui.KeyRight)
	uitest.Cues(t, before)
	press(tt, 0, ui.KeyLeft)
	if got := tasks.Peek()[0].End; got < 0.94 || got > 0.96 || changes != 2 {
		t.Errorf("end %v, %d changes", got, changes)
	}
	clean(t, tt)
}

func TestWhiteboardMovesByKeys(t *testing.T) {
	notes := ui.NewSignalFunc([]StickyNote{{ID: "a", Text: "Ship it", X: 0.2, Y: 0.2}}, nil)
	changes := 0
	tt := uitest.Open(t, uitest.Padded(func() { Whiteboard(notes).OnChange(func() { changes++ }) }), 600, 420)
	tt.Advance(2 * time.Second)
	tabTo(t, tt, "Ship it")
	before := uitest.Baseline()
	press(tt, 0, ui.KeyRight)
	uitest.Cues(t, before, sound.Drop)
	press(tt, 0, ui.KeyDown)
	if got := notes.Peek()[0]; got.X < 0.24 || got.X > 0.26 || got.Y < 0.24 || got.Y > 0.26 || changes != 2 {
		t.Errorf("note at %v %v, %d changes", got.X, got.Y, changes)
	}
	press(tt, 0, ui.KeyLeft)
	press(tt, 0, ui.KeyUp)
	if got := notes.Peek()[0]; got.X > 0.21 || got.Y > 0.21 || changes != 4 {
		t.Errorf("note at %v %v, %d changes", got.X, got.Y, changes)
	}
	clean(t, tt)
}
