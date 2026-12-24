package datetime

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
)

// QuarterPickerOptions tune a QuarterPicker.
type QuarterPickerOptions struct {
	// Previous and Next name the year buttons; Format writes "Q%d".
	Previous, Next, Format string
}

// QuarterPicker picks a quarter; date becomes its first day.
func QuarterPicker(date *ui.Signal[time.Time], o QuarterPickerOptions) ui.Element {
	if date == nil {
		panic("datetime: QuarterPicker needs a date")
	}
	def(&o.Format, "Q%d")
	root := ui.Column().BaseStyle(pickerBase)
	return root.Children(func() {
		years(date.Peek().Year(), o.Previous, o.Next, func(year int) {
			tiles(4, 4, func(q int) {
				tile(func() string { return fmt.Sprintf(o.Format, q+1) },
					func() bool { return date.Get().Year() == year && (int(date.Get().Month())-1)/3 == q }, false,
					func() {
						first := time.Date(year, time.Month(q*3+1), 1, 0, 0, 0, 0, date.Peek().Location())
						pick(root, date, onDay(first, date.Peek()), "QuarterPicker", "quarter", q+1)
					})
			})
		})
	})
}
