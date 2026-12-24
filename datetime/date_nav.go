package datetime

import (
	"fmt"
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DateNavOptions tune a DateNav.
type DateNavOptions struct {
	// Unit is one step's size; a day when zero.
	Unit Unit
	// Previous, Next and Today are button copy.
	Previous, Next, Today string
}

// DateNav steps a date back, to today, or forward.
func DateNav(day *ui.Signal[time.Time], o DateNavOptions) ui.Element {
	bad := fmt.Sprintf("datetime: DateNav needs a day and a known unit, not %d", o.Unit)
	if day == nil || o.Unit < UnitDay || o.Unit > UnitYear {
		panic(bad)
	}
	always(func() bool { return !day.Get().IsZero() }, says(bad))
	def(&o.Previous, "Previous")
	def(&o.Next, "Next")
	def(&o.Today, "Today")
	c, where, now := ui.Current(), regional(), today()
	title := func(x time.Time) string {
		r := where()
		switch first := x.AddDate(0, 0, -r.weekday(x)); o.Unit {
		case UnitWeek:
			return r.write(first, "MMMd") + " – " + r.write(first.AddDate(0, 0, 6), "yMMMd")
		case UnitMonth:
			return r.write(x, "yMMMM")
		case UnitYear:
			return r.write(x, "y")
		}
		return r.write(x, "yMMMEd")
	}
	index := func() int {
		x := day.Get()
		epoch := time.Date(2000, 1, 2, 0, 0, 0, 0, x.Location())
		switch o.Unit {
		case UnitWeek:
			// Rounded down, or two weeks around the epoch are one.
			return int(math.Floor(float64(days(epoch, x.AddDate(0, 0, -where().weekday(x)))) / 7))
		case UnitMonth:
			return monthIndex(x)
		case UnitYear:
			return x.Year()
		}
		return days(epoch, x)
	}
	step := func(n int) time.Time {
		at := day.Peek()
		switch o.Unit {
		case UnitWeek:
			return at.AddDate(0, 0, 7*n)
		case UnitMonth:
			return addMonths(at, n)
		case UnitYear:
			return withYearMonth(at, at.Year()+n, at.Month())
		}
		return at.AddDate(0, 0, n)
	}
	root := ui.Row().BaseStyle(line, s.Gap(8)).Style(start)
	move := func(to time.Time, event string) {
		if set(root, day, to) {
			kit.Log("DateNav", event)
		}
	}
	return root.Children(func() {
		button.IconButton(o.Previous, "chevron-left", func() { move(step(-1), "previous") })
		ui.Box().BaseStyle(middle, s.MinWidth(208)).Children(func() {
			kit.Slide(index, func(int) {
				shown := day.Peek()
				ui.Text(func() string { return title(shown) }).Style(bold, single)
			})
		})
		next := button.IconButton(o.Next, "chevron-right", func() { move(step(1), "next") })
		var back ui.Element
		back = button.Outline(o.Today, func() {
			if back.Focused() {
				// Today turns off under the focus.
				next.Focus(ui.FocusOptions{NoRing: !back.FocusVisible()})
			}
			move(onDay(c.Now(), day.Peek()), "today")
		}).Disabled(func() bool { return sameDay(day.Get(), now()) })
	})
}
