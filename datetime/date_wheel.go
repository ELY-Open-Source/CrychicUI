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

// DateWheelOptions tune a DateWheel.
type DateWheelOptions struct {
	// First and Last bound the years; 100 back, 10 ahead.
	First, Last int
	// Day, Month and Year name the three wheels.
	Day, Month, Year string
}

// DateWheel is day, month and year wheels that snap.
func DateWheel(label string, date *ui.Signal[time.Time], o DateWheelOptions) ui.Element {
	if o.First == 0 && o.Last == 0 {
		now := ui.Current().Now().Year()
		o.First, o.Last = now-100, now+10
	}
	def(&o.Day, "Day")
	def(&o.Month, "Month")
	def(&o.Year, "Year")
	bad := fmt.Sprintf("datetime: DateWheel %q needs a date from %d to %d", label, o.First, o.Last)
	if label == "" || date == nil || o.First > o.Last {
		panic(bad)
	}
	always(func() bool { y := date.Get().Year(); return y >= o.First && y <= o.Last }, says(bad))
	where, root := regional(), ui.Row().BaseStyle(side, s.Gap(8)).Style(start).Label(label)
	return root.Children(func() {
		ui.DynamicOn(where, func(r region) {
			dateParts(date, i18n.Months(r.locale, i18n.Abbreviated, true), numbers(o.First, o.Last), func(p parts) {
				edit := func() {
					p.commit(root)
					kit.Log("DateWheel", "turned")
				}
				choice.Wheel(o.Day, p.days, p.day).OnChange(edit)
				choice.Wheel(o.Month, p.months, p.month).OnChange(edit)
				choice.Wheel(o.Year, p.years, p.year).OnChange(edit)
			})
		})
	})
}
