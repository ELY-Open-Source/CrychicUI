package schedule

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WeekViewOptions are the week labels; Now overrides the clock.
type WeekViewOptions struct {
	DayFormat string
	Now       func() time.Time
}

var weekHead = s.Of(across, s.Padding(8, 0))

// WeekView shows days with hours and event blocks; cue Select.
func WeekView[D ui.ListValue[time.Time], V ui.ListValue[Event]](days D, events V, selected *ui.Signal[string], o WeekViewOptions) ui.Element {
	readDays := kit.List[time.Time](days)
	if readDays == nil || selected == nil {
		panic("schedule: WeekView needs seven days and selection")
	}
	week := ui.NewMemoFunc(func() []time.Time {
		list := readDays()
		if len(list) != 7 {
			panic("schedule: WeekView needs seven days and selection")
		}
		return list
	}, nil)
	def(&o.DayFormat, "Mon 02")
	read := followEvents("WeekView", events)
	now := clock(o.Now, nextMinute)
	scroll := opened(func() float32 { return firstHour(week.Get(), read()) })
	root := card()
	return root.Children(func() {
		ui.Box().BaseStyle(weekHead).Style(filled, s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border)).Children(func() {
			ui.Box().BaseStyle(s.Width(44)).Style(kept)
			for i := range 7 {
				today := func() bool { return sameDate(now(), week.Get()[i]) }
				ui.Column().BaseStyle(s.Padding(0, 2)).Style(share).Children(func() {
					ui.Text(func() string { return week.Get()[i].Format(o.DayFormat) }).
						Style(rem(0.75), bold, oneLine, s.TextColor(pick(today, s.Palette.Accent, s.Palette.TextMuted)))
				})
			}
		})
		ui.ScrollView().BaseStyle(s.Overflow(s.Scroll), s.Height(360)).Style(filled).TrackScroll(scroll).Children(func() {
			ui.Row().Style(filled).Children(func() {
				gutter()
				for i := range 7 {
					day := func() time.Time { return week.Get()[i] }
					dayColumn(day, read, now, func(id string, e func() Event, top, height func() float32) {
						b := ui.ButtonBase().Label(func() string { return e().Title }).Checked(func() bool { return selected.Get() == id })
						b.Style(overlaid, s.Left(kit.Space(0.5)), s.Right(kit.Space(0.5)), s.Top(top), s.Height(height))
						kit.Press(eventBox(b, e, func() *time.Location { return day().Location() })).
							OnClick(func() { choose("WeekView", root, selected, id) })
					})
				}
			})
		})
	})
}
