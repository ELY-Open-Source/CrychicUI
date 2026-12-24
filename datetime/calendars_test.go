package datetime

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
)

func utc(y int, m time.Month, d, h, min int) time.Time {
	return time.Date(y, m, d, h, min, 0, 0, time.UTC)
}

func TestMonthCalendar(t *testing.T) {
	date := ui.NewSignal(utc(2026, 3, 31, 9, 15))
	before := uitest.Baseline()
	tt, changes := open(t, 400, 400, func() ui.Element { return MonthCalendar(date, MonthCalendarOptions{}) })
	find(t, tt, "March 2026")
	click(t, tt, "March 12, 2026")
	if date.Peek() != utc(2026, 3, 12, 9, 15) {
		t.Fatalf("date %v", date.Peek())
	}
	changed(t, changes, 1)
	click(t, tt, "March 12, 2026")
	changed(t, changes, 1)
	click(t, tt, "Next month")
	if !moving(tt) {
		t.Error("months do not slide")
	}
	settles(t, tt, "MonthCalendar slide")
	if !tt.HasText("April 2026") || tt.HasText("March 2026") {
		t.Fatalf("texts %q", tt.Texts())
	}
	click(t, tt, "April 30, 2026")
	tt.Key(0, ui.KeyPageDown)
	tt.Frame()
	settles(t, tt, "MonthCalendar page")
	find(t, tt, "May 2026")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if at := date.Peek(); at.Month() != time.May || at.Day() != 30 {
		t.Errorf("Enter picked %v", at)
	}
	uitest.Cues(t, before, sound.Select, sound.Select, sound.Tap, sound.Select, sound.Select)
	changed(t, changes, 3)
	outside(tt, date, utc(2026, 5, 6, 0, 0))
	if !tt.Checked("May 6, 2026") || tt.Checked("May 30, 2026") {
		t.Error("a date set from outside does not show")
	}
	changed(t, changes, 3)
	panics(t, "datetime: MonthCalendar needs a date", func() { MonthCalendar(nil, MonthCalendarOptions{}) })
}

func TestCalendarKeys(t *testing.T) {
	date := ui.NewSignal(utc(2026, 3, 11, 0, 0))
	tt := show(t, 400, 400, func() { MonthCalendar(date, MonthCalendarOptions{}) })
	for range 3 {
		tt.Key(0, ui.KeyTab)
	}
	for _, c := range []struct {
		key ui.Key
		rtl bool
		day int
	}{{ui.KeyRight, false, 12}, {ui.KeyLeft, false, 11}, {ui.KeyDown, false, 18}, {ui.KeyUp, false, 11},
		{ui.KeyRight, true, 10}, {ui.KeyLeft, true, 11}} {
		tt.SetDirection(ui.LeftToRight)
		if c.rtl {
			tt.SetDirection(ui.RightToLeft)
		}
		tt.Key(0, c.key)
		tt.Key(0, ui.KeySpace)
		if got := date.Peek().Day(); got != c.day {
			t.Errorf("%v, right to left %v: day %d, want %d", c.key, c.rtl, got, c.day)
		}
	}
}

func TestCalendarFollowsTheRegion(t *testing.T) {
	date := ui.NewSignal(utc(2026, 3, 11, 0, 0))
	tt := show(t, 400, 400, func() { MonthCalendar(date, MonthCalendarOptions{}) })
	for _, first := range []time.Weekday{time.Monday, time.Sunday} {
		tt.SetRegion(i18n.Region{Locale: "en-US", FirstWeekday: first, HourCycle: 12})
		tt.Frame()
		sunday, monday := find(t, tt, "March 15, 2026"), find(t, tt, "March 9, 2026")
		if (monday.X < sunday.X) != (first == time.Monday) {
			t.Errorf("weeks from %v: Monday at %v, Sunday at %v", first, monday, sunday)
		}
	}
}

func TestCalendarAtAnotherSpacing(t *testing.T) {
	date := ui.NewSignal(utc(2026, 3, 11, 0, 0))
	tt := show(t, 600, 600, func() {
		c := ui.Current()
		ui.Button("Roomy").OnClick(func() {
			th := *ui.LightTheme()
			th.Spacing = 6
			c.SetTheme(&th)
		})
		MonthCalendar(date, MonthCalendarOptions{})
	})
	if r := find(t, tt, "March 12, 2026"); r.W != 32 || r.H != 28 {
		t.Errorf("a day is %v", r)
	}
	click(t, tt, "Roomy")
	settles(t, tt, "MonthCalendar respaced")
	if r := find(t, tt, "March 12, 2026"); r.W != 48 || r.H != 42 {
		t.Errorf("a day at spacing 6 is %v", r)
	}
}

// cellInk sums a day cell's distance from the background.
func cellInk(t *testing.T, tt *ui.Tester, day string) int {
	t.Helper()
	r := find(t, tt, day)
	th := ui.LightTheme()
	bg, img, n := th.Resolve(th.Background), tt.Image(), 0
	for y := int(r.Y) + 2; y < int(r.Y+r.H)-2; y++ {
		for x := int(r.X) + 2; x < int(r.X+r.W)-2; x++ {
			p := img.RGBAAt(x, y)
			n += abs(int(p.R)-int(bg.R)) + abs(int(p.G)-int(bg.G)) + abs(int(p.B)-int(bg.B))
		}
	}
	return n
}

func TestMultiMonth(t *testing.T) {
	date := ui.NewSignal(utc(2026, 3, 10, 8, 0))
	before := uitest.Baseline()
	tt, changes := open(t, 800, 400, func() ui.Element { return MultiMonth(date, MultiMonthOptions{}) })
	find(t, tt, "March 2026 – April 2026")
	click(t, tt, "April 20, 2026")
	if date.Peek() != utc(2026, 4, 20, 8, 0) {
		t.Fatalf("date %v", date.Peek())
	}
	changed(t, changes, 1)
	click(t, tt, "Next month")
	settles(t, tt, "MultiMonth")
	find(t, tt, "April 2026 – May 2026")
	uitest.Cues(t, before, sound.Select, sound.Tap)
	outside(tt, date, utc(2026, 5, 12, 0, 0))
	if !tt.Checked("May 12, 2026") {
		t.Error("a date set from outside does not show")
	}
	click(t, tt, "May 13, 2026")
	tt.Key(0, ui.KeyPageDown)
	settles(t, tt, "MultiMonth keys")
	find(t, tt, "May 2026 – June 2026")
	tt.Key(0, ui.KeyPageUp)
	tt.Key(0, ui.KeyPageUp)
	settles(t, tt, "MultiMonth keys back")
	find(t, tt, "April 2026 – May 2026")
}

func TestRangeCalendar(t *testing.T) {
	from, to := ui.NewSignal(utc(2026, 3, 10, 18, 0)), ui.NewSignal(utc(2026, 3, 11, 9, 0))
	before := uitest.Baseline()
	tt, changes := open(t, 400, 400, func() ui.Element { return RangeCalendar(from, to, RangeCalendarOptions{}) })
	plain := cellInk(t, tt, "March 25, 2026")
	click(t, tt, "March 12, 2026")
	if err := tt.Hover("March 15, 2026"); err != nil {
		t.Fatal(err)
	}
	settles(t, tt, "RangeCalendar preview")
	if cellInk(t, tt, "March 13, 2026") <= plain {
		t.Error("no preview band while picking")
	}
	click(t, tt, "March 15, 2026")
	if !sameDay(from.Peek(), utc(2026, 3, 12, 0, 0)) || !sameDay(to.Peek(), utc(2026, 3, 15, 0, 0)) {
		t.Fatalf("range %v to %v", from.Peek(), to.Peek())
	}
	if from.Peek().Hour() != 18 || to.Peek().Hour() != 9 {
		t.Errorf("times of day lost: %v, %v", from.Peek(), to.Peek())
	}
	click(t, tt, "March 20, 2026")
	click(t, tt, "March 18, 2026")
	if from.Peek().Day() != 18 || to.Peek().Day() != 20 {
		t.Errorf("reversed pick gave %v to %v", from.Peek(), to.Peek())
	}
	uitest.Cues(t, before, sound.Select, sound.Select, sound.Select, sound.Select)
	changed(t, changes, 4)
	outside(tt, to, utc(2026, 3, 24, 0, 0))
	if !tt.Checked("March 24, 2026") || tt.Checked("March 20, 2026") {
		t.Error("an end set from outside does not show")
	}
	const bad = "datetime: RangeCalendar needs a start on or before its end"
	panics(t, bad, func() { RangeCalendar(from, ui.NewSignal(from.Peek().AddDate(0, 0, -5)), RangeCalendarOptions{}) })
	uitest.Panics(t, bad, func() { to.Set(utc(2026, 3, 1, 0, 0)) })
}

func TestRangeCalendarForgetsTheHover(t *testing.T) {
	from, to := ui.NewSignal(utc(2026, 3, 10, 0, 0)), ui.NewSignal(utc(2026, 3, 10, 0, 0))
	tt := show(t, 400, 400, func() { RangeCalendar(from, to, RangeCalendarOptions{}) })
	click(t, tt, "March 12, 2026")
	if err := tt.Hover("March 17, 2026"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyPageDown)
	tt.MoveTo(ui.Point{X: 399, Y: 399})
	settles(t, tt, "RangeCalendar paged")
	if tt.Checked("March 17, 2026") {
		t.Error("the preview stayed on a day the pointer left")
	}
}

func TestMiniCalendarDots(t *testing.T) {
	date, marks := ui.NewSignal(utc(2026, 3, 2, 0, 0)), ui.NewSignalFunc([]time.Time{utc(2026, 3, 18, 0, 0)}, nil)
	tt, changes := open(t, 300, 300, func() ui.Element { return MiniCalendar(date, marks, MiniCalendarOptions{}) })
	settles(t, tt, "MiniCalendar")
	if cellInk(t, tt, "March 18, 2026") <= cellInk(t, tt, "March 19, 2026") {
		t.Error("marked day has no dot")
	}
	th := ui.LightTheme()
	// The dot sits on the cell's lower edge.
	dotted := func(day string) bool {
		r := find(t, tt, day)
		return tally(tt, ui.Rect{X: r.X, Y: r.Y + r.H/2, W: r.W, H: r.H/2 + 2}, th.Resolve(th.Accent)) > 0
	}
	if !dotted("March 18, 2026") || dotted("March 25, 2026") {
		t.Error("the dot is not on the marked day alone")
	}
	outside(tt, marks, []time.Time{utc(2026, 3, 25, 0, 0)})
	settles(t, tt, "MiniCalendar marks")
	if dotted("March 18, 2026") || !dotted("March 25, 2026") {
		t.Error("the dot did not follow the marks")
	}
	click(t, tt, "March 18, 2026")
	if date.Peek().Day() != 18 {
		t.Errorf("date %v", date.Peek())
	}
	changed(t, changes, 1)
	outside(tt, date, utc(2026, 3, 5, 0, 0))
	if !tt.Checked("March 5, 2026") {
		t.Error("a date set from outside does not show")
	}
}

func TestWeekPicker(t *testing.T) {
	week := ui.NewSignal(utc(2026, 3, 2, 0, 0))
	tt, changes := open(t, 400, 400, func() ui.Element { return WeekPicker(week, WeekPickerOptions{}) })
	tt.SetRegion(i18n.Region{Locale: "en-US", FirstWeekday: time.Sunday, HourCycle: 12})
	tt.Frame()
	click(t, tt, "March 12, 2026")
	if week.Peek() != utc(2026, 3, 8, 0, 0) {
		t.Errorf("week %v", week.Peek())
	}
	changed(t, changes, 1)
	outside(tt, week, utc(2026, 3, 15, 0, 0))
	if !tt.Checked("March 21, 2026") || tt.Checked("March 14, 2026") {
		t.Error("a week set from outside does not show")
	}
	settles(t, tt, "WeekPicker")
	plain := cellInk(t, tt, "March 25, 2026")
	if err := tt.Hover("March 24, 2026"); err != nil {
		t.Fatal(err)
	}
	settles(t, tt, "WeekPicker hover")
	if cellInk(t, tt, "March 25, 2026") <= plain {
		t.Error("the week under the pointer has no band")
	}
}

func TestDateRangePicker(t *testing.T) {
	from, to := ui.NewSignal(utc(2026, 3, 2, 0, 0)), ui.NewSignal(utc(2026, 3, 2, 0, 0))
	before := uitest.Baseline()
	tt, changes := open(t, 500, 500, func() ui.Element { return DateRangePicker("Trip", from, to, DateRangePickerOptions{}) })
	find(t, tt, "Mar 2, 2026 – Mar 2, 2026")
	click(t, tt, "Trip")
	settles(t, tt, "DateRangePicker open")
	click(t, tt, "March 5, 2026")
	click(t, tt, "March 9, 2026")
	if from.Peek().Day() != 5 || to.Peek().Day() != 9 {
		t.Fatalf("range %v to %v", from.Peek(), to.Peek())
	}
	changed(t, changes, 2)
	find(t, tt, "Mar 5, 2026 – Mar 9, 2026")
	uitest.Cues(t, before, sound.Open, sound.Select, sound.Select)
	outside(tt, to, utc(2026, 3, 11, 0, 0))
	find(t, tt, "Mar 5, 2026 – Mar 11, 2026")
}
