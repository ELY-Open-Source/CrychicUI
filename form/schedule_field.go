package form

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// ScheduleFieldOptions tune a ScheduleField.
type ScheduleFieldOptions struct {
	// Date and Time name the two inputs.
	Date, Time string
}

// ScheduleField edits the date and the time of one moment.
func ScheduleField(label string, at *ui.Signal[time.Time], o ScheduleFieldOptions) ui.Element {
	if label == "" || at == nil {
		panic("form: ScheduleField needs a label and a time")
	}
	def(&o.Date, "Date")
	def(&o.Time, "Time")
	root := kit.Arrive(stack(), kit.From{Y: 8, Fade: 1}, 0)
	picks := func(in ui.Element) {
		edited(root, kit.OnChange(in, sound.Select)).OnChange(func() { kit.Log("ScheduleField", "changed") })
	}
	return root.Children(func() {
		FieldGroup(label, FieldGroupOptions{}, func() {
			ui.Box().BaseStyle(rowBase).Children(func() {
				picks(ui.DateInput(at).Label(o.Date))
				picks(ui.TimeInput(at).Label(o.Time))
			})
		})
	})
}
