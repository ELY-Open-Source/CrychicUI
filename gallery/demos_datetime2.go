package gallery

import (
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/datetime"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var datetimeEntries2 = []Entry{
	{514, "TimeAgo", "datetime", "How long ago, kept current.", demoTimeAgo},
	{515, "Agenda", "datetime", "Events listed under their days.", demoAgenda},
	{516, "DatePill", "datetime", "Weekday and day in a pill.", demoDatePill},
	{517, "BirthdayPicker", "datetime", "Day, month and year selects.", demoBirthdayPicker},
	{518, "DateWheel", "datetime", "Three wheels that snap.", demoDateWheel},
	{519, "Recurrence", "datetime", "Repeat every n units, in words.", demoRecurrence},
	{520, "BusinessHours", "datetime", "Opening times for each weekday.", demoBusinessHours},
	{521, "HolidayList", "datetime", "Dated rows; today is marked.", demoHolidayList},
	{522, "Age", "datetime", "Whole years since a birth date.", demoAge},
	{523, "MoonPhase", "datetime", "The moon as lit on a date.", demoMoonPhase},
	{524, "SunArc", "datetime", "The sun between sunrise and sunset.", demoSunArc},
	{525, "DayProgress", "datetime", "How much of today has gone.", demoDayProgress},
	{526, "WeekStrip", "datetime", "Days of a week; the mark slides.", demoWeekStrip},
	{527, "DueChip", "datetime", "A due date tinted by nearness.", demoDueChip},
	{528, "DeadlineBadge", "datetime", "Overdue, today or days left.", demoDeadlineBadge},
	{529, "CronField", "datetime", "Five cron fields with a summary.", demoCronField},
	{530, "DateNav", "datetime", "Previous, today and next.", demoDateNav},
	{531, "TimeSlots", "datetime", "A day's free slots as chips.", demoTimeSlots},
	{532, "DurationPicker", "datetime", "Hours and minutes steppers.", demoDurationPicker},
	{533, "FiscalYear", "datetime", "Quarter bars filling with time.", demoFiscalYear},
	{534, "CalendarHeat", "datetime", "Day cells shaded by counts.", demoCalendarHeat},
	{535, "DateBadge", "datetime", "A calendar leaf that flips.", demoDateBadge},
}

func init() { register(datetimeEntries2...) }

// dated is a time that never changes.
func dated(at time.Time) func() time.Time { return func() time.Time { return at } }

// stepped is a view beside a button moving its day.
func stepped(gap float32, label string, days int, log func(string), view func(day func() time.Time)) {
	d := day()
	ui.Row().Style(s.Gap(gap), s.Align(s.Center)).Children(func() {
		view(d.Get)
		button.Outline(label, func() {
			d.Set(d.Peek().AddDate(0, 0, days))
			log(stamp(d.Peek()))
		})
	})
}

func demoTimeAgo(log func(string)) {
	opened := ui.Current().Now()
	ui.Column().Style(s.Gap(8)).Children(func() {
		for _, ago := range []time.Duration{20 * time.Second, 7 * time.Minute, 3 * time.Hour, 50 * time.Hour} {
			datetime.TimeAgo(dated(opened.Add(-ago)), datetime.TimeAgoOptions{})
		}
	})
}

func demoAgenda(log func(string)) {
	d, picked := day().Peek(), ui.NewSignal("")
	events := []datetime.Event{{ID: "standup", Title: "Standup", Start: d, End: d.Add(15 * time.Minute)},
		{ID: "review", Title: "Design review", Start: d.Add(4 * time.Hour), End: d.Add(5 * time.Hour)},
		{ID: "retro", Title: "Retro", Start: d.AddDate(0, 0, 1), End: d.AddDate(0, 0, 1).Add(time.Hour)}}
	ui.Column().Style(s.Width(420)).Children(func() {
		datetime.Agenda("This week", events, picked, datetime.AgendaOptions{}).OnChange(func() {
			i := slices.IndexFunc(events, func(e datetime.Event) bool { return e.ID == picked.Peek() })
			log("picked: " + events[i].Title)
		})
	})
}

func demoDatePill(log func(string)) {
	stepped(8, "Next day", 1, log, func(day func() time.Time) { datetime.DatePill(day) })
}

func demoBirthdayPicker(log func(string)) {
	d := ui.NewSignal(time.Date(1994, 5, 17, 0, 0, 0, 0, time.Local))
	datetime.BirthdayPicker("Birthday", d, datetime.BirthdayPickerOptions{}).OnChange(func() { log(d.Peek().Format("Jan 2, 2006")) })
}

func demoDateWheel(log func(string)) {
	d := day()
	datetime.DateWheel("Date", d, datetime.DateWheelOptions{}).OnChange(func() { log(d.Peek().Format("Jan 2, 2006")) })
}

func demoRecurrence(log func(string)) {
	rule := ui.NewSignal(datetime.Rule{Every: 2, Unit: datetime.UnitWeek, Days: [7]bool{1: true, 3: true}})
	datetime.Recurrence("Repeat", rule, datetime.RecurrenceOptions{}).OnChange(func() {
		log(fmt.Sprintf("every %d, unit %d", rule.Peek().Every, rule.Peek().Unit))
	})
}

func demoBusinessHours(log func(string)) {
	var hours [7]datetime.Hours
	for d := 1; d <= 5; d++ {
		hours[d] = datetime.Hours{Open: true, From: 9 * time.Hour, To: 17 * time.Hour}
	}
	week := ui.NewSignal(hours)
	ui.Column().Style(s.Width(520)).Children(func() {
		datetime.BusinessHours("Opening hours", week, datetime.BusinessHoursOptions{}).OnChange(func() {
			open := 0
			for _, h := range week.Peek() {
				if h.Open {
					open++
				}
			}
			log(fmt.Sprintf("%d days open", open))
		})
	})
}

func demoHolidayList(log func(string)) {
	now := ui.Current().Now()
	ui.Column().Style(s.Width(420)).Children(func() {
		datetime.HolidayList("Holidays", []datetime.Holiday{{ID: "founders", Name: "Founders' Day", Date: now.AddDate(0, 0, -12)},
			{ID: "picnic", Name: "Team picnic", Date: now},
			{ID: "winter", Name: "Winter break", Date: now.AddDate(0, 0, 40)}}, datetime.HolidayListOptions{})
	})
}

func demoAge(log func(string)) {
	datetime.Age(dated(time.Date(1994, 5, 17, 0, 0, 0, 0, time.Local)), datetime.AgeOptions{})
}

func demoMoonPhase(log func(string)) {
	stepped(12, "Next week", 7, log, func(day func() time.Time) { datetime.MoonPhase(day, datetime.MoonPhaseOptions{}) })
}

func demoSunArc(log func(string)) {
	now := ui.Current().Now()
	dawn := time.Date(now.Year(), now.Month(), now.Day(), 6, 30, 0, 0, now.Location())
	ui.Column().Style(s.Width(360)).Children(func() {
		datetime.SunArc(dated(dawn), dated(dawn.Add(12*time.Hour+15*time.Minute)))
	})
}

func demoDayProgress(log func(string)) {
	ui.Column().Style(s.Width(360)).Children(func() { datetime.DayProgress("Today", datetime.DayProgressOptions{}) })
}

func demoWeekStrip(log func(string)) {
	d := day()
	datetime.WeekStrip("Week", d).OnChange(func() { log(stamp(d.Peek())) })
}

func demoDueChip(log func(string)) {
	now := ui.Current().Now()
	ui.Row().Style(s.Gap(8)).Children(func() {
		for _, n := range []int{-2, 1, 9} {
			datetime.DueChip(dated(now.AddDate(0, 0, n)), datetime.DueChipOptions{})
		}
	})
}

func demoDeadlineBadge(log func(string)) {
	now := ui.Current().Now()
	ui.Row().Style(s.Gap(8)).Children(func() {
		for _, n := range []int{-1, 0, 3} {
			datetime.DeadlineBadge(dated(now.AddDate(0, 0, n)), datetime.DeadlineBadgeOptions{})
		}
	})
}

func demoCronField(log func(string)) {
	fields := ui.NewSignal([5]string{"30", "9", "*", "*", "1-5"})
	datetime.CronField("Schedule", fields, datetime.CronFieldOptions{}).OnChange(func() {
		f := fields.Peek()
		log(fmt.Sprintf("edited: %d chars", len(f[0]+f[1]+f[2]+f[3]+f[4])))
	})
}

func demoDateNav(log func(string)) {
	d := day()
	datetime.DateNav(d, datetime.DateNavOptions{Unit: datetime.UnitWeek}).OnChange(func() { log(stamp(d.Peek())) })
}

func demoTimeSlots(log func(string)) {
	d, picked := day().Peek(), ui.NewSignal(time.Time{})
	start := time.Date(d.Year(), d.Month(), d.Day(), 9, 0, 0, 0, d.Location())
	var slots []time.Time
	for i := range 8 {
		slots = append(slots, start.Add(time.Duration(i)*30*time.Minute))
	}
	ui.Column().Style(s.Width(420)).Children(func() {
		datetime.TimeSlots("Slots", slots, []time.Time{slots[2], slots[5]}, picked).OnChange(func() { log(stamp(picked.Peek())) })
	})
}

func demoDurationPicker(log func(string)) {
	d := ui.NewSignal(90 * time.Minute)
	datetime.DurationPicker("Length", d, datetime.DurationPickerOptions{}).OnChange(func() { log(d.Peek().String()) })
}

func demoFiscalYear(log func(string)) {
	now := ui.Current().Now()
	ui.Column().Style(s.Width(420)).Children(func() {
		datetime.FiscalYear("FY "+fmt.Sprint(now.Year()), dated(time.Date(now.Year(), 1, 1, 0, 0, 0, 0, now.Location())),
			datetime.FiscalYearOptions{})
	})
}

func demoCalendarHeat(log func(string)) {
	counts := make([]int, 26*7)
	for i := range counts {
		counts[i] = (i*7 + i/5*3) % 6
	}
	datetime.CalendarHeat("Commits", dated(day().Peek().AddDate(0, 0, -len(counts)+1)), counts, datetime.CalendarHeatOptions{})
}

func demoDateBadge(log func(string)) {
	stepped(12, "Next day", 1, log, func(day func() time.Time) { datetime.DateBadge(day) })
}
