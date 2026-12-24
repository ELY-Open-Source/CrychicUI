package gallery

import (
	"strings"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

func TestScheduleDemosLog(t *testing.T) {
	press := func(name string) func(tt *ui.Tester) error {
		return func(tt *ui.Tester) error { return tt.Click(name) }
	}
	drag := func(name string) func(tt *ui.Tester) error {
		return func(tt *ui.Tester) error {
			r, _ := tt.Find(name)
			p := r.Center()
			tt.Press(p, 0)
			p.Y += 48
			tt.MoveTo(p)
			tt.Release(p)
			return nil
		}
	}
	acts := map[string]struct {
		do   func(tt *ui.Tester) error
		want string
	}{
		"WeekView":   {press("Design review"), "selected design"},
		"MonthView":  {press("Design review"), "selected design"},
		"EventBlock": {drag("Design review"), "moved 11:00"},
		"Booking": {func(tt *ui.Tester) error {
			return tt.Click("Fri 23")
		}, "day 4"},
		"Availability": {press("Mon 09:00"), "1 picked"},
		"MeetingCard":  {press("Join"), "joined"},
		"RSVP":         {press("Yes"), "response 1"},
		"Reminder":     {press("1 hour"), "reminder 1 hour"},
		"CalendarList": {press("Work"), "[false true false true]"},
		"QuickEvent": {func(tt *ui.Tester) error {
			if err := tt.Click("Coffee with Maya on Friday at 3pm"); err != nil {
				return err
			}
			tt.Type("Lunch")
			return nil
		}, "title 5 runes"},
		"DragCreate":   {drag("Drag to create"), "created 60 min"},
		"ScheduleSend": {press("Sat, Oct 24 · 08:00"), "scheduled Oct 24 08:00"},
		"Waitlist":     {press("Someone left"), "position 6"},
		"SlotCalendar": {press("Fri 23"), "picked Fri 23"},
	}
	quiet := map[string]bool{"DayView": true, "EventCard": true, "NowLine": true, "Attendees": true,
		"Upcoming": true, "ResourceRows": true, "Shifts": true, "TimeOff": true, "Timesheet": true,
		"NextEvent": true, "Conflicts": true, "YearView": true, "Itinerary": true, "Classes": true,
		"ZoneCompare": true, "FocusTime": true}
	seen := 0
	for _, e := range Entries() {
		if e.Category != "schedule" {
			continue
		}
		seen++
		if quiet[e.Name] {
			continue
		}
		act, ok := acts[e.Name]
		if !ok {
			t.Errorf("%s has no logged action", e.Name)
			continue
		}
		var logs []string
		tt := uitest.Open(t, func() { e.Demo(func(s string) { logs = append(logs, s) }) }, 900, 700)
		tt.Advance(time.Second)
		if err := act.do(tt); err != nil {
			t.Errorf("%s: %v", e.Name, err)
			continue
		}
		tt.Frame()
		if !strings.Contains(strings.Join(logs, "\n"), act.want) {
			t.Errorf("%s logs %q, want %q", e.Name, logs, act.want)
		}
	}
	if seen != 30 {
		t.Errorf("checked %d schedule demos", seen)
	}
}
