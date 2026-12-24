package datetime

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MultiMonthOptions tune a MultiMonth.
type MultiMonthOptions struct {
	// Previous and Next name the month buttons.
	Previous, Next string
}

// MultiMonth picks a day from two months side by side.
func MultiMonth(date *ui.Signal[time.Time], o MultiMonthOptions) ui.Element {
	if date == nil {
		panic("datetime: MultiMonth needs a date")
	}
	def(&o.Previous, "Previous month")
	def(&o.Next, "Next month")
	where, cursor := regional(), ui.NewSignal(date.Peek())
	first := ui.NewSignal(monthIndex(date.Peek()))
	// Keys moving past the two months bring the view along.
	ui.Watch(func() int { return monthIndex(cursor.Get()) }, func(at, _ int) {
		first.Set(max(at-1, min(at, first.Peek())))
	})
	root := ui.Column().BaseStyle(s.Gap(8)).Style(start)
	return root.Children(func() {
		head(func() string {
			r, at := where(), first.Get()
			return r.write(monthAt(at, time.UTC), "yMMMM") + " – " + r.write(monthAt(at+1, time.UTC), "yMMMM")
		}, o.Previous, o.Next, func(by int) {
			first.Set(first.Peek() + by)
			cursor.Set(monthAt(first.Peek(), cursor.Peek().Location()))
		})
		ui.Row().BaseStyle(side, s.Gap(16)).Children(func() {
			for i := range 2 {
				grid(sheet{
					month:  func() int { return first.Get() + i },
					cursor: cursor,
					look: func(day, m time.Time) look {
						return look{chosen: sameDay(day, date.Get()) && day.Month() == m.Month()}
					},
					pick: func(day time.Time) { pick(root, date, onDay(day, date.Peek()), "MultiMonth", "day", day.Day()) },
				})
			}
		})
	})
}
