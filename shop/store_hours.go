package shop

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DayHours is one weekday, Sunday first; empty Open means shut.
type DayHours struct {
	Day, Open, Close string
}

// StoreHoursOptions word the card; Opens takes day and time.
type StoreHoursOptions struct{ Title, Open, Closed, Shut, Closes, Opens string }

var (
	hoursPill = s.Of(row, s.Gap(6), s.Padding(4, 10))
	hoursRow  = s.Of(row, s.Gap(8), s.Padding(6, 8))
)

// StoreHours shows open now, the next change and the week.
func StoreHours[V ui.ListValue[DayHours]](now func() time.Time, hours V, o StoreHoursOptions) ui.Element {
	refuse := func(n int) { panic(fmt.Sprintf("shop: StoreHours needs seven days and the time, got %d days", n)) }
	read := kit.List[DayHours](hours)
	if read == nil || now == nil {
		refuse(0)
	}
	def(&o.Title, "Store hours")
	def(&o.Open, "Open now")
	def(&o.Closed, "Closed now")
	def(&o.Shut, "Closed")
	def(&o.Closes, "Closes at %s")
	def(&o.Opens, "Opens %s at %s")
	week := ui.NewMemoFunc(func() []DayHours {
		all := read()
		if len(all) != 7 || now().IsZero() {
			refuse(len(all))
		}
		checkHours(all)
		return all
	}, nil)
	open := func() bool {
		on, _ := openAt(week.Get(), now())
		return on
	}
	change := func() string {
		on, next := openAt(week.Get(), now())
		switch {
		case next == "":
			return ""
		case on:
			return fmt.Sprintf(o.Closes, next)
		}
		return fmt.Sprintf(o.Opens, week.Get()[nextDay(week.Get(), now())].Day, next)
	}
	ink := pick(open, s.Palette.Success, s.Palette.Danger)
	return card(8, s.Gap(12), s.Padding(12)).Role(ui.RoleGroup).Children(func() {
		ui.Row().BaseStyle(row, s.Gap(10)).Style(filled).Children(func() {
			tile(10, round(), s.Background(s.Palette.Surface), muted).Children(func() { glyph("store", 18) })
			ui.Column().BaseStyle(s.Gap(2)).Style(rest).Children(func() {
				ui.Text(o.Title).Style(bold, line)
				when(change, func() { kit.Muted(change).Style(size(0.75)) })
			})
			state := ui.Row().BaseStyle(hoursPill).Style(kept, pill, eased, s.TextColor(ink), s.Background(func() s.Color { return ink().Alpha(0.12) }))
			kit.Arrive(state, kit.From{Scale: 0.8, Fade: 1}, 150*time.Millisecond).Children(func() {
				ui.Box().BaseStyle(s.Size(8, 8)).Style(pill, s.Background(ink))
				ui.Text(pick(open, o.Open, o.Closed)).Style(size(0.8), bold, kept)
			})
		})
		ui.Column().BaseStyle(s.Gap(2)).Style(filled).Children(func() {
			stagger := kit.Stagger()
			for i := range 7 {
				day := func() DayHours { return week.Get()[i] }
				today := func() bool { return int(now().Weekday()) == i }
				shut := func() bool { return day().Open == "" && !today() }
				line := ui.Row().BaseStyle(hoursRow).Style(filled, s.Radius(kit.Space(1.5)), s.When(today, s.Background(s.Palette.Accent.Alpha(0.08))))
				stagger(line).Children(func() {
					ui.Text(func() string { return day().Day }).Style(size(0.85), rest, s.When(shut, muted),
						s.When(today, bold, s.TextColor(s.Palette.Accent)))
					kit.Numeric(func() string {
						if day().Open == "" {
							return o.Shut
						}
						return day().Open + "–" + day().Close
					}).Style(size(0.85), kept, s.When(shut, muted), s.When(today, bold))
				})
			}
		})
	})
}

// checkHours panics on half-set or overlapping days.
func checkHours(hours []DayHours) {
	for _, day := range hours {
		if day.Day == "" || (day.Open == "") != (day.Close == "") {
			panic(fmt.Sprintf("shop: StoreHours day %q needs a name and both times or neither", day.Day))
		}
		if day.Open != "" {
			clockMinutes(day.Open)
			clockMinutes(day.Close)
		}
	}
	for i, day := range hours {
		next := hours[(i+1)%7]
		if day.Open != "" && next.Open != "" && clockMinutes(day.Open) > clockMinutes(day.Close) &&
			clockMinutes(next.Open) <= clockMinutes(day.Close) {
			panic(fmt.Sprintf("shop: StoreHours %q runs past %q opening", day.Day, next.Day))
		}
	}
}

func clockMinutes(value string) int {
	parsed, err := time.Parse("15:04", value)
	if err != nil {
		panic(fmt.Sprintf("shop: StoreHours needs HH:MM times, got %q", value))
	}
	return parsed.Hour()*60 + parsed.Minute()
}

// openAt reports whether it is open and the next change.
func openAt(hours []DayHours, now time.Time) (bool, string) {
	minute := now.Hour()*60 + now.Minute()
	wd := int(now.Weekday())
	today, previous := hours[wd], hours[(wd+6)%7]
	if previous.Open != "" {
		if start, end := clockMinutes(previous.Open), clockMinutes(previous.Close); start > end && minute < end {
			return true, previous.Close
		}
	}
	if today.Open != "" {
		start, end := clockMinutes(today.Open), clockMinutes(today.Close)
		if minute >= start && (start > end || minute < end) {
			return true, today.Close
		}
	}
	if d := nextDay(hours, now); d >= 0 {
		return false, hours[d].Open
	}
	return false, ""
}

// nextDay is the next opening weekday, -1 if never open.
func nextDay(hours []DayHours, now time.Time) int {
	wd := int(now.Weekday())
	if today := hours[wd]; today.Open != "" && now.Hour()*60+now.Minute() < clockMinutes(today.Open) {
		return wd
	}
	for d := 1; d <= 7; d++ {
		if hours[(wd+d)%7].Open != "" {
			return (wd + d) % 7
		}
	}
	return -1
}
