package schedule

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestShifts(t *testing.T) {
	shifts := []Shift{{ID: "a", Name: "Ana Lima", Day: "Mon", Start: "09:00", End: "17:00"}}
	tt := open(t, func() { Shifts(shifts, ShiftsOptions{}) }, 500, 220)
	settles(t, tt)
	texts(t, tt, "Ana Lima", "Mon", "09:00–17:00")
}

func TestTimeOff(t *testing.T) {
	requests := lists(TimeOffRequest{ID: "a", Name: "Ana Lima", Range: "Nov 1–3", Status: Approved})
	tt := open(t, func() { TimeOff(requests, TimeOffOptions{}) }, 500, 220)
	settles(t, tt)
	texts(t, tt, "Approved", "0 pending")
	requests.Set([]TimeOffRequest{{ID: "a", Name: "Ana Lima", Range: "Nov 1–3"}})
	tt.Frame()
	texts(t, tt, "Pending", "1 pending")
	hides(t, tt, "Approved")
}

func TestTimesheet(t *testing.T) {
	hours := lists[float64](1, 1, 1, 1, 1, 1, 2)
	tt := open(t, func() { Timesheet(hours, TimesheetOptions{}) }, 500, 320)
	settles(t, tt)
	texts(t, tt, "Total 8.0 h")
	hours.Set([]float64{1, 1, 1, 1, 1, 1, 12})
	tt.Frame()
	if !tt.Animating() {
		t.Error("new hours do not move the bars")
	}
	texts(t, tt, "Total 18.0 h", "12.0")
}

func TestNextEvent(t *testing.T) {
	event := testEvent()
	event.Start, event.End = epoch.Add(time.Hour), epoch.Add(2*time.Hour)
	tt := open(t, func() { NextEvent(always(event), NextEventOptions{}) }, 500, 180)
	tt.Frame()
	texts(t, tt, "Design review", "Next event")
}

func TestQuickEvent(t *testing.T) {
	title, created, edits := ui.NewSignal(""), ui.NewSignal(false), 0
	tt := open(t, func() { counted(&edits, QuickEvent(title, created, QuickEventOptions{})) }, 500, 180)
	settles(t, tt)
	uitest.Click(t, tt, "Event title")
	tt.Type("Lunch")
	edits = 0
	clicked(t, tt, "Create", sound.Pop)
	if title.Peek() != "Lunch" || !created.Peek() || edits != 1 {
		t.Errorf("title %q created %v, %d edits", title.Peek(), created.Peek(), edits)
	}
	created.Set(false)
	tt.Frame()
	texts(t, tt, "Press Enter")
}

// TestQuickEventKeepsFocus clears the title as Create runs.
func TestQuickEventKeepsFocus(t *testing.T) {
	title, created := ui.NewSignal("Lunch"), ui.NewSignal(false)
	tt := open(t, func() {
		QuickEvent(title, created, QuickEventOptions{}).OnChange(func() {
			if created.Peek() {
				title.Set("")
			}
		})
	}, 500, 180)
	settles(t, tt)
	if err := tt.Focus("Create"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Type("Tea")
	holds(t, "typed after Create", title, "Tea")
}

func TestConflicts(t *testing.T) {
	a, b := testEvent(), testEvent()
	b.ID, b.Title = "e2", "Overlap"
	tt := open(t, func() { Conflicts([]Event{a, b}, ConflictsOptions{}) }, 500, 300)
	settles(t, tt)
	texts(t, tt, "1 conflict")
	hides(t, tt, "1 conflicts")
}

func TestYearView(t *testing.T) {
	tt := open(t, func() { YearView(2026, YearViewOptions{}) }, 600, 500)
	settles(t, tt)
	texts(t, tt, "January", "December")
}

func TestItinerary(t *testing.T) {
	days := []TripDay{{ID: "1", Label: "Day 1", Stops: []Stop{{ID: "a", Time: "09:00", Title: "Station", Icon: "train-front"}, {ID: "b", Time: "11:00", Title: "Museum", Icon: "landmark"}}}}
	tt := open(t, func() { Itinerary(days) }, 500, 300)
	settles(t, tt)
	texts(t, tt, "Day 1", "Museum")
}

func TestClasses(t *testing.T) {
	classes := []ClassSession{{ID: "m", Name: "Math", Day: "Mon", Start: "09:00", End: "10:00", Room: "A1"}}
	tt := open(t, func() { Classes(classes, ClassesOptions{}) }, 500, 180)
	settles(t, tt)
	texts(t, tt, "Math", "A1")
}

func TestWaitlist(t *testing.T) {
	position := ui.NewSignal(3)
	tt := open(t, func() { Waitlist(func() float64 { return float64(position.Get()) }, WaitlistOptions{}) }, 500, 240)
	settles(t, tt)
	texts(t, tt, "#3", "2 ahead of you")
	position.Set(1)
	tt.Frame()
	texts(t, tt, "#1", "You're next")
	uitest.Panics(t, "schedule: Waitlist position 0 of 0 is invalid", func() { position.Set(0) })
	position.Set(1)
}

func TestSlotCalendar(t *testing.T) {
	days := []SlotDay{{ID: "f", Date: "Fri 23", Available: 3}}
	tt := open(t, func() { SlotCalendar(days, ui.NewSignal(""), SlotCalendarOptions{}) }, 500, 180)
	settles(t, tt)
	texts(t, tt, "Fri 23", "3 left")
}

func TestDragCreate(t *testing.T) {
	start, end, created, edits := ui.NewSignal(at(23, 13, 0)), ui.NewSignal(at(23, 13, 0)), ui.NewSignal(false), 0
	tt := open(t, func() { counted(&edits, DragCreate(start, end, created, DragCreateOptions{})) }, 500, 250)
	settles(t, tt)
	before := uitest.Baseline()
	drag(t, tt, "Drag to create", 10, 48)
	if !created.Peek() || edits != 1 {
		t.Errorf("created %v after %d edits", created.Peek(), edits)
	}
	uitest.Cues(t, before, sound.Pop)
	end.Set(at(23, 15, 0))
	settles(t, tt)
	texts(t, tt, "13:00–15:00")
}

func TestZoneCompare(t *testing.T) {
	zones, hour := []Zone{{ID: "u", Name: "UTC"}, {ID: "t", Name: "Tokyo", Offset: 9}}, ui.NewSignal(10.0)
	tt := open(t, func() { ZoneCompare(hour, zones, ZoneCompareOptions{}) }, 500, 260)
	settles(t, tt)
	texts(t, tt, "10:00", "19:00")
	hour.Set(11)
	tt.Frame()
	texts(t, tt, "11:00", "20:00")
}

func TestFocusTime(t *testing.T) {
	tt := open(t, func() { FocusTime([]FocusBlock{{Start: 0.25, End: 0.75}}, FocusTimeOptions{}) }, 500, 180)
	settles(t, tt)
}

func TestScheduleSend(t *testing.T) {
	choice, options, edits := ui.NewSignal(time.Time{}), []time.Time{at(24, 9, 0), at(24, 13, 0)}, 0
	tt := open(t, func() { counted(&edits, ScheduleSend(choice, options, ScheduleSendOptions{})) }, 500, 220)
	settles(t, tt)
	clicked(t, tt, "Oct 24 09:00", sound.Select)
	if !choice.Peek().Equal(options[0]) {
		t.Errorf("choice %v", choice.Peek())
	}
	choice.Set(options[1])
	tt.Frame()
	if !tt.Checked("Oct 24 13:00") || tt.Checked("Oct 24 09:00") || edits != 1 {
		t.Errorf("a choice set from outside does not show; %d edits", edits)
	}
}
