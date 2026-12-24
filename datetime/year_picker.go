package datetime

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/ui"
)

// YearPickerOptions tune a YearPicker.
type YearPickerOptions struct {
	// Previous and Next name the decade buttons.
	Previous, Next string
}

// YearPicker picks a year from a decade; decades slide.
func YearPicker(date *ui.Signal[time.Time], o YearPickerOptions) ui.Element {
	if date == nil {
		panic("datetime: YearPicker needs a date")
	}
	def(&o.Previous, "Previous decade")
	def(&o.Next, "Next decade")
	at := date.Peek().Year()
	where, decade := regional(), ui.NewSignal(at-(at%10+10)%10)
	year := func(y int) string { return where().write(time.Date(y, 1, 1, 0, 0, 0, 0, time.UTC), "y") }
	root := ui.Column().BaseStyle(pickerBase)
	return root.Children(func() {
		head(func() string { return year(decade.Get()) + " – " + year(decade.Get()+9) }, o.Previous, o.Next,
			func(by int) { decade.Set(decade.Peek() + 10*by) })
		kit.Slide(decade.Get, func(first int) {
			tiles(12, 3, func(i int) {
				y := first - 1 + i
				tile(func() string { return year(y) }, func() bool { return date.Get().Year() == y }, i == 0 || i == 11,
					func() { pick(root, date, withYearMonth(date.Peek(), y, date.Peek().Month()), "YearPicker", "year", y) })
			})
		})
	})
}
