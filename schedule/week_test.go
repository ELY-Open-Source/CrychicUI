package schedule

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestLanesSplitOverlaps(t *testing.T) {
	got := lanes([]Event{ev("b", at(23, 10, 30), at(23, 11, 30)), ev("a", at(23, 10, 0), at(23, 11, 0)), ev("c", at(23, 11, 0), at(23, 12, 0))}, at(23, 0, 0), 0)
	ids := [][]string{}
	for _, lane := range got {
		var row []string
		for _, e := range lane {
			row = append(row, e.ID)
		}
		ids = append(ids, row)
	}
	if fmt.Sprint(ids) != "[[a c] [b]]" {
		t.Errorf("lanes %v, want [[a c] [b]]", ids)
	}
}

func TestWeekViewOverlapsSideBySide(t *testing.T) {
	selected := ui.NewSignal("")
	events := []Event{ev("Design", at(23, 10, 0), at(23, 11, 0)), ev("Roadmap", at(23, 10, 30), at(23, 11, 30))}
	tt := open(t, func() { WeekView(testDays(), events, selected, WeekViewOptions{}) }, 700, 600)
	settles(t, tt)
	a, b := uitest.Find(t, tt, "Design"), uitest.Find(t, tt, "Roadmap")
	if a.W == 0 || b.X < a.X+a.W-1 {
		t.Errorf("overlapping events cover each other: %v %v", a, b)
	}
	clicked(t, tt, "Roadmap", sound.Select)
	holds(t, "selected", selected, "Roadmap")
}

func TestWeekViewSplitsMidnight(t *testing.T) {
	events := []Event{ev("Night deploy", at(22, 23, 0), at(23, 1, 0))}
	tt := open(t, func() { WeekView(testDays(), events, ui.NewSignal(""), WeekViewOptions{}) }, 700, 600)
	settles(t, tt)
	n := 0
	for _, s := range tt.Texts() {
		if s == "23:00–01:00" {
			n++
		}
	}
	if n != 2 {
		t.Errorf("a midnight event shows %d times, want 2", n)
	}
}

func TestWeekViewOpensAtEarlyEvent(t *testing.T) {
	events := []Event{ev("Gym", at(20, 6, 0), at(20, 7, 0))}
	tt := open(t, func() { WeekView(testDays(), events, ui.NewSignal(""), WeekViewOptions{}) }, 700, 600)
	settles(t, tt)
	head, gym := uitest.Find(t, tt, "Tue 20"), uitest.Find(t, tt, "Gym")
	if gym.H < 30 || gym.Y < head.Y+head.H {
		t.Errorf("06:00 event at %v is out of view below header %v", gym, head)
	}
}

func TestEventChecks(t *testing.T) {
	panics(t, `duplicate event "a"`, func() {
		WeekView(testDays(), []Event{ev("a", at(23, 9, 0), at(23, 10, 0)), ev("a", at(23, 11, 0), at(23, 12, 0))}, ui.NewSignal(""), WeekViewOptions{})
	})
	bad := ev("a", at(23, 9, 0), at(23, 10, 0))
	bad.Tint = 4
	panics(t, `invalid event "a"`, func() { EventCard(always(bad), EventCardOptions{}) })
}

func TestMonthViewMore(t *testing.T) {
	var events []Event
	for i := range 4 {
		events = append(events, ev(fmt.Sprint("Event ", i), at(23, 9+i, 0), at(23, 10+i, 0)))
	}
	list := lists(events...)
	tt := open(t, func() { MonthView(always(at(1, 0, 0)), list, ui.NewSignal(""), MonthViewOptions{}) }, 700, 700)
	settles(t, tt)
	texts(t, tt, "+2 more")
	hides(t, tt, "Event 2")
	list.Set(events[:3])
	tt.Frame()
	texts(t, tt, "Event 2")
	hides(t, tt, "more")
}

func TestDayViewCount(t *testing.T) {
	events := []Event{testEvent(), ev("Other day", at(24, 9, 0), at(24, 10, 0))}
	tt := open(t, func() { DayView(always(at(23, 0, 0)), events, DayViewOptions{Now: always(at(23, 9, 0))}) }, 600, 600)
	tt.Advance(time.Second)
	if !slices.Contains(tt.Texts(), "1 event") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestBookingRebookClears(t *testing.T) {
	day, slot, confirmed := ui.NewSignal(time.Time{}), ui.NewSignal(""), ui.NewSignal(false)
	tt := open(t, func() { Booking(testDays(), []string{"10:00", "11:00"}, day, slot, confirmed, BookingOptions{}) }, 600, 400)
	settles(t, tt)
	uitest.Click(t, tt, "Fri 23")
	uitest.Click(t, tt, "10:00")
	uitest.Click(t, tt, "Book")
	tt.Advance(time.Second)
	texts(t, tt, "Booked for Fri 23 at 10:00")
	clicked(t, tt, "Book")
	uitest.Click(t, tt, "11:00")
	tt.Advance(time.Second)
	holds(t, "a new slot kept the old confirmation", confirmed, false)
	hides(t, tt, "Booked for")
	panics(t, `slot "10:00"`, func() { Booking(testDays(), []string{"10:00", "10:00"}, day, slot, confirmed, BookingOptions{}) })
}

func TestAvailabilityGrid(t *testing.T) {
	cells := []AvailabilityCell{{"m9", true}, {"m10", false}, {"t9", true}, {"t10", true}, {"w9", true}, {"w10", true}}
	selected := lists[string]()
	o := AvailabilityOptions{Days: always([]string{"Mon", "Tue", "Wed"}), Hours: always([]string{"09:00", "10:00"})}
	tt := open(t, func() { Availability(cells, selected, o) }, 500, 300)
	settles(t, tt)
	head, cell := uitest.Find(t, tt, "Tue 09:00"), uitest.Find(t, tt, "Tue 10:00")
	if head.X != cell.X || cell.Y <= head.Y {
		t.Errorf("Tue 10:00 at %v is not under Tue 09:00 at %v", cell, head)
	}
	hour := uitest.Find(t, tt, "10:00")
	if y := hour.Center().Y - cell.Center().Y; y < -2 || y > 2 {
		t.Errorf("the 10:00 heading at %v is not beside its row at %v", hour, cell)
	}
	clicked(t, tt, "Tue 10:00", sound.Toggle)
	clicked(t, tt, "Mon 10:00")
	if !slices.Equal(selected.Peek(), []string{"t10"}) {
		t.Errorf("selected %v", selected.Peek())
	}
	panics(t, "6 cells for 3 days", func() {
		Availability(cells, selected, AvailabilityOptions{Days: always([]string{"a", "b", "c"}), Hours: always([]string{"x"})})
	})
}

func TestUpcomingEmptyAndDays(t *testing.T) {
	list := lists[Event]()
	tt := open(t, func() { Upcoming(list, UpcomingOptions{}) }, 500, 400)
	settles(t, tt)
	texts(t, tt, "Nothing scheduled")
	list.Set([]Event{ev("Late", at(24, 9, 0), at(24, 10, 0)), ev("Early", at(23, 9, 0), at(23, 10, 0))})
	tt.Frame()
	settles(t, tt)
	hides(t, tt, "Nothing scheduled")
	all := strings.Join(tt.Texts(), "|")
	if !strings.Contains(all, "Friday, Oct 23|09:00|10:00|Early") || strings.Index(all, "Early") > strings.Index(all, "Late") {
		t.Errorf("texts %q", all)
	}
}

func TestNextEventCountdown(t *testing.T) {
	event := ui.NewSignal(ev("Launch", epoch.Add(26*time.Hour+5*time.Minute), epoch.Add(27*time.Hour+5*time.Minute)))
	tt := open(t, func() { NextEvent(event.Get, NextEventOptions{}) }, 500, 300)
	texts(t, tt, "in 1d 02:05:00")
	tt.Advance(10 * time.Second)
	texts(t, tt, "in 1d 02:04:50")
	event.Set(ev("Launch", time.Date(2500, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2500, 1, 1, 1, 0, 0, 0, time.UTC)))
	tt.Frame()
	days := (event.Peek().Start.Unix() - tt.Now().Unix()) / 86400
	texts(t, tt, fmt.Sprintf("in %dd ", days))
	event.Set(ev("Launch", tt.Now().Add(-time.Minute), tt.Now().Add(time.Hour)))
	tt.Frame()
	texts(t, tt, "Happening now")
	settles(t, tt)
	if n := tt.Timers(); n != 0 {
		t.Errorf("%d timers after the start", n)
	}
	// It counts again for a later event.
	event.Set(ev("Launch", tt.Now().Add(3*time.Second), tt.Now().Add(time.Hour)))
	tt.Frame()
	texts(t, tt, "in 00:00:03")
	tt.Advance(4 * time.Second)
	texts(t, tt, "Happening now")
}

func TestQuickEventAdded(t *testing.T) {
	created := ui.NewSignal(false)
	tt := open(t, func() { QuickEvent(ui.NewSignal(""), created, QuickEventOptions{}) }, 500, 220)
	settles(t, tt)
	uitest.Click(t, tt, "Event title")
	tt.Type("Dentist")
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)
	holds(t, "created", created, true)
	texts(t, tt, "Added to calendar")
	tt.Type("!")
	tt.Advance(time.Second)
	holds(t, "typing kept the added note", created, false)
	texts(t, tt, "Press Enter")
}

func TestConflictsClear(t *testing.T) {
	events := []Event{ev("a", at(23, 9, 0), at(23, 10, 0)), ev("b", at(23, 10, 0), at(23, 11, 0))}
	tt := open(t, func() { Conflicts(events, ConflictsOptions{}) }, 500, 400)
	settles(t, tt)
	texts(t, tt, "No conflicts")
	hides(t, tt, "Overlaps")
}

func TestWaitlistNext(t *testing.T) {
	tt := open(t, func() { Waitlist(1, WaitlistOptions{Total: always(5)}) }, 500, 300)
	settles(t, tt)
	texts(t, tt, "You're next", "of 5")
	panics(t, "position 6 of 5", func() { Waitlist(6, WaitlistOptions{Total: always(5)}) })
}

func TestSlotCalendarFullStaysShut(t *testing.T) {
	days := []SlotDay{{ID: "m", Date: "Mon 19"}, {ID: "t", Date: "Tue 20", Available: 1}}
	picked, edits := ui.NewSignal(""), 0
	tt := open(t, func() { counted(&edits, SlotCalendar(days, picked, SlotCalendarOptions{})) }, 500, 200)
	settles(t, tt)
	clicked(t, tt, "Mon 19")
	holds(t, "a full day", picked, "")
	clicked(t, tt, "Tue 20", sound.Select)
	holds(t, "picked", picked, "t")
	texts(t, tt, "1 left", "Full")
	picked.Set("")
	tt.Frame()
	if tt.Checked("Tue 20") || edits != 1 {
		t.Errorf("a cleared pick still shows, or %d edits", edits)
	}
}

func TestZoneCompareDayShift(t *testing.T) {
	zones := []Zone{{ID: "t", Name: "Tokyo", Offset: 9}, {ID: "h", Name: "Honolulu", Offset: -10}}
	tt := open(t, func() { ZoneCompare(20, zones, ZoneCompareOptions{}) }, 500, 300)
	settles(t, tt)
	texts(t, tt, "05:00", "+1 day", "10:00")
	hides(t, tt, "−1 day")
}

func TestFocusTimeTotal(t *testing.T) {
	blocks := []FocusBlock{{Start: 9.0 / 24, End: 11.0 / 24}, {Start: 13.5 / 24, End: 15.0 / 24}}
	tt := open(t, func() { FocusTime(blocks, FocusTimeOptions{}) }, 500, 200)
	settles(t, tt)
	texts(t, tt, "3h 30m of focus")
}

func TestListChecks(t *testing.T) {
	panics(t, `option "1h"`, func() { Reminder(ui.NewSignal(""), []string{"1h", "1h"}, ReminderOptions{}) })
	panics(t, `"Art" is on unknown day "Sat"`, func() {
		Classes([]ClassSession{{ID: "a", Name: "Art", Day: "Sat", Start: "9", End: "10", Room: "A"}}, ClassesOptions{})
	})
	panics(t, "window 9-9", func() { ResourceRows([]Resource{{ID: "a", Name: "Atlas"}}, ResourceRowsOptions{From: 9, To: 9}) })
	panics(t, "repeats", func() {
		ScheduleSend(ui.NewSignal(time.Time{}), []time.Time{at(24, 9, 0), at(24, 9, 0)}, ScheduleSendOptions{})
	})
	panics(t, `schedule: TimeOff "Time off" duplicate key a`, func() {
		TimeOff([]TimeOffRequest{{ID: "a", Name: "Ana", Range: "Nov 1"}, {ID: "a", Name: "Kai", Range: "Nov 2"}}, TimeOffOptions{})
	})
}
