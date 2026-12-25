package datetime

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RangeCalendarOptions tune a RangeCalendar.
type RangeCalendarOptions struct {
	// Previous and Next name the month buttons.
	Previous, Next string
}

// RangeCalendar picks start then end, previewing the range.
func RangeCalendar(from, to *ui.Signal[time.Time], o RangeCalendarOptions) ui.Element {
	return rangeCalendar(from, to, o, false)
}

// rangeCalendar is RangeCalendar; focus is for its popover.
func rangeCalendar(from, to *ui.Signal[time.Time], o RangeCalendarOptions, focus bool) ui.Element {
	const bad = "datetime: RangeCalendar needs a start on or before its end"
	if from == nil || to == nil {
		panic(bad)
	}
	always(func() bool { return !dayBefore(to.Get(), from.Get()) }, says(bad))
	picking, hover := ui.NewSignal(false), ui.NewSignal(time.Time{})
	root := ui.Column().BaseStyle(s.Gap(8)).Style(start)
	take := func(day time.Time) {
		lo, hi := onDay(day, from.Peek()), onDay(day, to.Peek())
		if picking.Peek() {
			if dayBefore(day, from.Peek()) {
				hi = to.Peek()
			} else {
				lo = from.Peek()
			}
		}
		picking.Set(!picking.Peek())
		setRange(root, from, to, lo, hi)
		sound.Play(sound.Select)
		kit.Log("RangeCalendar", "picked", "picking", picking.Peek())
	}
	return root.Children(func() {
		paged(from.Peek(), "yMMMM", o.Previous, o.Next, sheet{
			hover: hover,
			focus: focus,
			look: func(day, _ time.Time) look {
				lo, hi := from.Get(), to.Get()
				if over := hover.Get(); picking.Get() && !over.IsZero() {
					if hi = over; hi.Before(lo) {
						lo, hi = hi, lo
					}
				}
				edge := sameDay(day, lo) || sameDay(day, hi)
				return look{chosen: edge, band: !edge && day.After(lo) && day.Before(hi)}
			},
			pick: take,
		})
	})
}

// setRange edits both ends as one, false if both stay.
func setRange(root ui.Element, from, to *ui.Signal[time.Time], lo, hi time.Time) bool {
	if lo.Equal(from.Peek()) && hi.Equal(to.Peek()) {
		return false
	}
	from.Set(lo)
	to.Set(hi)
	root.SetChanged()
	return true
}
