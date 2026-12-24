package mail

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SendLaterOptions word the card and choices; Format shows times.
type SendLaterOptions struct{ Title, Tomorrow, Monday, Pick, Format string }

// SendLater selects a scheduled send time; cue Select.
func SendLater(at *ui.Signal[time.Time], o SendLaterOptions) ui.Element {
	const want = "mail: SendLater needs a time"
	if at == nil {
		panic(want)
	}
	def(&o.Title, "Schedule send")
	def(&o.Tomorrow, "Tomorrow morning")
	def(&o.Monday, "Monday morning")
	def(&o.Pick, "Pick date")
	def(&o.Format, "Mon, Jan 2 15:04")
	return timeCard("SendLater", "calendar-clock", o.Title, want, at, o.Format, []timeOption{
		{o.Tomorrow, "sunrise", tomorrowMorning},
		{o.Monday, "calendar-days", func(now time.Time) (time.Time, bool) { return mondayAfter(now), true }},
	}, "calendar", o.Pick)
}

// timeOption offers a time, worked out from now.
type timeOption struct {
	label, mark string
	at          func(now time.Time) (at time.Time, available bool)
}

// timeCard offers times and a date for at; cue Select.
func timeCard(component, mark, title, want string, at *ui.Signal[time.Time], format string, options []timeOption, pickMark, pick string) ui.Element {
	ui.Effect(func() {
		if at.Get().IsZero() {
			panic(want)
		}
	})
	now, root := hourly(), card()
	return root.Children(func() {
		kit.CardHead(mark, title, nil)
		ui.Column().BaseStyle(s.Gap(2), s.Padding(6)).Style(filled).Children(func() {
			stagger := kit.Stagger()
			for i, option := range options {
				offer := func() time.Time {
					v, _ := option.at(now.Get())
					return v
				}
				off := func() bool {
					_, available := option.at(now.Get())
					return !available
				}
				stagger(timeChoice(option.label, option.mark, func() string { return offer().Format(format) },
					func() bool { return at.Get().Equal(offer()) }, off, func() {
						v, available := option.at(now.Peek())
						if !available || at.Peek().Equal(v) {
							return
						}
						chooseTime(root, at, v)
						kit.Log(component, "selected", "choice", i)
					}))
			}
			dateLine(root, at, pickMark, pick, func() { kit.Log(component, "picked") })
		})
	})
}

// tomorrowMorning is 9:00 on the next day.
func tomorrowMorning(now time.Time) (time.Time, bool) {
	return time.Date(now.Year(), now.Month(), now.Day()+1, 9, 0, 0, 0, now.Location()), true
}

// mondayAfter is 9:00 on the first Monday after tomorrow.
func mondayAfter(now time.Time) time.Time {
	days := (8 - int(now.Weekday())) % 7
	if days <= 1 {
		days += 7
	}
	return time.Date(now.Year(), now.Month(), now.Day()+days, 9, 0, 0, 0, now.Location())
}
