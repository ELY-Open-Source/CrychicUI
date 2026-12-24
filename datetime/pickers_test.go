package datetime

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
)

func TestDatePicker(t *testing.T) {
	date := ui.NewSignal(utc(2026, 3, 2, 14, 30))
	before := uitest.Baseline()
	tt, changes := open(t, 400, 500, func() ui.Element { return DatePicker("Due", date) })
	if !moving(tt) {
		t.Error("DatePicker did not rise in")
	}
	settles(t, tt, "DatePicker")
	click(t, tt, "Due")
	tt.Key(0, ui.KeySpace)
	settles(t, tt, "DatePicker open")
	click(t, tt, "March 20, 2026")
	if date.Peek() != utc(2026, 3, 20, 14, 30) {
		t.Errorf("date %v", date.Peek())
	}
	changed(t, changes, 1)
	uitest.Cues(t, before, sound.Select)
	outside(tt, date, utc(2026, 4, 5, 0, 0))
	find(t, tt, "4/5/2026")
	panics(t, "datetime: DatePicker needs a label and a date", func() { DatePicker("", date) })
}

func TestDateTimePicker(t *testing.T) {
	at := ui.NewSignal(utc(2026, 3, 2, 9, 30))
	before := uitest.Baseline()
	tt, changes := open(t, 500, 200, func() ui.Element { return DateTimePicker("Starts", at, DateTimePickerOptions{}) })
	settles(t, tt, "DateTimePicker")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if at.Peek().Hour() != 10 || at.Peek().Day() != 2 {
		t.Errorf("at %v", at.Peek())
	}
	uitest.Cues(t, before, sound.Select)
	changed(t, changes, 1)
	outside(tt, at, utc(2026, 4, 5, 9, 30))
	find(t, tt, "4/5/2026")
}

func TestTimePicker(t *testing.T) {
	at := ui.NewSignal(utc(2026, 3, 2, 9, 30))
	before := uitest.Baseline()
	tt, changes := open(t, 400, 300, func() ui.Element { return TimePicker("Alarm", at, TimePickerOptions{Step: 15}) })
	press := func(k ui.Key) {
		tt.Key(0, ui.KeyTab)
		tt.Key(0, k)
		tt.Frame()
		tt.Advance(time.Second)
	}
	press(ui.KeyDown)
	press(ui.KeyDown)
	if got := at.Peek(); got.Hour() != 10 || got.Minute() != 45 || got.Day() != 2 {
		t.Errorf("at %v", got)
	}
	uitest.Cues(t, before, sound.Tick, sound.Tick)
	changed(t, changes, 2)
	outside(tt, at, utc(2026, 3, 2, 6, 0))
	tt.Advance(time.Second)
	tt.Key(0, ui.KeyDown)
	if got := at.Peek(); got.Hour() != 6 || got.Minute() != 15 {
		t.Errorf("after a time set from outside, one step on: %v", got)
	}
	panics(t, "datetime: TimePicker needs a label, a time and a step dividing 60, not 7", func() {
		TimePicker("A", at, TimePickerOptions{Step: 7})
	})
}

func TestTimePickerHalves(t *testing.T) {
	at := ui.NewSignal(utc(2026, 3, 2, 12, 30))
	tt := show(t, 500, 300, func() { TimePicker("Alarm", at, TimePickerOptions{}) })
	tt.SetRegion(i18n.Region{Locale: "en-US", HourCycle: 12})
	tt.Frame()
	for range 3 {
		tt.Key(0, ui.KeyTab)
	}
	tt.Key(0, ui.KeyUp)
	if at.Peek().Hour() != 0 {
		t.Errorf("12:30 PM turned to AM is %v", at.Peek())
	}
	tt.SetRegion(i18n.Region{Locale: "en-GB", HourCycle: 24})
	tt.Frame()
	if tt.HasText("AM") {
		t.Error("a 24 hour region still shows AM")
	}
}

func TestMonthPicker(t *testing.T) {
	date := ui.NewSignal(utc(2026, 3, 31, 9, 0))
	before := uitest.Baseline()
	tt, changes := open(t, 400, 300, func() ui.Element { return MonthPicker(date, MonthPickerOptions{}) })
	click(t, tt, "Jun")
	if date.Peek() != utc(2026, 6, 30, 9, 0) {
		t.Fatalf("date %v", date.Peek())
	}
	click(t, tt, "Next year")
	settles(t, tt, "MonthPicker")
	find(t, tt, "2027")
	click(t, tt, "Feb")
	if date.Peek() != utc(2027, 2, 28, 9, 0) {
		t.Errorf("date %v", date.Peek())
	}
	uitest.Cues(t, before, sound.Select, sound.Tap, sound.Select)
	changed(t, changes, 2)
	outside(tt, date, utc(2027, 9, 1, 0, 0))
	if !tt.Checked("Sep") || tt.Checked("Feb") {
		t.Error("a month set from outside does not show")
	}
}

func TestYearPicker(t *testing.T) {
	date := ui.NewSignal(utc(2024, 2, 29, 9, 0))
	tt, changes := open(t, 400, 300, func() ui.Element { return YearPicker(date, YearPickerOptions{}) })
	find(t, tt, "2020 – 2029")
	click(t, tt, "2025")
	if date.Peek() != utc(2025, 2, 28, 9, 0) {
		t.Fatalf("date %v", date.Peek())
	}
	changed(t, changes, 1)
	click(t, tt, "Next decade")
	settles(t, tt, "YearPicker")
	find(t, tt, "2030 – 2039")
	outside(tt, date, utc(2033, 1, 1, 0, 0))
	if !tt.Checked("2033") {
		t.Error("a year set from outside does not show")
	}
}

func TestQuarterPicker(t *testing.T) {
	date := ui.NewSignal(utc(2026, 2, 14, 9, 0))
	before := uitest.Baseline()
	tt, changes := open(t, 400, 200, func() ui.Element { return QuarterPicker(date, QuarterPickerOptions{}) })
	click(t, tt, "Q3")
	if date.Peek() != utc(2026, 7, 1, 9, 0) {
		t.Errorf("date %v", date.Peek())
	}
	uitest.Cues(t, before, sound.Select)
	changed(t, changes, 1)
	outside(tt, date, utc(2026, 12, 1, 0, 0))
	if !tt.Checked("Q4") || tt.Checked("Q3") {
		t.Error("a quarter set from outside does not show")
	}
}
