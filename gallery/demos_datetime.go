package gallery

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/datetime"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var datetimeEntries = []Entry{
	{491, "DatePicker", "datetime", "A field opening a calendar.", demoDatePicker},
	{492, "DateRangePicker", "datetime", "Two dates with the range shaded.", demoDateRangePicker},
	{493, "TimePicker", "datetime", "Hour and minute wheels.", demoTimePicker},
	{494, "DateTimePicker", "datetime", "A date and a time together.", demoDateTimePicker},
	{495, "MonthPicker", "datetime", "A grid of twelve months.", demoMonthPicker},
	{496, "YearPicker", "datetime", "Years by decade; decades slide.", demoYearPicker},
	{497, "WeekPicker", "datetime", "A calendar choosing whole weeks.", demoWeekPicker},
	{498, "QuarterPicker", "datetime", "Q1 to Q4 by year.", demoQuarterPicker},
	{499, "MonthCalendar", "datetime", "A month that slides as it changes.", demoMonthCalendar},
	{500, "MultiMonth", "datetime", "Two months side by side.", demoMultiMonth},
	{501, "RangeCalendar", "datetime", "A month previewing the range as you point.", demoRangeCalendar},
	{502, "MiniCalendar", "datetime", "A compact month with event dots.", demoMiniCalendar},
	{503, "AnalogClock", "datetime", "Hands that sweep.", demoAnalogClock},
	{504, "DigitalClock", "datetime", "Rolling digits; the colon blinks.", demoDigitalClock},
	{505, "WorldClock", "datetime", "Zones with their local times.", demoWorldClock},
	{506, "Stopwatch", "datetime", "Start, lap and reset.", demoStopwatch},
	{507, "Countdown", "datetime", "A ring counting down to zero.", demoCountdown},
	{508, "Pomodoro", "datetime", "Work and break in turn.", demoPomodoro},
	{509, "AlarmRow", "datetime", "Time, days and a switch.", demoAlarmRow},
	{510, "ZoneSelect", "datetime", "A searchable time zone select.", demoZoneSelect},
	{511, "RelativeDate", "datetime", "In N days, resolved to a date.", demoRelativeDate},
	{512, "PresetRange", "datetime", "Today, 7 days, 30 days or custom.", demoPresetRange},
	{513, "TimeRangeSlider", "datetime", "Two thumbs over a day.", demoTimeRangeSlider},
}

func init() { register(datetimeEntries...) }

// day is a fixed demo date, the same every day.
func day() *ui.Signal[time.Time] {
	return ui.NewSignal(time.Date(2026, 3, 12, 9, 30, 0, 0, time.Local))
}

// stamp writes a demo log line for a date.
func stamp(t time.Time) string { return t.Format("Jan 2, 2006 15:04") }

func demoDatePicker(log func(string)) {
	d := day()
	datetime.DatePicker("Due date", d).OnChange(func() { log(stamp(d.Peek())) })
}

func demoDateRangePicker(log func(string)) {
	from := day()
	to := ui.NewSignal(from.Peek().AddDate(0, 0, 4))
	datetime.DateRangePicker("Trip", from, to, datetime.DateRangePickerOptions{}).OnChange(func() { log(stamp(from.Peek()) + " to " + stamp(to.Peek())) })
}

func demoTimePicker(log func(string)) {
	d := day()
	datetime.TimePicker("Alarm", d, datetime.TimePickerOptions{}).OnChange(func() { log(d.Peek().Format("15:04")) })
}

func demoDateTimePicker(log func(string)) {
	d := day()
	datetime.DateTimePicker("Meeting", d, datetime.DateTimePickerOptions{}).OnChange(func() { log(stamp(d.Peek())) })
}

func demoMonthPicker(log func(string)) {
	d := day()
	datetime.MonthPicker(d, datetime.MonthPickerOptions{}).OnChange(func() { log(d.Peek().Format("January 2006")) })
}

func demoYearPicker(log func(string)) {
	d := day()
	datetime.YearPicker(d, datetime.YearPickerOptions{}).OnChange(func() { log(fmt.Sprint(d.Peek().Year())) })
}

func demoWeekPicker(log func(string)) {
	d := day()
	datetime.WeekPicker(d, datetime.WeekPickerOptions{}).OnChange(func() { log("week of " + d.Peek().Format("Jan 2")) })
}

func demoQuarterPicker(log func(string)) {
	d := day()
	datetime.QuarterPicker(d, datetime.QuarterPickerOptions{}).OnChange(func() {
		at := d.Peek()
		log(fmt.Sprintf("Q%d %d", (int(at.Month())-1)/3+1, at.Year()))
	})
}

func demoMonthCalendar(log func(string)) {
	d := day()
	datetime.MonthCalendar(d, datetime.MonthCalendarOptions{}).OnChange(func() { log(stamp(d.Peek())) })
}

func demoMultiMonth(log func(string)) {
	d := day()
	datetime.MultiMonth(d, datetime.MultiMonthOptions{}).OnChange(func() { log(stamp(d.Peek())) })
}

func demoRangeCalendar(log func(string)) {
	from := day()
	to := ui.NewSignal(from.Peek().AddDate(0, 0, 3))
	datetime.RangeCalendar(from, to, datetime.RangeCalendarOptions{}).OnChange(func() { log(stamp(from.Peek()) + " to " + stamp(to.Peek())) })
}

func demoMiniCalendar(log func(string)) {
	d := day()
	// The marks move with the chosen day.
	marks := func() []time.Time {
		at := d.Get()
		return []time.Time{at.AddDate(0, 0, 2), at.AddDate(0, 0, 5), at.AddDate(0, 0, -4)}
	}
	datetime.MiniCalendar(d, marks, datetime.MiniCalendarOptions{}).OnChange(func() { log(stamp(d.Peek())) })
}

func demoAnalogClock(log func(string)) {
	datetime.AnalogClock(datetime.AnalogClockOptions{})
}

func demoDigitalClock(log func(string)) {
	datetime.DigitalClock(datetime.DigitalClockOptions{Seconds: true})
}

func demoWorldClock(log func(string)) {
	ui.Column().Style(s.Width(360)).Children(func() {
		datetime.WorldClock([]datetime.Zone{{ID: "local", Name: "Local", Location: time.Local},
			{ID: "tokyo", Name: "Tokyo", Location: time.FixedZone("JST", 9*3600)},
			{ID: "reykjavik", Name: "Reykjavík", Location: time.FixedZone("GMT", 0)},
			{ID: "bogota", Name: "Bogotá", Location: time.FixedZone("COT", -5*3600)}}, datetime.WorldClockOptions{})
	})
}

func demoStopwatch(log func(string)) {
	datetime.Stopwatch(datetime.StopwatchOptions{}).OnChange(func() { log("changed") })
}

func demoCountdown(log func(string)) {
	datetime.Countdown(10*time.Second, datetime.CountdownOptions{}).OnChange(func() { log("changed") })
}

func demoPomodoro(log func(string)) {
	datetime.Pomodoro(datetime.PomodoroOptions{Work: 20 * time.Second, Break: 10 * time.Second}).OnChange(func() { log("changed") })
}

func demoAlarmRow(log func(string)) {
	days, on := ui.NewSignal([7]bool{false, true, true, true, true, true, false}), ui.NewSignal(true)
	at := func() time.Time { return time.Date(2026, 3, 12, 7, 0, 0, 0, time.Local) }
	ui.Column().Style(s.Width(480)).Children(func() {
		datetime.AlarmRow("Wake up", at, days, on, datetime.AlarmRowOptions{}).OnChange(func() {
			log(fmt.Sprintf("on %v, days %v", on.Peek(), days.Peek()))
		})
	})
}

func demoZoneSelect(log func(string)) {
	zone := ui.NewSignal("Europe/London")
	datetime.ZoneSelect("Time zone", zone, datetime.ZoneSelectOptions{}).OnChange(func() { log(zone.Peek()) })
}

func demoRelativeDate(log func(string)) {
	d := ui.NewSignal(ui.Current().Now())
	datetime.RelativeDate("Remind me", d, datetime.RelativeDateOptions{}).OnChange(func() { log(d.Peek().Format("Mon Jan 2")) })
}

func demoPresetRange(log func(string)) {
	now := ui.Current().Now()
	from, to := ui.NewSignal(now.AddDate(0, 0, -6)), ui.NewSignal(now)
	datetime.PresetRange("Period", from, to, datetime.PresetRangeOptions{}).OnChange(func() {
		log(from.Peek().Format("Jan 2") + " to " + to.Peek().Format("Jan 2"))
	})
}

func demoTimeRangeSlider(log func(string)) {
	from, to := ui.NewSignal(9*time.Hour), ui.NewSignal(17*time.Hour)
	ui.Column().Style(s.Width(440)).Children(func() {
		datetime.TimeRangeSlider("Open hours", from, to, datetime.TimeRangeSliderOptions{}).OnChange(func() {
			log(fmt.Sprintf("%v to %v", from.Peek(), to.Peek()))
		})
	})
}
