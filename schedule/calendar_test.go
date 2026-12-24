package schedule

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestWeekView(t *testing.T) {
	selected, edits := ui.NewSignal(""), 0
	tt := open(t, func() {
		counted(&edits, WeekView(testDays(), []Event{testEvent()}, selected, WeekViewOptions{}))
	}, 700, 600)
	settles(t, tt)
	clicked(t, tt, "Design review", sound.Select)
	clicked(t, tt, "Design review")
	holds(t, "selected", selected, "e1")
	if edits != 1 {
		t.Errorf("%d edits, want 1", edits)
	}
	selected.Set("")
	tt.Frame()
	if tt.Checked("Design review") || edits != 1 {
		t.Error("a cleared selection still shows, or counts as an edit")
	}
}

func TestDayView(t *testing.T) {
	tt := open(t, func() { DayView(always(testDays()[4]), []Event{testEvent()}, DayViewOptions{}) }, 600, 500)
	settles(t, tt)
	texts(t, tt, "Design review")
}

func TestMonthView(t *testing.T) {
	selected, month, edits := ui.NewSignal(""), ui.NewSignal(at(1, 0, 0)), 0
	tt := open(t, func() {
		counted(&edits, MonthView(month.Get, []Event{testEvent()}, selected, MonthViewOptions{}))
	}, 700, 700)
	settles(t, tt)
	clicked(t, tt, "Design review", sound.Select)
	holds(t, "selected", selected, "e1")
	selected.Set("")
	tt.Frame()
	if edits != 1 || tt.Checked("Design review") {
		t.Errorf("%d edits, checked %v", edits, tt.Checked("Design review"))
	}
	month.Set(time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC))
	tt.Frame()
	texts(t, tt, "January 2027")
	hides(t, tt, "Design review")
}

func TestEventCard(t *testing.T) {
	event := ui.NewSignal(testEvent())
	tt := open(t, func() { EventCard(event.Get, EventCardOptions{}) }, 500, 180)
	settles(t, tt)
	texts(t, tt, "Design review", "Room A")
	event.Set(ev("Retro", at(24, 9, 0), at(24, 10, 0)))
	tt.Frame()
	texts(t, tt, "Retro", "Sat, Oct 24 · 09:00–10:00")
	hides(t, tt, "Room A")
}

func TestEventBlock(t *testing.T) {
	event, edits := ui.NewSignal(testEvent()), 0
	tt := open(t, func() { counted(&edits, EventBlock(event)) }, 500, 250)
	settles(t, tt)
	before := uitest.Baseline()
	drag(t, tt, "Design review", 20, 48)
	if event.Peek().Start.Hour() != 11 || edits != 1 {
		t.Errorf("start %v after %d edits", event.Peek().Start, edits)
	}
	uitest.Cues(t, before, sound.Drop)
	settles(t, tt)
	event.Set(ev("Retro", at(24, 9, 0), at(24, 11, 0)))
	tt.Frame()
	texts(t, tt, "Retro", "09:00–11:00")
	if h := uitest.Find(t, tt, "Retro").H; h != 96 || edits != 1 {
		t.Errorf("two hours are %v high after %d edits", h, edits)
	}
}

func TestNowLine(t *testing.T) {
	tt := open(t, func() { NowLine(always(at(23, 10, 5))) }, 500, 120)
	settles(t, tt)
	texts(t, tt, "10:05:00")
	tt = open(t, func() { NowLine(ui.Current().Now) }, 500, 120)
	was := tt.Now().Local().Format("15:04:05")
	texts(t, tt, was)
	tt.Advance(3 * time.Second)
	hides(t, tt, was)
	texts(t, tt, tt.Now().Local().Format("15:04:05"))
}

func TestBooking(t *testing.T) {
	day, slot, confirmed, edits := ui.NewSignal(time.Time{}), ui.NewSignal(""), ui.NewSignal(false), 0
	tt := open(t, func() {
		counted(&edits, Booking(testDays(), []string{"10:00", "11:00"}, day, slot, confirmed, BookingOptions{}))
	}, 600, 350)
	settles(t, tt)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Fri 23")
	uitest.Click(t, tt, "10:00")
	uitest.Click(t, tt, "Book")
	if !day.Peek().Equal(testDays()[4]) || slot.Peek() != "10:00" || !confirmed.Peek() || edits != 3 {
		t.Errorf("day %v slot %q confirmed %v, %d edits", day.Peek(), slot.Peek(), confirmed.Peek(), edits)
	}
	uitest.Cues(t, before, sound.Select, sound.Select, sound.Success)
	day.Set(testDays()[0])
	tt.Frame()
	if !tt.Checked("Mon 19") || tt.Checked("Fri 23") || edits != 3 {
		t.Error("a day set from outside does not show, or counts as an edit")
	}
}

func TestAvailability(t *testing.T) {
	selected, edits := lists[string](), 0
	tt := open(t, func() {
		counted(&edits, Availability([]AvailabilityCell{{"a", true}, {"b", false}}, selected, AvailabilityOptions{}))
	}, 500, 180)
	settles(t, tt)
	clicked(t, tt, "Free", sound.Toggle)
	if got := selected.Peek(); len(got) != 1 || got[0] != "a" || edits != 1 {
		t.Errorf("selected %v after %d edits", got, edits)
	}
	selected.Set(nil)
	tt.Frame()
	if tt.Checked("Free") || edits != 1 {
		t.Error("a cleared selection still shows, or counts as an edit")
	}
}

func TestMeetingCard(t *testing.T) {
	joined, edits := ui.NewSignal(false), 0
	people := []display.AvatarGroupItem{{ID: "a", Name: "Ana"}, {ID: "k", Name: "Kai"}}
	tt := open(t, func() {
		counted(&edits, MeetingCard("Review", always(at(23, 10, 0)), people, joined, MeetingCardOptions{}))
	}, 500, 250)
	settles(t, tt)
	clicked(t, tt, "Join", sound.Tap)
	if !joined.Peek() || edits != 1 {
		t.Errorf("joined %v after %d edits", joined.Peek(), edits)
	}
	texts(t, tt, "Joined", "2 people")
	clicked(t, tt, "Join")
	joined.Set(false)
	tt.Frame()
	hides(t, tt, "Joined")
	panics(t, `MeetingCard "Review" has invalid data`, func() { MeetingCard("Review", nil, people, joined, MeetingCardOptions{}) })
}

func TestAttendees(t *testing.T) {
	people := lists(Attendee{ID: "a", Name: "Ana Lima", Response: Yes}, Attendee{ID: "k", Name: "Kai Moreno", Response: Maybe})
	tt := open(t, func() { Attendees(people, AttendeesOptions{}) }, 500, 260)
	settles(t, tt)
	texts(t, tt, "Going", "Maybe", "1 going")
	people.Set([]Attendee{{ID: "a", Name: "Ana Lima", Response: Yes}, {ID: "k", Name: "Kai Moreno", Response: Yes}})
	tt.Frame()
	texts(t, tt, "2 going")
	hides(t, tt, "Maybe")
}

func TestRSVP(t *testing.T) {
	response, edits := ui.NewSignal(RSVPNone), 0
	tt := open(t, func() { counted(&edits, RSVP(response, RSVPOptions{})) }, 500, 180)
	settles(t, tt)
	clicked(t, tt, "Yes", sound.Select)
	clicked(t, tt, "Yes")
	holds(t, "response", response, Yes)
	response.Set(No)
	tt.Frame()
	if !tt.Checked("No") || tt.Checked("Yes") || edits != 1 {
		t.Errorf("No checked %v, Yes checked %v, %d edits", tt.Checked("No"), tt.Checked("Yes"), edits)
	}
	uitest.Panics(t, "schedule: RSVP needs a valid response", func() { response.Set(No + 1) })
	response.Set(No)
}

func TestReminder(t *testing.T) {
	choice, edits := ui.NewSignal(""), 0
	tt := open(t, func() { counted(&edits, Reminder(choice, []string{"10m", "1h"}, ReminderOptions{})) }, 500, 180)
	settles(t, tt)
	clicked(t, tt, "10m", sound.Select)
	holds(t, "choice", choice, "10m")
	choice.Set("1h")
	tt.Frame()
	if !tt.Checked("1h") || tt.Checked("10m") || edits != 1 {
		t.Errorf("a choice set from outside does not show; %d edits", edits)
	}
}

func TestUpcoming(t *testing.T) {
	tt := open(t, func() { Upcoming([]Event{testEvent()}, UpcomingOptions{}) }, 500, 220)
	settles(t, tt)
	texts(t, tt, "Design review")
}

func TestCalendarList(t *testing.T) {
	visible, edits := lists("w"), 0
	tt := open(t, func() {
		counted(&edits, CalendarList([]Calendar{{ID: "w", Name: "Work"}}, visible, CalendarListOptions{}))
	}, 500, 180)
	settles(t, tt)
	texts(t, tt, "1 of 1")
	clicked(t, tt, "Work", sound.Toggle)
	if len(visible.Peek()) != 0 || edits != 1 {
		t.Errorf("visible %v after %d edits", visible.Peek(), edits)
	}
	texts(t, tt, "0 of 1")
	visible.Set([]string{"w"})
	tt.Frame()
	if !tt.Checked("Work") || edits != 1 {
		t.Error("a calendar shown from outside is not checked")
	}
}

func TestResourceRows(t *testing.T) {
	resources := []Resource{{ID: "a", Name: "Room A", Events: []Event{testEvent()}}}
	tt := open(t, func() { ResourceRows(resources, ResourceRowsOptions{}) }, 500, 220)
	settles(t, tt)
	texts(t, tt, "Room A", "Design review")
}
