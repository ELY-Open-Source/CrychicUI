package mail

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// SnoozeOptions word the card and its choices; Format shows times.
type SnoozeOptions struct{ Title, Later, Tomorrow, Pick, Format string }

// Snooze selects a later reading time; cue Select.
func Snooze(at *ui.Signal[time.Time], o SnoozeOptions) ui.Element {
	const want = "mail: Snooze needs a time"
	if at == nil {
		panic(want)
	}
	def(&o.Title, "Snooze until")
	def(&o.Later, "Later today")
	def(&o.Tomorrow, "Tomorrow")
	def(&o.Pick, "Pick date")
	def(&o.Format, "Mon 15:04")
	return timeCard("Snooze", "clock", o.Title, want, at, o.Format, []timeOption{
		{o.Later, "sunset", laterToday},
		{o.Tomorrow, "sunrise", tomorrowMorning},
	}, "calendar-days", o.Pick)
}

// laterToday is three hours on, on the local hour.
func laterToday(now time.Time) (time.Time, bool) {
	h := now.Add(3 * time.Hour)
	later := h.Add(-intoHour(h))
	return later, later.Year() == now.Year() && later.YearDay() == now.YearDay()
}
