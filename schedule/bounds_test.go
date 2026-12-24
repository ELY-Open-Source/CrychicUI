package schedule

import (
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

// swapUnderPress presses name, reorders the data, then releases there.
func swapUnderPress(t *testing.T, tt *ui.Tester, name string, reorder func()) {
	t.Helper()
	p := uitest.Find(t, tt, name).Center()
	tt.Press(p, 0)
	reorder()
	tt.Frame()
	tt.Release(p)
	tt.Frame()
}

// swapped is v with two places changed over.
func swapped[T any](v *ui.Signal[[]T], i, j int) {
	list := slices.Clone(v.Peek())
	list[i], list[j] = list[j], list[i]
	v.Set(list)
}

func TestPicksKeepIdentityAcrossReorder(t *testing.T) {
	days, day := lists(testDays()...), ui.NewSignal(time.Time{})
	tt := open(t, func() {
		Booking(days, []string{"10:00"}, day, ui.NewSignal(""), ui.NewSignal(false), BookingOptions{})
	}, 600, 400)
	settles(t, tt)
	swapUnderPress(t, tt, "Fri 23", func() { swapped(days, 4, 5) })
	if !day.Peek().IsZero() {
		t.Errorf("Booking picked day %v after a reorder", day.Peek())
	}

	calendars := lists(Calendar{ID: "w", Name: "Work"}, Calendar{ID: "p", Name: "Personal", Tint: 1})
	visible := lists("w", "p")
	tt = open(t, func() { CalendarList(calendars, visible, CalendarListOptions{}) }, 500, 300)
	settles(t, tt)
	swapUnderPress(t, tt, "Work", func() { swapped(calendars, 0, 1) })
	if len(visible.Peek()) != 2 {
		t.Errorf("CalendarList toggled a moved calendar: %v", visible.Peek())
	}

	slots := lists(SlotDay{ID: "m", Date: "Mon 19", Available: 2}, SlotDay{ID: "t", Date: "Tue 20", Available: 2})
	picked := ui.NewSignal("")
	tt = open(t, func() { SlotCalendar(slots, picked, SlotCalendarOptions{}) }, 500, 200)
	settles(t, tt)
	swapUnderPress(t, tt, "Mon 19", func() { swapped(slots, 0, 1) })
	holds(t, "SlotCalendar after a reorder", picked, "")

	cells, heads := lists(AvailabilityCell{"m", true}, AvailabilityCell{"t", true}), lists("Mon", "Tue")
	chosen := lists[string]()
	o := AvailabilityOptions{Days: heads.Get, Hours: always([]string{"09:00"})}
	tt = open(t, func() { Availability(cells, chosen, o) }, 500, 200)
	settles(t, tt)
	swapUnderPress(t, tt, "Mon 09:00", func() {
		swapped(heads, 0, 1)
		swapped(cells, 0, 1)
	})
	if len(chosen.Peek()) != 0 {
		t.Errorf("Availability picked a moved cell: %v", chosen.Peek())
	}
}

func TestDaylightSavingKeepsClockHours(t *testing.T) {
	ny := newYork(t)
	for _, date := range []time.Time{time.Date(2026, 3, 8, 0, 0, 0, 0, ny), time.Date(2026, 11, 1, 0, 0, 0, 0, ny)} {
		start := time.Date(date.Year(), date.Month(), date.Day(), 9, 0, 0, 0, ny)
		events := []Event{{ID: "e", Title: "Standup", Start: start, End: start.Add(time.Hour)}}
		tt := open(t, func() { DayView(always(date), events, DayViewOptions{Now: always(date.Add(-time.Hour))}) }, 600, 600)
		settles(t, tt)
		label := uitest.Find(t, tt, "09:00")
		block := uitest.Find(t, tt, "Standup")
		if block.Y < label.Y-2 || block.Y > label.Y+20 {
			t.Errorf("%v: 09:00 event at %v, label at %v", date.Format("Jan 2"), block, label)
		}
	}
}

func TestCaptionsUseCalendarZone(t *testing.T) {
	events := []Event{ev("Late call", at(24, 2, 0), at(24, 3, 0))}
	tt := open(t, func() { WeekView(daysIn(newYork(t)), events, ui.NewSignal(""), WeekViewOptions{}) }, 700, 600)
	settles(t, tt)
	texts(t, tt, "22:00–23:00")
	hides(t, tt, "02:00–03:00")
}

func TestShortEventsDoNotCover(t *testing.T) {
	events := []Event{ev("First", at(23, 9, 0), at(23, 9, 15)), ev("Second", at(23, 9, 15), at(23, 9, 30))}
	tt := open(t, func() { WeekView(testDays(), events, ui.NewSignal(""), WeekViewOptions{}) }, 700, 600)
	settles(t, tt)
	a, b := uitest.Find(t, tt, "First"), uitest.Find(t, tt, "Second")
	apart := b.X >= a.X+a.W-1 || a.X >= b.X+b.W-1 || b.Y >= a.Y+a.H-1
	if a.H == 0 || !apart {
		t.Errorf("short events cover each other: %v %v", a, b)
	}
}

func TestKeysNeverCollide(t *testing.T) {
	events := []Event{ev("a", at(23, 9, 0), at(23, 10, 0)), ev("day.a", at(24, 9, 0), at(24, 10, 0)),
		ev("2026-10-23", at(23, 11, 0), at(23, 12, 0)), ev("schedule.dayHead:a", at(23, 13, 0), at(23, 14, 0))}
	tt := open(t, func() { Upcoming(events, UpcomingOptions{}) }, 500, 400)
	settles(t, tt)
	for _, e := range events {
		texts(t, tt, e.Title)
	}
	options := []time.Time{time.Date(2000, 1, 1, 9, 0, 0, 0, time.UTC), time.Date(2584, 7, 21, 8, 34, 33, 709551616, time.UTC)}
	tt = open(t, func() { ScheduleSend(ui.NewSignal(time.Time{}), options, ScheduleSendOptions{}) }, 500, 300)
	settles(t, tt)
	texts(t, tt, "Jan 01 09:00", "Jul 21 08:34")
	// A day may be named as a shift's ID.
	shifts := []Shift{{ID: "Mon", Name: "Ana Lima", Day: "Mon", Start: "09:00", End: "17:00"}}
	tt = open(t, func() { Shifts(shifts, ShiftsOptions{}) }, 500, 300)
	settles(t, tt)
	texts(t, tt, "Mon", "Ana Lima")
}

func TestRepeatedHourEventsSplit(t *testing.T) {
	day := time.Date(2026, 11, 1, 0, 0, 0, 0, newYork(t))
	edt := time.Date(2026, 11, 1, 5, 15, 0, 0, time.UTC)
	est := time.Date(2026, 11, 1, 6, 15, 0, 0, time.UTC)
	events := []Event{ev("Early", edt, edt.Add(30*time.Minute)), ev("Late", est, est.Add(30*time.Minute))}
	tt := open(t, func() { DayView(always(day), events, DayViewOptions{Now: always(day.AddDate(0, 0, -1))}) }, 600, 600)
	settles(t, tt)
	a, b := uitest.Find(t, tt, "Early"), uitest.Find(t, tt, "Late")
	if a.H == 0 || a == b || !(b.X >= a.X+a.W-1 || a.X >= b.X+b.W-1) {
		t.Errorf("events in the repeated hour cover each other: %v %v", a, b)
	}
}

func TestAvailabilityAmbiguousHeadings(t *testing.T) {
	cells := []AvailabilityCell{{ID: "1"}, {ID: "2"}, {ID: "3"}, {ID: "4"}}
	o := AvailabilityOptions{Days: always([]string{"Mon AM", "Mon"}), Hours: always([]string{"09:00", "AM 09:00"})}
	tt := open(t, func() { Availability(cells, lists[string](), o) }, 500, 300)
	settles(t, tt)
}

func TestUpcomingMixedZones(t *testing.T) {
	late := time.Date(2026, 10, 23, 23, 0, 0, 0, newYork(t))
	events := []Event{ev("a", at(23, 9, 0), at(23, 10, 0)), ev("b", late, late.Add(time.Hour))}
	tt := open(t, func() { Upcoming(events, UpcomingOptions{}) }, 500, 400)
	settles(t, tt)
	texts(t, tt, "Saturday, Oct 24", "03:00")
}
