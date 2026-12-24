package schedule

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/egoist/mygo/ui"
)

func TestDayViewNowLine(t *testing.T) {
	now := ui.NewSignal(at(23, 10, 5))
	tt := open(t, func() { DayView(always(testDays()[4]), noEvents(), DayViewOptions{Now: now.Get}) }, 600, 500)
	tt.Advance(time.Second)
	early := dangerY(tt)
	now.Set(at(23, 10, 55))
	tt.Frame()
	if late := dangerY(tt); early >= late {
		t.Errorf("now line did not move: early %d late %d", early, late)
	}
}

// noEvents is a day without events.
func noEvents() []Event { return nil }

func dangerY(tt *ui.Tester) int {
	image := tt.Image()
	for y := image.Rect.Min.Y; y < image.Rect.Max.Y; y++ {
		for x := image.Rect.Min.X; x < image.Rect.Max.X; x++ {
			c := image.RGBAAt(x, y)
			if c.R > 180 && c.G < 100 && c.B < 100 {
				return y
			}
		}
	}
	return image.Rect.Max.Y
}

func TestCopyOverrides(t *testing.T) {
	week := open(t, func() { WeekView(testDays(), noEvents(), ui.NewSignal(""), WeekViewOptions{DayFormat: "D"}) }, 700, 500)
	texts(t, week, "D")
	booking := open(t, func() {
		Booking(testDays(), []string{"10:00"}, ui.NewSignal(time.Time{}), ui.NewSignal(""), ui.NewSignal(false), BookingOptions{DayFormat: "Day"})
	}, 600, 300)
	texts(t, booking, "Day")
	meeting := open(t, func() {
		MeetingCard("Review", always(at(23, 0, 0)), []display.AvatarGroupItem{{ID: "a", Name: "Ana"}}, ui.NewSignal(false), MeetingCardOptions{DateFormat: "2006"})
	}, 500, 250)
	texts(t, meeting, "2026")
	send := open(t, func() {
		ScheduleSend(ui.NewSignal(time.Time{}), []time.Time{at(24, 9, 0)}, ScheduleSendOptions{DateFormat: "2006"})
	}, 500, 180)
	texts(t, send, "2026")
	year := open(t, func() {
		YearView(2026, YearViewOptions{Months: [12]string{"M1", "M2", "M3", "M4", "M5", "M6", "M7", "M8", "M9", "M10", "M11", "M12"},
			Weekdays: [7]string{"D1", "D2", "D3", "D4", "D5", "D6", "D7"}})
	}, 600, 500)
	texts(t, year, "M1", "D1")
}
