package schedule

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

func TestDragCreateRejectsInvalid(t *testing.T) {
	for _, delta := range []float32{-48, 24} {
		start, end, created := ui.NewSignal(at(23, 13, 0)), ui.NewSignal(at(23, 13, 0)), ui.NewSignal(false)
		tt := open(t, func() { DragCreate(start, end, created, DragCreateOptions{}) }, 500, 300)
		settles(t, tt)
		before := uitest.Baseline()
		drag(t, tt, "Drag to create", 20, delta)
		if created.Peek() {
			t.Errorf("delta %v created invalid interval", delta)
		}
		uitest.Cues(t, before)
	}
}

func TestDayViewIndependentLine(t *testing.T) {
	now := always(at(23, 10, 30))
	plain := open(t, func() { DayView(always(testDays()[4]), noEvents(), DayViewOptions{Now: now}) }, 600, 500)
	plain.Advance(time.Second)
	withEvent := open(t, func() { DayView(always(testDays()[4]), []Event{testEvent()}, DayViewOptions{Now: now}) }, 600, 500)
	withEvent.Advance(time.Second)
	if dangerY(plain) != dangerY(withEvent) {
		t.Errorf("event moved now line: plain %d event %d", dangerY(plain), dangerY(withEvent))
	}
}

func TestDayViewTimezone(t *testing.T) {
	day := time.Date(2026, 10, 23, 0, 0, 0, 0, newYork(t))
	tt := open(t, func() { DayView(always(day), noEvents(), DayViewOptions{Now: always(at(24, 2, 30))}) }, 600, 600)
	tt.Advance(time.Second)
	r := uitest.Find(t, tt, "22:00")
	if y := float32(dangerY(tt)); y < r.Y || y > r.Y+40 {
		t.Errorf("now line at %v is not in the 22:00 row %v", y, r)
	}
}

func TestWeekViewHeaderAlignment(t *testing.T) {
	tt := open(t, func() { WeekView(testDays(), []Event{testEvent()}, ui.NewSignal(""), WeekViewOptions{}) }, 700, 600)
	settles(t, tt)
	header, event := uitest.Find(t, tt, "Fri 23"), uitest.Find(t, tt, "Design review")
	if event.X-header.X > 2 || header.X-event.X > 2 {
		t.Errorf("header and event columns differ: header %v event %v", header.X, event.X)
	}
}

// TestSpacing lays the hours out at half more spacing.
func TestSpacing(t *testing.T) {
	top := func(spacing float32) float32 {
		tt := open(t, func() {
			ui.Current().SetTheme(func() *ui.Theme {
				theme := *ui.LightTheme()
				theme.Spacing = spacing
				return &theme
			}())
			DayView(always(testDays()[4]), []Event{testEvent()}, DayViewOptions{Now: always(at(22, 9, 0))})
		}, 600, 600)
		settles(t, tt)
		return uitest.Find(t, tt, "11:00").Y - uitest.Find(t, tt, "10:00").Y
	}
	if a, b := top(4), top(6); a != 40 || b != 60 {
		t.Errorf("an hour is %v and %v high, want 40 and 60", a, b)
	}
	tt := open(t, func() {
		theme := *ui.LightTheme()
		theme.Spacing = 6
		ui.Current().SetTheme(&theme)
		EventBlock(ui.NewSignal(testEvent()))
	}, 600, 300)
	settles(t, tt)
	if h := uitest.Find(t, tt, "Design review").H; h != 72 {
		t.Errorf("an hour's block is %v high, want 72", h)
	}
}
