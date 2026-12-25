package schedule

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

func TestEventBlockMovesByKeys(t *testing.T) {
	event := ui.NewSignal(testEvent())
	changes := 0
	tt := uitest.Open(t, uitest.Padded(func() { EventBlock(event).OnChange(func() { changes++ }) }), 400, 300)
	tt.Advance(2 * time.Second)
	tabTo(t, tt, "Design review")
	for _, c := range []struct {
		key  ui.Key
		hour int
	}{{ui.KeyDown, 11}, {ui.KeyUp, 10}, {ui.KeyUp, 9}} {
		before := uitest.Baseline()
		press(tt, 0, c.key)
		uitest.Cues(t, before, sound.Drop)
		if got := event.Peek(); got.Start.Hour() != c.hour || got.End.Hour() != c.hour+1 {
			t.Errorf("event %v to %v, want hour %d", got.Start, got.End, c.hour)
		}
	}
	if changes != 3 {
		t.Errorf("%d changes, want 3", changes)
	}
	clean(t, tt)
}

func TestDragCreateByKeys(t *testing.T) {
	start, end := ui.NewSignal(at(23, 13, 0)), ui.NewSignal(at(23, 13, 0))
	created, changes := ui.NewSignal(false), 0
	tt := uitest.Open(t, uitest.Padded(func() {
		DragCreate(start, end, created, DragCreateOptions{}).OnChange(func() { changes++ })
	}), 400, 300)
	tt.Advance(2 * time.Second)
	tabTo(t, tt, "Drag to create")
	press(tt, 0, ui.KeyUp)
	if !end.Peek().Equal(start.Peek()) {
		t.Errorf("end %v passed the start", end.Peek())
	}
	press(tt, 0, ui.KeyDown)
	press(tt, 0, ui.KeyDown)
	press(tt, 0, ui.KeyUp)
	if created.Peek() || changes != 0 {
		t.Error("created before Enter")
	}
	before := uitest.Baseline()
	press(tt, 0, ui.KeyEnter)
	uitest.Cues(t, before, sound.Pop)
	press(tt, 0, ui.KeyEnter)
	if !created.Peek() || end.Peek().Hour() != 14 || changes != 1 {
		t.Errorf("created %v, end %v, %d changes", created.Peek(), end.Peek(), changes)
	}
	// The caller resets the flag; Enter again creates nothing.
	created.Set(false)
	before = uitest.Baseline()
	press(tt, 0, ui.KeyEnter)
	uitest.Cues(t, before)
	if created.Peek() || changes != 1 {
		t.Errorf("Enter made it again: %d changes", changes)
	}
	clean(t, tt)
}

func TestDragCreateCancels(t *testing.T) {
	start, end := ui.NewSignal(at(23, 13, 0)), ui.NewSignal(at(23, 13, 0))
	created, changes, escapes := ui.NewSignal(false), 0, 0
	tt := uitest.Open(t, uitest.Padded(func() {
		ui.Column().OnShortcut(0, ui.KeyEscape, func() { escapes++ }).Children(func() {
			DragCreate(start, end, created, DragCreateOptions{}).OnChange(func() { changes++ })
			ui.Button("After")
		})
	}), 400, 300)
	tt.Advance(2 * time.Second)
	kept := func(when string) {
		t.Helper()
		if !end.Peek().Equal(start.Peek()) || created.Peek() || changes != 0 {
			t.Errorf("%s: end %v, created %v, %d changes", when, end.Peek(), created.Peek(), changes)
		}
	}
	tabTo(t, tt, "Drag to create")
	press(tt, 0, ui.KeyDown)
	press(tt, 0, ui.KeyDown)
	press(tt, 0, ui.KeyTab)
	kept("Tab away")
	press(tt, ui.Shift, ui.KeyTab)
	press(tt, 0, ui.KeyDown)
	press(tt, 0, ui.KeyEscape)
	kept("Escape")
	if escapes != 0 {
		t.Error("the Escape that cancels went on")
	}
	press(tt, 0, ui.KeyEnter)
	kept("Enter after Escape")
	press(tt, 0, ui.KeyEscape)
	if escapes != 1 {
		t.Errorf("an idle Escape was taken: %d", escapes)
	}
	// A drag that ends above the start changes nothing.
	p := uitest.Find(t, tt, "Drag to create").Center()
	tt.Press(p, 0)
	tt.MoveTo(ui.Point{X: p.X, Y: p.Y + 60})
	tt.MoveTo(ui.Point{X: p.X, Y: p.Y - 60})
	tt.Release(ui.Point{X: p.X, Y: p.Y - 60})
	tt.Advance(time.Second)
	kept("upward drag")
	clean(t, tt)
}

func TestDragCreateKeepsTheCallersEnd(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyEscape, ui.KeyTab, ui.KeyEnter} {
		start, end := ui.NewSignal(at(23, 12, 0)), ui.NewSignal(at(23, 13, 0))
		created, changes := ui.NewSignal(false), 0
		tt := uitest.Open(t, uitest.Padded(func() {
			DragCreate(start, end, created, DragCreateOptions{}).OnChange(func() { changes++ })
			ui.Button("After")
		}), 400, 300)
		tt.Advance(2 * time.Second)
		tabTo(t, tt, "Drag to create")
		press(tt, 0, ui.KeyDown)
		end.Set(at(23, 16, 0))
		tt.Frame()
		press(tt, 0, key)
		if end.Peek().Hour() != 16 || created.Peek() || changes != 0 {
			t.Errorf("key %v: end %v, created %v, %d changes", key, end.Peek(), created.Peek(), changes)
		}
		// A new preview starts from the caller's end.
		tt.Focus("Drag to create")
		press(tt, 0, ui.KeyDown)
		press(tt, 0, ui.KeyEscape)
		if end.Peek().Hour() != 16 {
			t.Errorf("key %v: a later cancel gives %v", key, end.Peek())
		}
		clean(t, tt)
	}
}

func TestDragCreateEnterDuringADrag(t *testing.T) {
	start, end := ui.NewSignal(at(23, 13, 0)), ui.NewSignal(at(23, 13, 0))
	created, changes := ui.NewSignal(false), 0
	tt := uitest.Open(t, uitest.Padded(func() {
		DragCreate(start, end, created, DragCreateOptions{}).OnChange(func() { changes++ })
	}), 400, 300)
	tt.Advance(2 * time.Second)
	tabTo(t, tt, "Drag to create")
	before := uitest.Baseline()
	p := uitest.Find(t, tt, "Drag to create").Center()
	to := ui.Point{X: p.X, Y: p.Y + 60}
	tt.Press(p, 0)
	tt.MoveTo(to)
	press(tt, 0, ui.KeyEnter)
	tt.Release(to)
	tt.Advance(time.Second)
	uitest.Cues(t, before, sound.Pop)
	if !created.Peek() || changes != 1 {
		t.Errorf("created %v after %d changes, want 1", created.Peek(), changes)
	}
	clean(t, tt)
}
