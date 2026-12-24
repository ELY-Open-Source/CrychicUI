package datetime

import (
	"fmt"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
)

func local(y int, m time.Month, d, h, min int) time.Time {
	return time.Date(y, m, d, h, min, 0, 0, time.Local)
}

func TestAgenda(t *testing.T) {
	day := local(2026, 3, 4, 9, 0)
	events := ui.NewSignalFunc([]Event{{"standup", "Standup", day, day.Add(15 * time.Minute)},
		{"review", "Review", day.Add(5 * time.Hour), day.Add(6 * time.Hour)},
		{"retro", "Retro", day.AddDate(0, 0, 1), day.AddDate(0, 0, 1).Add(time.Hour)}}, nil)
	picked := ui.NewSignal("")
	tt, changes := open(t, 500, 400, func() ui.Element { return Agenda("Week", events, picked, AgendaOptions{}) })
	if !tt.HasText("Wed, Mar 4, 2026") || !tt.HasText("Thu, Mar 5, 2026") {
		t.Fatalf("day headers %q", tt.Texts())
	}
	before := uitest.Baseline()
	click(t, tt, "Review")
	if picked.Peek() != "review" {
		t.Errorf("picked %q", picked.Peek())
	}
	changed(t, changes, 1)
	uitest.Cues(t, before, sound.Tap)
	outside(tt, picked, "standup")
	if !tt.Checked("Standup") || tt.Checked("Review") {
		t.Error("a pick set from outside does not show")
	}
	settles(t, tt, "Agenda picked")
	outside(tt, events, events.Peek()[:2])
	if !moving(tt) {
		t.Error("removed row did not transition out")
	}
	settles(t, tt, "Agenda")
	if tt.HasText("Retro") || tt.HasText("Thu, Mar 5, 2026") {
		t.Errorf("removed event still shows: %q", tt.Texts())
	}
	const bad = "datetime: Agenda needs a label and a pick of -1 or an event index"
	uitest.Panics(t, bad, func() { picked.Set("retro") })
	outside(tt, picked, "")
	outside(tt, events, nil)
	if !tt.HasText("Nothing scheduled") {
		t.Errorf("empty %q", tt.Texts())
	}
	twin := Event{"a", "Sync", day, day.Add(2 * time.Hour)}
	twins := []Event{{"c", "Sync", day, day.Add(time.Hour)}, twin, {"b", "Sync", day, day.Add(2 * time.Hour)}}
	tw := show(t, 500, 300, func() { Agenda("Twins", twins, ui.NewSignal(""), AgendaOptions{}) })
	tw.Advance(time.Second)
	if n := len(tw.Texts()); n < 7 {
		t.Errorf("twin events: %d texts %q", n, tw.Texts())
	}
	panics(t, `datetime: Agenda "x" duplicate key a (keys must be unique)`, func() {
		Agenda("x", []Event{twin, twin}, ui.NewSignal(""), AgendaOptions{})
	})
	panics(t, "datetime: Agenda event 1 needs a title, an end after its start and sorted order", func() {
		Agenda("x", []Event{{"b", "B", day.Add(time.Hour), day.Add(time.Hour)}, {"a", "A", day, day}}, ui.NewSignal(""), AgendaOptions{})
	})
}

func TestBirthdayPickerClamps(t *testing.T) {
	last := started.Year()
	date := ui.NewSignal(local(1960, 1, 31, 8, 0))
	tt, changes := open(t, 600, 500, func() ui.Element { return BirthdayPicker("Birthday", date, BirthdayPickerOptions{}) })
	before := uitest.Baseline()
	click(t, tt, "Month")
	click(t, tt, "February")
	if !date.Peek().Equal(local(1960, 2, 29, 8, 0)) {
		t.Errorf("date %v", date.Peek())
	}
	changed(t, changes, 1)
	uitest.Cues(t, before, sound.Select)
	settles(t, tt, "BirthdayPicker")
	click(t, tt, "Day")
	settles(t, tt, "BirthdayPicker days")
	if tt.HasText("31") || !tt.HasText("29") {
		t.Errorf("February offers %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	settles(t, tt, "BirthdayPicker closed")
	outside(tt, date, local(1961, 3, 31, 0, 0))
	find(t, tt, "31")
	outside(tt, date, local(1962, 2, 10, 0, 0))
	for _, want := range []string{"10", "February", "1962"} {
		find(t, tt, want)
	}
	panics(t, fmt.Sprintf(`datetime: BirthdayPicker "x" needs a date from %d to %d`, last-119, last), func() {
		BirthdayPicker("x", ui.NewSignal(local(1800, 1, 1, 0, 0)), BirthdayPickerOptions{})
	})
}

func TestDateWheelClamps(t *testing.T) {
	date, years := ui.NewSignal(local(2026, 1, 31, 8, 0)), DateWheelOptions{First: 2000, Last: 2030}
	tt, changes := open(t, 600, 400, func() ui.Element { return DateWheel("Date", date, years) })
	before := uitest.Baseline()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	tt.Advance(time.Second)
	if !date.Peek().Equal(local(2026, 2, 28, 8, 0)) {
		t.Errorf("date %v", date.Peek())
	}
	uitest.Cues(t, before, sound.Tick)
	changed(t, changes, 1)
	outside(tt, date, local(2026, 5, 31, 8, 0))
	tt.Advance(time.Second)
	tt.Key(0, ui.KeyDown)
	tt.Advance(time.Second)
	if !date.Peek().Equal(local(2026, 6, 30, 8, 0)) {
		t.Errorf("a month after one set from outside: %v", date.Peek())
	}
	panics(t, `datetime: DateWheel "x" needs a date from 1990 to 2000`, func() {
		DateWheel("x", ui.NewSignal(local(2026, 1, 1, 0, 0)), DateWheelOptions{First: 1990, Last: 2000})
	})
}

func TestRecurrence(t *testing.T) {
	rule := ui.NewSignal(Rule{Every: 1, Unit: UnitDay})
	tt, changes := open(t, 600, 400, func() ui.Element { return Recurrence("Repeat", rule, RecurrenceOptions{}) })
	if !tt.HasText("Every day") {
		t.Fatalf("texts %q", tt.Texts())
	}
	before := uitest.Baseline()
	click(t, tt, "Increase Interval")
	click(t, tt, "Unit")
	click(t, tt, "Weeks")
	tt.Advance(time.Second)
	click(t, tt, "Monday")
	if r := rule.Peek(); r.Every != 2 || r.Unit != UnitWeek || !r.Days[time.Monday] {
		t.Errorf("rule %+v", r)
	}
	if !tt.HasText("Every 2 weeks on Mon") {
		t.Errorf("summary %q", tt.Texts())
	}
	uitest.Cues(t, before, sound.Tick, sound.Select, sound.Toggle)
	changed(t, changes, 3)
	outside(tt, rule, Rule{Every: 3, Unit: UnitMonth})
	settles(t, tt, "Recurrence set")
	if !tt.HasText("Every 3 months") || !tt.HasText("Months") || tt.HasText("Monday") {
		t.Errorf("a rule set from outside shows %q", tt.Texts())
	}
	const bad = "datetime: Recurrence needs a label and a rule of 1 to 99 known units"
	panics(t, bad, func() { Recurrence("x", ui.NewSignal(Rule{Unit: UnitDay}), RecurrenceOptions{}) })
	uitest.Panics(t, bad, func() { rule.Set(Rule{Every: 1, Unit: 9}) })
}

func TestBusinessHours(t *testing.T) {
	week := ui.NewSignal([7]Hours{time.Monday: {true, 9 * time.Hour, 17 * time.Hour}})
	tt, changes := open(t, 600, 600, func() ui.Element { return BusinessHours("Hours", week, BusinessHoursOptions{}) })
	before := uitest.Baseline()
	click(t, tt, "Tuesday")
	if !week.Peek()[time.Tuesday].Open {
		t.Error("Tuesday did not open")
	}
	tt.Advance(time.Second)
	// The input's middle is a part with its own name.
	r := find(t, tt, "Monday opens")
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Frame()
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if from := week.Peek()[time.Monday].From; from != 10*time.Hour && from != 9*time.Hour+time.Minute {
		t.Errorf("Monday opens %v", from)
	}
	changed(t, changes, 2)
	uitest.Cues(t, before, sound.Toggle, sound.Tick)
	outside(tt, week, [7]Hours{time.Friday: {true, 8 * time.Hour, 12 * time.Hour}})
	settles(t, tt, "BusinessHours set")
	if !tt.Checked("Friday") || tt.Checked("Monday") {
		t.Error("a week set from outside does not show")
	}
	find(t, tt, "Friday closes")
	const bad = "datetime: BusinessHours day 0 needs times within a day"
	panics(t, bad, func() { BusinessHours("x", ui.NewSignal([7]Hours{{To: 25 * time.Hour}}), BusinessHoursOptions{}) })
	uitest.Panics(t, bad, func() { week.Set([7]Hours{{To: 25 * time.Hour}}) })
}

func TestHolidayListMarksToday(t *testing.T) {
	next := tomorrow(started)
	list := ui.NewSignalFunc([]Holiday{{"founders", "Founders", started.AddDate(0, 0, -3)}, {"picnic", "Picnic", next.Add(9 * time.Hour)}}, nil)
	tt := show(t, 500, 300, func() { HolidayList("Holidays", list, HolidayListOptions{}) })
	settles(t, tt, "HolidayList")
	if tt.HasText("Today") {
		t.Error("no holiday is today yet")
	}
	tt.Advance(next.Sub(tt.Now()) + time.Second)
	if !tt.HasText("Today") {
		t.Error("the mark did not move to the new day")
	}
	outside(tt, list, append(list.Peek(), Holiday{"break", "Winter break", next.AddDate(0, 0, 9)}))
	find(t, tt, "Winter break")
	panics(t, "datetime: HolidayList needs a label and holidays", func() { HolidayList("x", []Holiday{}, HolidayListOptions{}) })
	panics(t, `datetime: HolidayList "x" duplicate key a (keys must be unique)`, func() {
		HolidayList("x", []Holiday{{"a", "A", next}, {"a", "B", next}}, HolidayListOptions{})
	})
}

func TestWeekStrip(t *testing.T) {
	day := ui.NewSignal(local(2026, 3, 4, 9, 30))
	tt, changes := open(t, 600, 120, func() ui.Element { return WeekStrip("Week", day) })
	before := uitest.Baseline()
	click(t, tt, "Fri, Mar 6, 2026")
	if !day.Peek().Equal(local(2026, 3, 6, 9, 30)) {
		t.Errorf("day %v", day.Peek())
	}
	changed(t, changes, 1)
	if !moving(tt) {
		t.Error("the mark did not slide")
	}
	uitest.Cues(t, before, sound.Select)
	settles(t, tt, "WeekStrip")
	outside(tt, day, local(2026, 3, 17, 9, 30))
	if !tt.Checked("Tue, Mar 17, 2026") {
		t.Errorf("a day set from outside does not show")
	}
	panics(t, "datetime: WeekStrip needs a label and a day", func() { WeekStrip("Week", ui.NewSignal(time.Time{})) })
}

func TestCronField(t *testing.T) {
	fields := ui.NewSignal([5]string{"30", "9", "*", "*", "1-5"})
	tt, changes := open(t, 600, 200, func() ui.Element { return CronField("Schedule", fields, CronFieldOptions{}) })
	if !tt.HasText("Minute 30, Hour 9, Weekday 1-5") {
		t.Fatalf("summary %q", tt.Texts())
	}
	before := uitest.Baseline()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Type("x")
	tt.Frame()
	if fields.Peek()[1] == "9" || !tt.HasText("Check the Hour field") {
		t.Errorf("hour %q, texts %q", fields.Peek()[1], tt.Texts())
	}
	uitest.Cues(t, before, sound.Tick)
	changed(t, changes, 1)
	outside(tt, fields, [5]string{"*", "*", "*", "*", "*"})
	find(t, tt, "Every minute")
	for _, c := range []struct {
		f      string
		lo, hi int
		ok     bool
	}{{"*", 0, 59, true}, {"*/15", 0, 59, true}, {"1,2,3", 0, 59, true}, {"1-5/2", 0, 6, true},
		{"5-1", 0, 6, false}, {"60", 0, 59, false}, {"", 0, 59, false}, {"*/0", 0, 59, false}, {"a", 0, 59, false}, {"0", 1, 31, false}} {
		if cronValid(c.f, c.lo, c.hi) != c.ok {
			t.Errorf("cronValid(%q, %d, %d) = %v", c.f, c.lo, c.hi, !c.ok)
		}
	}
}

func TestDateNav(t *testing.T) {
	day := ui.NewSignal(local(2026, 3, 31, 9, 0))
	tt, changes := open(t, 600, 120, func() ui.Element { return DateNav(day, DateNavOptions{Unit: UnitMonth}) })
	if !tt.HasText("March 2026") {
		t.Fatalf("texts %q", tt.Texts())
	}
	before := uitest.Baseline()
	click(t, tt, "Next")
	if !day.Peek().Equal(local(2026, 4, 30, 9, 0)) || !moving(tt) {
		t.Errorf("next month: %v, sliding %v", day.Peek(), moving(tt))
	}
	settles(t, tt, "DateNav")
	if !tt.HasText("April 2026") {
		t.Errorf("label %q", tt.Texts())
	}
	click(t, tt, "Today")
	if !sameDay(day.Peek(), tt.Now()) {
		t.Errorf("today: %v", day.Peek())
	}
	changed(t, changes, 2)
	uitest.Cues(t, before, sound.Tap, sound.Tap)
	if !tt.Focused("Next") {
		t.Error("Today turned off and dropped the focus")
	}
	outside(tt, day, local(2027, 5, 1, 0, 0))
	settles(t, tt, "DateNav set")
	find(t, tt, "May 2027")
	panics(t, "datetime: DateNav needs a day and a known unit, not 9", func() { DateNav(day, DateNavOptions{Unit: 9}) })
}

func TestDateNavWeeksAroundTheEpoch(t *testing.T) {
	day := ui.NewSignal(local(2000, 1, 5, 0, 0))
	tt := show(t, 600, 120, func() { DateNav(day, DateNavOptions{Unit: UnitWeek}) })
	tt.SetRegion(i18n.Region{Locale: "en-US", FirstWeekday: time.Monday, HourCycle: 12})
	settles(t, tt, "DateNav region")
	find(t, tt, "Jan 3 – Jan 9, 2000")
	click(t, tt, "Previous")
	settles(t, tt, "DateNav back")
	find(t, tt, "Dec 27 – Jan 2, 2000")
}

func TestTimeSlots(t *testing.T) {
	day := local(2026, 3, 4, 9, 0)
	slots := []time.Time{day, day.Add(30 * time.Minute), day.Add(time.Hour)}
	selected, taken := ui.NewSignal(time.Time{}), ui.NewSignalFunc(slots[1:2], nil)
	tt, changes := open(t, 500, 120, func() ui.Element { return TimeSlots("Slots", slots, taken, selected) })
	tt.SetRegion(i18n.Region{Locale: "en-US", HourCycle: 24})
	tt.Frame()
	before := uitest.Baseline()
	click(t, tt, "10:00")
	if !selected.Peek().Equal(slots[2]) {
		t.Errorf("selected %v", selected.Peek())
	}
	uitest.Cues(t, before, sound.Select)
	changed(t, changes, 1)
	click(t, tt, "09:30")
	if !selected.Peek().Equal(slots[2]) {
		t.Error("a taken slot was picked")
	}
	outside(tt, selected, slots[0])
	if !tt.Checked("09:00") || tt.Checked("10:00") {
		t.Error("a slot set from outside does not show")
	}
	outside(tt, taken, nil)
	click(t, tt, "09:30")
	if !selected.Peek().Equal(slots[1]) {
		t.Error("a slot set free cannot be picked")
	}
	none := []time.Time(nil)
	panics(t, "datetime: TimeSlots selection must be a free slot", func() {
		TimeSlots("x", slots, none, ui.NewSignal(day.Add(time.Minute)))
	})
	panics(t, "datetime: TimeSlots needs a label, slots and a selection", func() { TimeSlots("x", none, none, ui.NewSignal(time.Time{})) })
	panics(t, "datetime: TimeSlots taken 0 is not a slot", func() {
		TimeSlots("x", slots, []time.Time{day.AddDate(0, 0, -1)}, ui.NewSignal(time.Time{}))
	})
	panics(t, "datetime: TimeSlots slot 1 repeats an earlier one", func() {
		TimeSlots("x", []time.Time{day, day.In(time.UTC)}, none, ui.NewSignal(time.Time{}))
	})
	early := time.Date(2026, 11, 1, 1, 30, 0, 0, time.FixedZone("EDT", -4*3600))
	twice := []time.Time{early, early.Add(time.Hour).In(time.FixedZone("EST", -5*3600))}
	second := ui.NewSignal(time.Time{})
	tw := show(t, 500, 120, func() { TimeSlots("Night", twice, none, second) })
	tw.Key(0, ui.KeyTab)
	tw.Key(0, ui.KeyRight)
	tw.Frame()
	if !second.Peek().Equal(twice[1]) {
		t.Errorf("same-label slots: picked %v, want %v", second.Peek(), twice[1])
	}
}

func TestDurationPicker(t *testing.T) {
	d := ui.NewSignal(90 * time.Minute)
	tt, changes := open(t, 600, 120, func() ui.Element { return DurationPicker("Length", d, DurationPickerOptions{}) })
	if !tt.HasText("1 h") || !tt.HasText("30 min") {
		t.Fatalf("texts %q", tt.Texts())
	}
	before := uitest.Baseline()
	click(t, tt, "Increase Minutes")
	click(t, tt, "Decrease Hours")
	if d.Peek() != 35*time.Minute {
		t.Errorf("duration %v", d.Peek())
	}
	uitest.Cues(t, before, sound.Tick, sound.Tick)
	changed(t, changes, 2)
	outside(tt, d, 3*time.Hour+10*time.Minute)
	if !tt.HasText("3 h") || !tt.HasText("10 min") {
		t.Errorf("a duration set from outside shows %q", tt.Texts())
	}
	panics(t, `datetime: DurationPicker "x" needs a duration on a 5m0s step`, func() {
		DurationPicker("x", ui.NewSignal(93*time.Minute), DurationPickerOptions{})
	})
}

func TestARefusedEditIsUndone(t *testing.T) {
	d := ui.NewSignal(90 * time.Minute)
	tt := show(t, 600, 120, func() {
		DurationPicker("Length", d, DurationPickerOptions{}).OnChange(func() { d.Set(90 * time.Minute) })
	})
	click(t, tt, "Increase Minutes")
	if !tt.HasText("30 min") {
		t.Errorf("a refused edit shows %q", tt.Texts())
	}
}
