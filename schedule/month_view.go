package schedule

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MonthViewOptions word the month; Now overrides the clock.
type MonthViewOptions struct {
	Format, More string
	Weekdays     [7]string
	Now          func() time.Time
}

var (
	dateBase = s.Of(s.Height(76), s.Gap(2), s.Padding(4))
	numBase  = s.Of(centered, s.AlignSelf(s.Start), s.Size(20))
	markBase = s.Of(across, s.Gap(4), s.Padding(1, 4))
)

// MonthView shows month cells with event chips; cue Select.
func MonthView[V ui.ListValue[Event]](month func() time.Time, events V, selected *ui.Signal[string], o MonthViewOptions) ui.Element {
	if selected == nil {
		panic("schedule: MonthView needs selection")
	}
	need(month, "MonthView", "month")
	read := followEvents("MonthView", events)
	def(&o.Format, "January 2006")
	def(&o.More, "+%d more")
	if o.Weekdays == [7]string{} {
		o.Weekdays = [7]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}
	}
	now := clock(o.Now, nextDay)
	root := card()
	return root.Children(func() {
		kit.CardHead("calendar", func() string { return month().Format(o.Format) }, nil)
		ui.Box().BaseStyle(s.Padding(4, 8, 0, 8)).Style(filled, seven).Children(func() {
			for _, name := range o.Weekdays {
				kit.Muted(name).BaseStyle(s.Padding(0, 4)).Style(rem(0.65), bold)
			}
		})
		ui.Box().BaseStyle(s.Padding(4, 8, 8, 8)).Style(filled, seven).Children(func() {
			arrive := wave()
			for i := range 42 {
				day := ui.NewMemo(func() time.Time {
					m := month()
					first := time.Date(m.Year(), m.Month(), 1, 0, 0, 0, 0, m.Location())
					return first.AddDate(0, 0, i-int(first.Weekday()))
				}).Get
				cell := ui.Column().BaseStyle(dateBase).Style(hovering, s.MinWidth(0), s.Overflow(s.Clip), s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border))
				arrive(cell, i/7).Children(func() {
					monthDate(day, func() bool { return day().Month() == month().Month() }, func() bool { return sameDate(now(), day()) })
					monthChips(func() []Event { return lanesOf(read(), day()) }, o.More, selected, root)
				})
			}
		})
	})
}

// monthDate is a cell's number, filled today.
func monthDate(day func() time.Time, inside, today func() bool) {
	ui.Box().BaseStyle(numBase).Style(round, s.When(today, s.Background(s.Palette.Accent))).Children(func() {
		ui.Text(func() string { return fmt.Sprint(day().Day()) }).Style(rem(0.7), bold, s.TextColor(func() s.Color {
			switch {
			case today():
				return s.Palette.AccentText
			case !inside():
				return s.Palette.TextMuted.Alpha(0.6)
			}
			return s.Palette.Text
		}))
	})
}

// monthChips are three events, or two and a count.
func monthChips(events func() []Event, more string, selected *ui.Signal[string], root ui.Element) {
	list := ui.NewMemoFunc(events, nil)
	rows(func() []Event {
		if all := list.Get(); len(all) > 3 {
			return all[:2]
		}
		return list.Get()
	}, eventID, func(id string, e func() Event) { monthChip(root, id, e, selected) })
	ui.Show(func() bool { return len(list.Get()) > 3 }, func() {
		kit.Muted(func() string { return fmt.Sprintf(more, len(list.Get())-2) }).BaseStyle(s.Padding(0, 4)).Style(rem(0.6))
	})
}

// monthChip is one selectable event line in a cell.
func monthChip(root ui.Element, id string, e func() Event, selected *ui.Signal[string]) {
	ink, title := tintOf(e), func() string { return e().Title }
	b := ui.ButtonBase().BaseStyle(markBase).Label(title).Checked(func() bool { return selected.Get() == id })
	kit.Press(b).Style(filled, s.MinWidth(0), s.Radius(kit.Space(1)), washed(ink, 0.1, 0.24)).
		OnClick(func() { choose("MonthView", root, selected, id) }).Children(func() {
		ui.Box().BaseStyle(s.Size(6)).Style(kept, round, s.Background(ink))
		ui.Text(title).Style(rem(0.6), bold, restLine, s.TextColor(blend(ink, 0.35)))
	})
}

// choose selects an event; choosing it again is no edit.
func choose(component string, root ui.Element, selected *ui.Signal[string], id string) {
	if selected.Peek() == id {
		return
	}
	selected.Set(id)
	root.SetChanged()
	sound.Play(sound.Select)
	kit.Log(component, "selected", "event", id)
}
