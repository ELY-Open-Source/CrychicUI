package datetime

import (
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Holiday is a named date.
type Holiday struct {
	ID, Name string
	Date     time.Time
}

// HolidayListOptions tune a HolidayList.
type HolidayListOptions struct {
	// Today marks the row dated today.
	Today string
}

var holidayRow = s.Of(line, s.Gap(12), s.Padding(8, 12))

// HolidayList lists dated rows; today's row is marked.
func HolidayList[V ui.ListValue[Holiday]](label string, holidays V, o HolidayListOptions) ui.Element {
	const bad = "datetime: HolidayList needs a label and holidays"
	read, id := kit.List[Holiday](holidays), func(h Holiday) string { return h.ID }
	if label == "" || read == nil {
		panic(bad)
	}
	list := ui.NewMemoFunc(func() []Holiday {
		all := read()
		if len(all) == 0 {
			panic(bad)
		}
		for i, h := range all {
			if h.Name == "" || h.Date.IsZero() {
				panic(fmt.Sprintf("datetime: HolidayList row %d needs a name and a date", i))
			}
		}
		kit.Unique(all, id, fmt.Sprintf("datetime: HolidayList %q", label))
		return all
	}, nil)
	def(&o.Today, "Today")
	where, now := regional(), today()
	return ui.Column().BaseStyle(s.Gap(2)).Style(wide).Label(label).Children(func() {
		ui.For(list, id, func(h Holiday) {
			left := func() int { return days(now(), h.Date) }
			isToday := func() bool { return left() == 0 }
			i := slices.IndexFunc(list.Peek(), func(x Holiday) bool { return x.ID == h.ID })
			row := ui.Row().BaseStyle(holidayRow).Style(wide, snappy, s.Radius(kit.Radius(1)), clear, s.TextColor(s.Palette.Text),
				s.When(isToday, s.Background(s.Palette.Accent.Alpha(0.12))),
				s.When(func() bool { return left() < 0 }, s.TextColor(s.Palette.TextMuted)))
			kit.Arrive(row, kit.From{Y: 4, Fade: 1}, time.Duration(min(i, 10))*30*time.Millisecond).Children(func() {
				kit.Numeric(func() string { return where().write(h.Date, "MMMd") }).BaseStyle(s.MinWidth(64)).Style(bold)
				ui.Text(h.Name).Style(s.Grow(1))
				ui.Show(isToday, func() { display.Badge(o.Today, display.BadgeOptions{Variant: display.BadgeAccent}) })
				kit.Muted(func() string { return i18n.Weekdays(where().locale, i18n.Abbreviated, true)[h.Date.Weekday()] })
			})
		})
	})
}
