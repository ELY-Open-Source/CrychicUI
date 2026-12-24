package datetime

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// DatePicker is a field opening MyGo's calendar; it rises in.
func DatePicker(label string, date *ui.Signal[time.Time]) ui.Element {
	if label == "" || date == nil {
		panic("datetime: DatePicker needs a label and a date")
	}
	root := kit.Arrive(ui.Column().Style(start), kit.From{Y: 8, Fade: 1}, 0)
	return root.Children(func() {
		ui.Field(label, func() {
			forward(ui.DateInput(date), root, sound.Select, func() { kit.Log("DatePicker", "picked") })
		})
	})
}
