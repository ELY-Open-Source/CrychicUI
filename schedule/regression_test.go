package schedule

import (
	"strings"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestWeekViewColumns(t *testing.T) {
	tt := open(t, func() { WeekView(testDays(), []Event{testEvent()}, ui.NewSignal(""), WeekViewOptions{}) }, 700, 600)
	settles(t, tt)
	if r := uitest.Find(t, tt, "Design review"); r.X < 300 {
		t.Errorf("event fills row instead of Friday column: %v", r)
	}
}

func TestWeekViewTimezone(t *testing.T) {
	event := testEvent()
	event.Start, event.End = at(24, 2, 0), at(24, 3, 0)
	tt := open(t, func() { WeekView(daysIn(newYork(t)), []Event{event}, ui.NewSignal(""), WeekViewOptions{}) }, 700, 600)
	settles(t, tt)
	if r := uitest.Find(t, tt, "Design review"); r.X < 300 || r.X > 450 {
		t.Errorf("event is not in New York Friday: %v", r)
	}
}

func TestEventBlockReset(t *testing.T) {
	event := ui.NewSignal(testEvent())
	tt := open(t, func() { EventBlock(event) }, 500, 300)
	settles(t, tt)
	for range 2 {
		drag(t, tt, "Design review", 20, 30)
	}
	if event.Peek().Start.Hour() != 10 {
		t.Errorf("separate drags accumulated to %v", event.Peek().Start)
	}
}

func TestDragCreateInterval(t *testing.T) {
	start, end, created := ui.NewSignal(at(23, 13, 0)), ui.NewSignal(at(23, 13, 0)), ui.NewSignal(false)
	tt := open(t, func() { DragCreate(start, end, created, DragCreateOptions{}) }, 500, 250)
	settles(t, tt)
	before := uitest.Baseline()
	drag(t, tt, "Drag to create", 10, 48)
	if got := end.Peek().Sub(start.Peek()); !created.Peek() || got != time.Hour {
		t.Errorf("created %v interval %v", created.Peek(), got)
	}
	uitest.Cues(t, before, sound.Pop)
}

func TestDragMotion(t *testing.T) {
	tt := open(t, func() { EventBlock(ui.NewSignal(testEvent())) }, 500, 300)
	settles(t, tt)
	r := uitest.Find(t, tt, "Design review")
	p := r.Center()
	tt.Press(p, 0)
	p.Y += 20
	tt.MoveTo(p)
	if !tt.Animating() {
		t.Error("drag has no visual motion")
	}
	tt.Advance(time.Second)
	if y := uitest.Find(t, tt, "Design review").Center().Y; y < p.Y-1 || y > p.Y+1 {
		t.Errorf("the block is at %v, the pointer at %v", y, p.Y)
	}
	tt.Release(p)
	settles(t, tt)
	if got := uitest.Find(t, tt, "Design review"); got != r {
		t.Errorf("the block rests at %v, want %v", got, r)
	}
}

func TestBookingInvalidSlot(t *testing.T) {
	confirmed := ui.NewSignal(false)
	tt := open(t, func() {
		Booking(testDays(), []string{"11:00"}, ui.NewSignal(testDays()[0]), ui.NewSignal("10:00"), confirmed, BookingOptions{})
	}, 600, 350)
	settles(t, tt)
	clicked(t, tt, "Book")
	holds(t, "unavailable slot confirmed", confirmed, false)
}

func TestResourceRowsAxis(t *testing.T) {
	event := testEvent()
	event.Start, event.End = at(23, 9, 0), at(23, 10, 0)
	resources := lists(Resource{ID: "a", Name: "Room A", Events: []Event{event}})
	tt := open(t, func() { ResourceRows(resources, ResourceRowsOptions{}) }, 700, 220)
	settles(t, tt)
	early := uitest.Find(t, tt, "Design review")
	event.Start, event.End = at(23, 15, 0), at(23, 16, 0)
	resources.Set([]Resource{{ID: "a", Name: "Room A", Events: []Event{event}}})
	tt.Frame()
	if late := uitest.Find(t, tt, "Design review"); late.X <= early.X {
		t.Errorf("event did not move on time axis: early %v late %v", early.X, late.X)
	}
}

func TestConflictsFlagged(t *testing.T) {
	a, b, other := testEvent(), testEvent(), testEvent()
	b.ID, b.Title = "e2", "Overlap"
	other.ID, other.Title = "e3", "Later"
	other.Start, other.End = at(23, 12, 0), at(23, 13, 0)
	tt := open(t, func() { Conflicts([]Event{a, b, other}, ConflictsOptions{}) }, 500, 400)
	settles(t, tt)
	texts(t, tt, "Overlaps Overlap", "Overlaps Design review")
	n := 0
	for _, s := range tt.Texts() {
		if strings.HasPrefix(s, "Overlaps ") {
			n++
		}
	}
	if n != 2 {
		t.Errorf("%d events flagged, want 2", n)
	}
}

func TestYearViewWeekdays(t *testing.T) {
	year := ui.NewSignal(2025.0)
	tt := open(t, func() { YearView(year, YearViewOptions{}) }, 600, 500)
	settles(t, tt)
	first := uitest.Find(t, tt, "1")
	year.Set(2026)
	tt.Frame()
	if second := uitest.Find(t, tt, "1"); first.X == second.X {
		t.Errorf("weekday offsets match: %v %v", first.X, second.X)
	}
}

func TestFocusTimeValidation(t *testing.T) {
	uitest.Panics(t, "schedule: FocusTime block 0 is invalid", func() {
		ui.NewTester(func() { FocusTime([]FocusBlock{{Start: -1, End: 2}}, FocusTimeOptions{}) }, 500, 100)
	})
}

func TestTimesheetOverflow(t *testing.T) {
	uitest.Panics(t, "schedule: Timesheet total overflow", func() {
		ui.Render(func() { Timesheet([]float64{1e308, 1e308, 1, 1, 1, 1, 1}, TimesheetOptions{}) }, 500, 200, 1)
	})
}

func TestCalendarListDuplicate(t *testing.T) {
	calendars := []Calendar{{ID: "a", Name: "Work"}, {ID: "b", Name: "Work", Tint: 1}}
	panics(t, `repeated calendar "Work"`, func() { CalendarList(calendars, lists("a"), CalendarListOptions{}) })
}
