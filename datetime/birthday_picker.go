package datetime

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BirthdayPickerOptions tune a BirthdayPicker.
type BirthdayPickerOptions struct {
	// Years counts back from this year; 120 when zero.
	Years int
	// Day, Month and Year name the three selects.
	Day, Month, Year string
}

// BirthdayPicker is day, month and year selects.
func BirthdayPicker(label string, date *ui.Signal[time.Time], o BirthdayPickerOptions) ui.Element {
	if o.Years == 0 {
		o.Years = 120
	}
	def(&o.Day, "Day")
	def(&o.Month, "Month")
	def(&o.Year, "Year")
	last := ui.Current().Now().Year()
	first := last - o.Years + 1
	bad := fmt.Sprintf("datetime: BirthdayPicker %q needs a date from %d to %d", label, first, last)
	if label == "" || date == nil || o.Years < 1 {
		panic(bad)
	}
	always(func() bool { y := date.Get().Year(); return y >= first && y <= last }, says(bad))
	where, root := regional(), ui.Row().BaseStyle(side, s.Gap(8)).Style(start).Label(label)
	return root.Children(func() {
		ui.DynamicOn(where, func(r region) {
			dateParts(date, i18n.Months(r.locale, i18n.Wide, true), numbers(last, first), func(p parts) {
				edit := func() {
					p.commit(root)
					kit.Log("BirthdayPicker", "picked")
				}
				choice.Dropdown(o.Day, p.days, p.day).OnChange(edit)
				choice.Dropdown(o.Month, p.months, p.month).OnChange(edit)
				choice.Dropdown(o.Year, p.years, p.year).OnChange(edit)
			})
		})
	})
}
