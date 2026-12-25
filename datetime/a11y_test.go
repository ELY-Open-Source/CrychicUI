package datetime

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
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

func TestCalendarDaysSitInCells(t *testing.T) {
	date := ui.NewSignal(time.Date(2026, 3, 12, 0, 0, 0, 0, time.UTC))
	tt := uitest.Open(t, uitest.Padded(func() { MonthCalendar(date, MonthCalendarOptions{}) }), 500, 500)
	tt.Advance(2 * time.Second)
	cells := 0
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleCell {
			cells++
		}
	}
	if cells != 42 {
		t.Errorf("%d cells, want 42", cells)
	}
	clean(t, tt)
}

func TestDateRangePickerTakesAndReturnsFocus(t *testing.T) {
	from := ui.NewSignal(time.Date(2026, 3, 12, 0, 0, 0, 0, time.UTC))
	to := ui.NewSignal(time.Date(2026, 3, 16, 0, 0, 0, 0, time.UTC))
	changes := 0
	tt := uitest.Open(t, uitest.Padded(func() {
		DateRangePicker("Trip", from, to, DateRangePickerOptions{}).OnChange(func() { changes++ })
	}), 500, 500)
	tt.Advance(2 * time.Second)
	tabTo(t, tt, "Trip")
	press(tt, 0, ui.KeyEnter)
	if !tt.Focused("March 2026") {
		t.Fatal("the focus did not move to the calendar")
	}
	press(tt, 0, ui.KeyRight)
	press(tt, 0, ui.KeyEnter)
	if from.Peek().Day() != 13 || changes != 1 {
		t.Errorf("from %v, %d changes", from.Peek(), changes)
	}
	press(tt, 0, ui.KeyEscape)
	if !tt.Focused("Trip") {
		t.Error("the focus is not back on the field")
	}
	clean(t, tt)
}
