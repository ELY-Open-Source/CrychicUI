package schedule

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DayViewOptions word the day; Now overrides the clock.
type DayViewOptions struct {
	Now                func() time.Time
	Format, Count, One string
}

// DayView shows hours with events and a moving now line.
func DayView[V ui.ListValue[Event]](day func() time.Time, events V, o DayViewOptions) ui.Element {
	need(day, "DayView", "day")
	read := followEvents("DayView", events)
	def(&o.Format, "Monday, January 2")
	def(&o.Count, "%d events")
	def(&o.One, "1 event")
	now := clock(o.Now, nextMinute)
	scroll := opened(func() float32 {
		if at := now().In(day().Location()); sameDate(at, day()) {
			return max(0, float32(at.Hour()-1))
		}
		return firstHour([]time.Time{day()}, read())
	})
	title := func() string { return day().Format(o.Format) }
	return card().Children(func() {
		kit.CardHead("calendar-days", title, func() {
			kit.Chip(func() string {
				if n := len(lanesOf(read(), day())); n != 1 {
					return fmt.Sprintf(o.Count, n)
				}
				return o.One
			}, s.Palette.Accent)
		})
		ui.ScrollView().BaseStyle(s.Overflow(s.Scroll), s.Height(320)).Style(filled, s.Radius(kit.Radius(1))).TrackScroll(scroll).
			Focusable().FocusRingOffset(-2).Label(title).Children(func() {
			ui.Box().BaseStyle(across, s.Padding(4, 8, 4, 0)).Style(filled).Children(func() {
				gutter()
				dayColumn(day, read, now, func(_ string, e func() Event, top, height func() float32) {
					b := ui.Column().Style(overlaid, s.Left(kit.Space(1)), s.Right(kit.Space(1)), s.Top(top), s.Height(height))
					kit.Arrive(eventBox(b, e, func() *time.Location { return day().Location() }), kit.From{X: 8, Fade: 1}, 0)
				})
			})
		})
	})
}
