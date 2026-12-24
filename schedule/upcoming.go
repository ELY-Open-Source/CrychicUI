package schedule

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// UpcomingOptions word the list.
type UpcomingOptions struct{ Title, DayFormat, Empty string }

var (
	emptyBase  = s.Of(s.Align(s.Center), s.Gap(8), s.Padding(24))
	agendaBase = s.Of(abreast, s.Gap(12), s.Padding(6, 12))
)

// upcomingDay is a day's events.
type upcomingDay struct {
	first  time.Time
	events []Event
}

// Upcoming shows the next events, grouped by day.
func Upcoming[V ui.ListValue[Event]](events V, o UpcomingOptions) ui.Element {
	read := followEvents("Upcoming", events)
	def(&o.Title, "Upcoming")
	def(&o.DayFormat, "Monday, Jan 2")
	def(&o.Empty, "Nothing scheduled")
	days := ui.NewMemoFunc(func() []upcomingDay { return upcomingDays(byStart(read())) }, nil)
	return card().Children(func() {
		kit.CardHead("calendar-clock", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprint(len(read())) }, s.Palette.Accent)
		})
		ui.Column().BaseStyle(s.Padding(4, 0, 8, 0)).Style(filled).Children(func() {
			ui.Show(func() bool { return len(read()) == 0 }, func() {
				empty := ui.Column().BaseStyle(emptyBase).Style(filled, s.TextColor(s.Palette.TextMuted))
				kit.Arrive(empty, kit.From{Y: 4, Fade: 1}, 0).Children(func() {
					glyph("calendar-x", 24)
					ui.Text(o.Empty).Style(rem(0.85))
				})
			})
			arrive := kit.Stagger()
			rows(days.Get, func(d upcomingDay) string { return d.first.Format("2006-01-02") }, func(_ string, day func() upcomingDay) {
				ui.Column().Style(filled).Children(func() {
					kit.Muted(func() string { return day().first.Format(o.DayFormat) }).BaseStyle(s.Padding(8, 12, 4, 12)).Style(rem(0.7), bold)
					rows(func() []Event { return day().events }, eventID, func(_ string, e func() Event) {
						arrive(upcomingRow(e, func() *time.Location { return day().first.Location() }))
					})
				})
			})
		})
	})
}

// upcomingDays splits sorted events, all in the first one's zone.
func upcomingDays(list []Event) []upcomingDay {
	var out []upcomingDay
	for _, e := range list {
		if n := len(out); n > 0 && sameDate(e.Start, out[n-1].first) {
			out[n-1].events = append(out[n-1].events, e)
			continue
		}
		out = append(out, upcomingDay{e.Start.In(zone(list[0])), []Event{e}})
	}
	return out
}

// upcomingRow is one timed event line.
func upcomingRow(e func() Event, loc func() *time.Location) ui.Element {
	return ui.Box().BaseStyle(agendaBase).Style(filled, hovering).Children(func() {
		ui.Column().BaseStyle(s.Width(48)).Style(kept).Children(func() {
			kit.Numeric(func() string { return e().Start.In(loc()).Format("15:04") }).Style(rem(0.8), bold)
			kit.Muted(func() string { return e().End.In(loc()).Format("15:04") }).Style(rem(0.7))
		})
		ui.Box().BaseStyle(s.Width(3)).Style(kept, round, s.Background(tintOf(e)))
		ui.Column().BaseStyle(s.Gap(2)).Style(flexible).Children(func() {
			ui.Text(func() string { return e().Title }).Style(rem(0.85), bold, oneLine)
			place(e)
		})
	})
}
