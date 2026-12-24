package schedule

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// YearViewOptions name the months and weekdays; Now overrides the clock.
type YearViewOptions struct {
	Weekdays [7]string
	Months   [12]string
	Now      func() time.Time
}

var (
	monthBase = s.Of(s.Gap(4), s.Padding(8))
	cellBase  = s.Of(centered, s.Height(16))
)

// YearView shows twelve mini months; today is ringed.
func YearView[V ui.FloatValue](year V, o YearViewOptions) ui.Element {
	read := whole(year)
	at := ui.NewMemo(func() int {
		v := read()
		if v < 1 {
			panic("schedule: YearView needs a year")
		}
		return v
	})
	if o.Weekdays == [7]string{} {
		o.Weekdays = [7]string{"S", "M", "T", "W", "T", "F", "S"}
	}
	if o.Months == [12]string{} {
		o.Months = [12]string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}
	}
	now := clock(o.Now, nextDay)
	return ui.Box().BaseStyle(s.Gap(6)).Style(filled, s.Columns(s.Repeat(4, s.Fr(1)))).Role(ui.RoleGroup).Children(func() {
		arrive := kit.Stagger()
		for month := time.January; month <= time.December; month++ {
			current := func() bool { return now().Year() == at.Get() && now().Month() == month }
			arrive(kit.Card().BaseStyle(monthBase)).Children(func() {
				ui.Text(o.Months[month-1]).Style(rem(0.75), bold, s.TextColor(pick(current, s.Palette.Accent, s.Palette.Text)))
				ui.Box().Style(filled, seven).Children(func() {
					for _, day := range o.Weekdays {
						ui.Box().BaseStyle(cellBase).Children(func() { kit.Muted(day).Style(rem(0.5), bold) })
					}
					ui.DynamicOn(at.Get, func(year int) {
						yearDays(year, month, func(day int) bool { return current() && now().Day() == day })
					})
				})
			})
		}
	})
}

// yearDays are a mini month's cells.
func yearDays(year int, month time.Month, today func(day int) bool) {
	first := int(time.Date(year, month, 1, 0, 0, 0, 0, time.UTC).Weekday())
	for range first {
		ui.Box().BaseStyle(cellBase)
	}
	for day := 1; day <= time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day(); day++ {
		on, ink := func() bool { return today(day) }, s.Palette.Text
		if at := (first + day - 1) % 7; at == 0 || at == 6 {
			ink = s.Palette.TextMuted
		}
		ui.Box().BaseStyle(cellBase).Children(func() {
			ui.Box().BaseStyle(centered, s.Size(16)).Style(round, s.When(on, s.Background(s.Palette.Accent))).Children(func() {
				ui.Text(fmt.Sprint(day)).Style(rem(0.5), s.TextColor(pick(on, s.Palette.AccentText, ink)))
			})
		})
	}
}
