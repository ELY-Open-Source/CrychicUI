package datetime

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var pillBase = s.Of(line, s.Gap(6), s.Padding(4, 12))

// DatePill shows a weekday and day; changes cross-fade.
func DatePill(day func() time.Time) ui.Element {
	const bad = "datetime: DatePill needs a day"
	if day == nil {
		panic(bad)
	}
	date := ui.NewMemo(func() time.Time {
		d := day()
		if d.IsZero() {
			panic(bad)
		}
		return d
	}).Get
	where := regional()
	root := ui.Row().BaseStyle(pillBase).
		Style(start, pill, s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).
		Role(ui.RoleText).Label(func() string { return where().write(date(), "yMMMEd") })
	return root.Children(func() {
		fades(kit.Muted(func() string { return i18n.Weekdays(where().locale, i18n.Abbreviated, true)[date().Weekday()] }))
		fades(ui.Text(func() string { return where().write(date(), "d") })).Style(bold)
	})
}
