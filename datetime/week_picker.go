package datetime

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WeekPickerOptions tune a WeekPicker.
type WeekPickerOptions struct {
	// Previous and Next name the month buttons.
	Previous, Next string
}

// WeekPicker picks a whole week; week becomes its first day.
func WeekPicker(week *ui.Signal[time.Time], o WeekPickerOptions) ui.Element {
	if week == nil {
		panic("datetime: WeekPicker needs a week")
	}
	where, hover := regional(), ui.NewSignal(time.Time{})
	startOf := func(d time.Time) time.Time { return midnight(d).AddDate(0, 0, -where().weekday(d)) }
	root := ui.Column().BaseStyle(s.Gap(8)).Style(start)
	return root.Children(func() {
		paged(week.Peek(), "yMMMM", o.Previous, o.Next, sheet{
			hover: hover,
			look: func(day, _ time.Time) look {
				first, over := startOf(day), hover.Get()
				return look{chosen: sameDay(first, startOf(week.Get())), band: !over.IsZero() && sameDay(first, startOf(over))}
			},
			pick: func(day time.Time) { pick(root, week, startOf(day), "WeekPicker") },
		})
	})
}
