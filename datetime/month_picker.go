package datetime

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MonthPickerOptions tune a MonthPicker.
type MonthPickerOptions struct {
	// Previous and Next name the year buttons.
	Previous, Next string
}

var pickerBase = s.Of(s.Gap(8), s.Width(288))

// MonthPicker picks a month from a year's twelve.
func MonthPicker(date *ui.Signal[time.Time], o MonthPickerOptions) ui.Element {
	if date == nil {
		panic("datetime: MonthPicker needs a date")
	}
	where, root := regional(), ui.Column().BaseStyle(pickerBase)
	return root.Children(func() {
		years(date.Peek().Year(), o.Previous, o.Next, func(year int) {
			tiles(12, 3, func(i int) {
				mo := time.Month(i + 1)
				tile(func() string { return i18n.Months(where().locale, i18n.Abbreviated, true)[i] },
					func() bool { return date.Get().Year() == year && date.Get().Month() == mo }, false,
					func() { pick(root, date, withYearMonth(date.Peek(), year, mo), "MonthPicker", "month", i+1) })
			})
		})
	})
}

// years is a head turning years over sliding content.
func years(at int, prev, next string, content func(year int)) {
	def(&prev, "Previous year")
	def(&next, "Next year")
	where, year := regional(), ui.NewSignal(at)
	head(func() string { return where().write(time.Date(year.Get(), 1, 1, 0, 0, 0, 0, time.UTC), "y") }, prev, next,
		func(by int) { year.Set(year.Peek() + by) })
	kit.Slide(year.Get, content)
}
