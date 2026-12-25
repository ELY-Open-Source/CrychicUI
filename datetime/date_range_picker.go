package datetime

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DateRangePickerOptions tune a DateRangePicker.
type DateRangePickerOptions struct {
	// Calendar names its month buttons.
	Calendar RangeCalendarOptions
}

var rangeField = s.Of(line, s.Justify(s.Center), s.Gap(8), s.Padding(8, 12))

// DateRangePicker is a field opening a range calendar popover.
func DateRangePicker(label string, from, to *ui.Signal[time.Time], o DateRangePickerOptions) ui.Element {
	if label == "" || from == nil || to == nil {
		panic("datetime: DateRangePicker needs a label and dates")
	}
	where, open := regional(), ui.NewSignal(false)
	shown := func() string {
		r := where()
		return r.write(from.Get(), "yMMMd") + " – " + r.write(to.Get(), "yMMMd")
	}
	accent := s.BorderColor(s.Palette.Accent)
	field := kit.Press(ui.ButtonBase().Label(label).Value(shown).BaseStyle(rangeField)).
		Style(rigid, s.Radius(kit.Radius(1)), s.Background(s.Palette.Background), s.BorderWidth(1),
			s.BorderColor(s.Palette.Border), s.Hover(accent), s.When(open, accent))
	field.Children(func() {
		ui.Icon(icon.Must("calendar")).Style(small, s.TextColor(s.Palette.TextMuted))
		fades(ui.Text(shown))
	})
	field.OnClick(func() {
		open.Set(!open.Peek())
		if open.Peek() {
			sound.Play(sound.Open)
			kit.Log("DateRangePicker", "open")
		}
	})
	ui.Popover(field, open, func(ui.Element) {
		rangeCalendar(from, to, o.Calendar, true).OnChange(func() { field.SetChanged() })
	})
	return field
}
