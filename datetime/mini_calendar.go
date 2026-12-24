package datetime

import (
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MiniCalendarOptions tune a MiniCalendar.
type MiniCalendarOptions struct {
	// Previous and Next name the month buttons.
	Previous, Next string
}

// MiniCalendar is a compact month; marked days carry a dot.
func MiniCalendar[V ui.ListValue[time.Time]](date *ui.Signal[time.Time], marks V, o MiniCalendarOptions) ui.Element {
	if date == nil {
		panic("datetime: MiniCalendar needs a date")
	}
	marked := kit.List[time.Time](marks)
	if marked == nil {
		panic("datetime: MiniCalendar requires non-nil marks")
	}
	root := ui.Column().BaseStyle(s.Gap(4)).Style(start)
	return root.Children(func() {
		paged(date.Peek(), "yMMM", o.Previous, o.Next, sheet{
			compact: true,
			look: func(day, _ time.Time) look {
				dot := slices.ContainsFunc(marked(), func(k time.Time) bool { return sameDay(day, k) })
				return look{chosen: sameDay(day, date.Get()), dot: dot}
			},
			pick: func(day time.Time) { pick(root, date, onDay(day, date.Peek()), "MiniCalendar", "day", day.Day()) },
		})
	})
}
