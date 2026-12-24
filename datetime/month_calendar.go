package datetime

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MonthCalendarOptions tune a MonthCalendar.
type MonthCalendarOptions struct {
	// Previous and Next name the month buttons.
	Previous, Next string
}

// MonthCalendar picks a day; months slide as they change.
func MonthCalendar(date *ui.Signal[time.Time], o MonthCalendarOptions) ui.Element {
	if date == nil {
		panic("datetime: MonthCalendar needs a date")
	}
	root := ui.Column().BaseStyle(s.Gap(8)).Style(start)
	return root.Children(func() {
		paged(date.Peek(), "yMMMM", o.Previous, o.Next, sheet{
			look: func(day, _ time.Time) look { return look{chosen: sameDay(day, date.Get())} },
			pick: func(day time.Time) { pick(root, date, onDay(day, date.Peek()), "MonthCalendar", "day", day.Day()) },
		})
	})
}
