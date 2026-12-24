package schedule

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NextEventOptions word the card; In takes the countdown.
type NextEventOptions struct{ Label, In, Started, DateFormat string }

// NextEvent shows the next event with countdown.
func NextEvent(event func() Event, o NextEventOptions) ui.Element {
	e := followEvent("NextEvent", event).Get
	def(&o.Label, "Next event")
	def(&o.In, "in %s")
	def(&o.Started, "Happening now")
	def(&o.DateFormat, "Mon, Jan 2")
	c := ui.Current()
	now := follows(func() time.Time {
		e() // a new event counts from this moment
		return c.Now()
	}, func(now time.Time) time.Duration { return untilNext(now, e().Start) })
	secs := func() int64 { return secondsTo(now.Get(), e().Start) }
	ink := tintOf(e)
	root := kit.Card().BaseStyle(abreast).Style(filled, s.Overflow(s.Clip)).Role(ui.RoleGroup)
	return kit.Arrive(root, kit.From{Y: 8, Fade: 1}, 0).Children(func() {
		ui.Box().BaseStyle(s.Width(6)).Style(kept, s.Background(ink))
		ui.Column().BaseStyle(s.Gap(6), s.Padding(12)).Style(flexible).Children(func() {
			ui.Row().Style(filled, s.Gap(kit.Space(1.5)), s.TextColor(ink)).Children(func() {
				glyph("calendar-clock", 14)
				ui.Text(o.Label).Style(rem(0.7), bold, restLine)
			})
			ui.Text(func() string { return e().Title }).Style(rem(1.1), bold, oneLine)
			meta("clock", func() string { return dated(e(), o.DateFormat) })
			place(e)
			ui.Show(func() bool { return secs() > 0 }, func() {
				kit.Numeric(func() string { return fmt.Sprintf(o.In, countdown(max(0, secs()))) }).Style(rem(1.4), bold, s.TextColor(ink))
			}, func() {
				kit.Arrive(kit.Chip(o.Started, s.Palette.Success), kit.From{Scale: 0.8, Fade: 1}, 0).Style(s.AlignSelf(s.Start))
			})
		})
	})
}

// secondsTo is whole seconds left until start, rounded up.
func secondsTo(now, start time.Time) int64 {
	// Whole seconds from Unix times: Sub saturates past 292 years.
	secs := start.Unix() - now.Unix()
	if start.Nanosecond() > now.Nanosecond() {
		secs++
	}
	return secs
}

// untilNext is when the countdown drops; zero once started.
func untilNext(now, start time.Time) time.Duration {
	if secondsTo(now, start) <= 0 {
		return 0
	}
	frac := time.Duration((start.Nanosecond() - now.Nanosecond() + 1e9) % 1e9)
	if frac == 0 {
		frac = time.Second
	}
	return frac + time.Millisecond
}

// countdown is d hh:mm:ss, the days only when present.
func countdown(secs int64) string {
	clock := fmt.Sprintf("%02d:%02d:%02d", secs/3600%24, secs/60%60, secs%60)
	if days := secs / 86400; days > 0 {
		return fmt.Sprintf("%dd %s", days, clock)
	}
	return clock
}
