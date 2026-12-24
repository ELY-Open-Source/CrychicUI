package datetime

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DurationPickerOptions tune a DurationPicker.
type DurationPickerOptions struct {
	// MaxHours caps hours, 23 when zero; Step steps minutes, 5.
	MaxHours, Step int
	// Hours and Minutes name the steppers; the formats write them.
	Hours, Minutes, HourFormat, MinuteFormat string
}

// DurationPicker sets hours and minutes with two steppers.
func DurationPicker(label string, d *ui.Signal[time.Duration], o DurationPickerOptions) ui.Element {
	if o.MaxHours == 0 {
		o.MaxHours = 23
	}
	if o.Step == 0 {
		o.Step = 5
	}
	def(&o.Hours, "Hours")
	def(&o.Minutes, "Minutes")
	def(&o.HourFormat, "%.0f h")
	def(&o.MinuteFormat, "%.0f min")
	step := time.Duration(o.Step) * time.Minute
	bad := fmt.Sprintf("datetime: DurationPicker %q needs a duration on a %v step", label, step)
	if label == "" || d == nil || o.MaxHours < 0 || o.Step < 1 || 60%o.Step != 0 {
		panic(bad)
	}
	always(func() bool {
		v := d.Get()
		return v >= 0 && v <= time.Duration(o.MaxHours)*time.Hour+time.Hour-step && v%step == 0
	}, says(bad))
	h, syncHours := mirror(func() float64 { return float64(d.Get() / time.Hour) })
	m, syncMinutes := mirror(func() float64 { return float64(d.Get() % time.Hour / time.Minute) })
	root := ui.Row().BaseStyle(side, s.Gap(12)).Style(start).Label(label)
	edit := func() {
		d.Set(time.Duration(h.Peek())*time.Hour + time.Duration(m.Peek())*time.Minute)
		root.SetChanged()
		syncHours()
		syncMinutes()
		kit.Log("DurationPicker", "changed", "minutes", int(d.Peek().Minutes()))
	}
	return root.Children(func() {
		choice.NumberStepper(o.Hours, h, 0, float64(o.MaxHours), 1, choice.NumberStepperOptions{Format: o.HourFormat}).OnChange(edit)
		choice.NumberStepper(o.Minutes, m, 0, float64(60-o.Step), float64(o.Step),
			choice.NumberStepperOptions{Format: o.MinuteFormat}).OnChange(edit)
	})
}
