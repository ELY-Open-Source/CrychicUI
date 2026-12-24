package datetime

import (
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TimePickerOptions tune a TimePicker.
type TimePickerOptions struct {
	// Step is minutes between choices, dividing 60; 5 when zero.
	Step int
	// Hours, Minutes and Period name the wheels.
	Hours, Minutes, Period string
}

// TimePicker turns hour and minute wheels in the region's cycle.
func TimePicker(label string, at *ui.Signal[time.Time], o TimePickerOptions) ui.Element {
	if o.Step == 0 {
		o.Step = 5
	}
	if label == "" || at == nil || o.Step < 1 || 60%o.Step != 0 {
		panic(fmt.Sprintf("datetime: TimePicker needs a label, a time and a step dividing 60, not %d", o.Step))
	}
	def(&o.Hours, "Hours")
	def(&o.Minutes, "Minutes")
	def(&o.Period, "AM or PM")
	var mins []string
	for m := 0; m < 60; m += o.Step {
		mins = append(mins, fmt.Sprintf("%02d", m))
	}
	where, root := regional(), ui.Column().BaseStyle(s.Gap(4)).Style(start)
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		ui.Row().BaseStyle(line, s.Gap(8)).Children(func() {
			ui.DynamicOn(where, func(r region) {
				var hours []string
				for h := range 24 {
					if !r.twelve {
						hours = append(hours, fmt.Sprintf("%02d", h))
					} else if h < 12 {
						hours = append(hours, fmt.Sprint((h+11)%12+1))
					}
				}
				am, pm := i18n.DayPeriods(r.locale, i18n.Abbreviated)
				halves := []string{am, pm}
				hour, syncHour := mirror(func() string { return hours[at.Get().Hour()%len(hours)] })
				minute, syncMinute := mirror(func() string { return mins[at.Get().Minute()/o.Step] })
				period, syncPeriod := mirror(func() string { return halves[at.Get().Hour()/12] })
				edit := func() {
					h, was := slices.Index(hours, hour.Peek()), at.Peek()
					if r.twelve {
						h += 12 * slices.Index(halves, period.Peek())
					}
					set(root, at, time.Date(was.Year(), was.Month(), was.Day(), h, slices.Index(mins, minute.Peek())*o.Step, 0, 0, was.Location()))
					syncHour()
					syncMinute()
					syncPeriod()
					kit.Log("TimePicker", "changed")
				}
				choice.Wheel(o.Hours, hours, hour).OnChange(edit)
				ui.Text(":").Style(bold)
				choice.Wheel(o.Minutes, mins, minute).OnChange(edit)
				if r.twelve {
					choice.Wheel(o.Period, halves, period).OnChange(edit)
				}
			})
		})
	})
}
