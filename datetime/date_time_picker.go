package datetime

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DateTimePickerOptions tune a DateTimePicker.
type DateTimePickerOptions struct {
	// Date and Time name the two inputs.
	Date, Time string
}

// DateTimePicker edits one moment's date and time; it rises in.
func DateTimePicker(label string, at *ui.Signal[time.Time], o DateTimePickerOptions) ui.Element {
	if label == "" || at == nil {
		panic("datetime: DateTimePicker needs a label and a time")
	}
	def(&o.Date, "Date")
	def(&o.Time, "Time")
	root := kit.Arrive(ui.Column().BaseStyle(s.Gap(4)).Style(start), kit.From{Y: 8, Fade: 1}, 0)
	log := func() { kit.Log("DateTimePicker", "changed") }
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		ui.Row().BaseStyle(line, s.Gap(8)).Children(func() {
			forward(ui.DateInput(at).Label(o.Date), root, sound.Select, log)
			forward(ui.TimeInput(at).Label(o.Time), root, sound.Select, log)
		})
	})
}
