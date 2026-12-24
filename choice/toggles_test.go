package choice

import (
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestIconToggles(t *testing.T) {
	names := []string{"Favorite", "Show password", "Unlock", "Mute"}
	on := make([]*ui.Signal[bool], len(names))
	for i := range on {
		on[i] = ui.NewSignal(false)
	}
	changes, changed := count()
	tt := uitest.Open(t, func() {
		ui.Row().Style(s.Gap(8)).Children(func() {
			IconToggle(names[0], "star", "star-off", on[0]).OnChange(changed)
			VisibilityToggle(names[1], on[1]).OnChange(changed)
			LockToggle(names[2], on[2]).OnChange(changed)
			MuteToggle(names[3], on[3]).OnChange(changed)
		})
	}, 300, 80)
	before := uitest.Baseline()
	for i, name := range names {
		uitest.Click(t, tt, name)
		if !on[i].Peek() || *changes != i+1 {
			t.Fatalf("%s: on %v changes %d", name, on[i].Peek(), *changes)
		}
	}
	uitest.Cues(t, before, sound.Toggle, sound.Toggle, sound.Toggle, sound.Toggle)
	uitest.Settles(t, tt, "icon swaps")
	rejects(t, "choice: LockToggle needs a label and state", func() { LockToggle("x", nil) })
	func() {
		defer func() {
			if recover() == nil {
				t.Error("unknown icon did not panic")
			}
		}()
		ui.Render(func() { IconToggle("x", "nope-nope", "star", on[0]) }, 50, 50, 1)
	}()
}

func TestDayToggles(t *testing.T) {
	days := ui.NewSignal([7]bool{})
	changes, changed := count()
	tt := uitest.Open(t, func() { DayToggles("Repeat", days, DayTogglesOptions{}).OnChange(changed) }, 400, 80)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Monday")
	uitest.Click(t, tt, "Friday")
	if days.Peek() != [7]bool{1: true, 5: true} || *changes != 2 {
		t.Fatalf("days %v changes %d", days.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Toggle, sound.Toggle)
	uitest.Settles(t, tt, "DayToggles fill")
	rejects(t, "choice: DayToggles needs a label and days", func() { DayToggles("x", nil, DayTogglesOptions{}) })
}

func TestTriCheck(t *testing.T) {
	state := ui.NewSignal(TriMixed)
	changes, changed := count()
	tt := uitest.Open(t, func() { TriCheck("All files", state).OnChange(changed) }, 200, 80)
	before := uitest.Baseline()
	uitest.Click(t, tt, "All files")
	if state.Peek() != TriOn {
		t.Fatalf("mixed click gave %v, want on", state.Peek())
	}
	uitest.Settles(t, tt, "TriCheck morph")
	uitest.Click(t, tt, "All files")
	if state.Peek() != TriOff || *changes != 2 {
		t.Fatalf("on click gave %v after %d changes, want off", state.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Toggle, sound.Toggle)
	const bad = "choice: TriCheck needs a label and a valid state"
	rejects(t, bad, func() { TriCheck("x", nil) })
	rejects(t, bad, func() { TriCheck("x", ui.NewSignal(TriMixed+1)) })
	later(t, bad, func() { TriCheck("x", state) }, func() { state.Set(TriMixed + 1) })
}

func TestLabeledSwitch(t *testing.T) {
	on := ui.NewSignal(false)
	changes, changed := count()
	tt := uitest.Open(t, func() { LabeledSwitch("Autosave", on, LabeledSwitchOptions{Off: "Nein"}).OnChange(changed) }, 300, 80)
	uitest.Find(t, tt, "Nein")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Autosave")
	if !on.Peek() || *changes != 1 {
		t.Fatalf("switch on %v changes %d", on.Peek(), *changes)
	}
	uitest.Settles(t, tt, "LabeledSwitch knob")
	uitest.Find(t, tt, "On")
	uitest.Cues(t, before, sound.Toggle)
	rejects(t, "choice: LabeledSwitch needs a label and state", func() { LabeledSwitch("x", nil, LabeledSwitchOptions{}) })
}
