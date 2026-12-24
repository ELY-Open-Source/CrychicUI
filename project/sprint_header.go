package project

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SprintHeaderOptions word the header; Goal is optional.
type SprintHeaderOptions struct{ Left, One, Today, Ended, Day, DateFormat, Goal string }

// SprintHeader shows sprint name, dates, and days left.
func SprintHeader(name string, start, end time.Time, o SprintHeaderOptions) ui.Element {
	if name == "" || !end.After(start) {
		panic(fmt.Sprintf("project: SprintHeader %q has invalid dates", name))
	}
	def(&o.Left, "%d days left")
	def(&o.One, "1 day left")
	def(&o.Today, "Ends today")
	def(&o.Ended, "Ended")
	def(&o.Day, "Day %d of %d")
	def(&o.DateFormat, "Jan 02")
	loc := end.Location()
	clock := ticking(func(at time.Time) time.Duration {
		now := at.In(loc)
		if end.Unix() <= now.Unix() {
			return 0
		}
		next := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, loc)
		if end.Before(next) {
			next = end
		}
		return next.Sub(now) + time.Millisecond
	})
	// Calendar days in the deadline's zone, counted without Sub.
	left := func() int64 { return max(0, dayNumber(end)-dayNumber(clock.Get().In(loc))) }
	days := max(1, dayNumber(end)-dayNumber(start.In(loc)))
	day := func() int64 { return min(days, max(1, days-left()+1)) }
	status := func() (string, s.Color) {
		n := left()
		switch {
		case end.Unix() <= clock.Get().Unix():
			return o.Ended, s.Palette.TextMuted
		case n == 0:
			return o.Today, s.Palette.Danger
		case n == 1:
			return o.One, s.Palette.Warning
		case n == 2:
			return fmt.Sprintf(o.Left, n), s.Palette.Warning
		}
		return fmt.Sprintf(o.Left, n), s.Palette.Accent
	}
	ink := func() s.Color { _, ink := status(); return ink }
	return card(s.Gap(12), s.Padding(12)).Children(func() {
		ui.Box().BaseStyle(across, s.Gap(12)).Style(filled).Children(func() {
			tile("zap", always(s.Palette.Accent))
			ui.Column().BaseStyle(s.Gap(2)).Style(flexible).Children(func() {
				ui.Text(name).Style(rem(0.95), bold, s.SingleLine(true), s.MinWidth(0))
				ui.Box().BaseStyle(across, s.Gap(6)).Style(filled, muted).Children(func() {
					glyph("calendar-range", 12)
					ui.Text(start.Format(o.DateFormat)+" – "+end.Format(o.DateFormat)).Style(rem(0.75), restLine)
				})
			})
			kit.Chip(func() string { text, _ := status(); return text }, ink)
		})
		if o.Goal != "" {
			ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(6)).Style(filled).Children(func() {
				glyph("target", 14).Style(muted)
				ui.Text(o.Goal).Style(rem(0.8), flexible)
			})
		}
		ui.Column().BaseStyle(s.Gap(4)).Style(filled).Children(func() {
			progress(name, func() float64 { return float64(day()) / float64(days) }, ink)
			kit.Muted(func() string { return fmt.Sprintf(o.Day, day(), days) }).Style(rem(0.7))
		})
	})
}

// dayNumber numbers v's calendar date in its own zone.
func dayNumber(v time.Time) int64 {
	return time.Date(v.Year(), v.Month(), v.Day(), 0, 0, 0, 0, time.UTC).Unix() / 86400
}
