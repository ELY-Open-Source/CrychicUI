package datetime

import (
	"fmt"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
)

// started is where a Tester's clock starts.
var started = time.Unix(1_000_000, 0)

func TestTimeAgo(t *testing.T) {
	at := ui.NewSignal(started.Add(-90 * time.Second))
	tt := show(t, 300, 60, func() { TimeAgo(at.Get, TimeAgoOptions{}) })
	if !tt.HasText("1 min ago") {
		t.Fatalf("90 s: %q", tt.Texts())
	}
	tt.Advance(31 * time.Second)
	if !tt.HasText("2 min ago") {
		t.Errorf("121 s: %q", tt.Texts())
	}
	for _, c := range []struct {
		ago  time.Duration
		want string
	}{{3 * time.Hour, "3 h ago"}, {50 * time.Hour, "2 d ago"}, {-time.Hour, "just now"}} {
		outside(tt, at, tt.Now().Add(-c.ago))
		if !tt.HasText(c.want) {
			t.Errorf("%v ago: %q, want %q", c.ago, tt.Texts(), c.want)
		}
	}
	outside(tt, at, tt.Now().AddDate(0, 0, -30))
	if tt.HasText("30 d ago") {
		t.Error("a month ago reads as days")
	}
	settles(t, tt, "TimeAgo")
	de := show(t, 300, 60, func() { TimeAgo(fixed(started.Add(-5*time.Minute)), TimeAgoOptions{Minutes: "vor %d Min."}) })
	if !de.HasText("vor 5 Min.") {
		t.Errorf("copy: %q", de.Texts())
	}
	panics(t, "datetime: TimeAgo needs a time", func() { TimeAgo(fixed(time.Time{}), TimeAgoOptions{}) })
	uitest.Panics(t, "datetime: TimeAgo needs a time", func() { at.Set(time.Time{}) })
}

func TestDatePill(t *testing.T) {
	day := ui.NewSignal(time.Date(2026, 3, 4, 9, 0, 0, 0, time.Local))
	tt := show(t, 300, 60, func() { DatePill(day.Get) })
	if !tt.HasText("Wed") || !tt.HasText("4") {
		t.Fatalf("texts %q", tt.Texts())
	}
	outside(tt, day, day.Peek().AddDate(0, 0, 1))
	if !moving(tt) {
		t.Error("change did not cross-fade")
	}
	settles(t, tt, "DatePill")
	if !tt.HasText("Thu") || !tt.HasText("5") {
		t.Errorf("after change %q", tt.Texts())
	}
	panics(t, "datetime: DatePill needs a day", func() { DatePill(nil) })
}

func TestDueChipTint(t *testing.T) {
	th, due := ui.LightTheme(), ui.NewSignal(started.AddDate(0, 0, 10))
	warning, danger := th.Resolve(th.Warning), th.Resolve(th.Danger)
	tt := show(t, 300, 60, func() { DueChip(due.Get, DueChipOptions{}) })
	tt.Advance(time.Second)
	if tally(tt, ui.Rect{}, warning) > 0 || tally(tt, ui.Rect{}, danger) > 0 {
		t.Error("a far date is tinted")
	}
	outside(tt, due, tt.Now().AddDate(0, 0, 1))
	tt.Advance(time.Second)
	if tally(tt, ui.Rect{}, warning) < 50 {
		t.Error("tomorrow is not warning")
	}
	tt.Advance(49 * time.Hour)
	tt.Advance(time.Second)
	if tally(tt, ui.Rect{}, danger) < 50 {
		t.Error("the day after did not turn overdue on its own")
	}
	panics(t, "datetime: DueChip needs a due date and Soon >= 0, not -1", func() { DueChip(fixed(started), DueChipOptions{Soon: -1}) })
}

func TestDeadlineBadge(t *testing.T) {
	due := ui.NewSignal(started.AddDate(0, 0, 3))
	tt := show(t, 300, 60, func() { DeadlineBadge(due.Get, DeadlineBadgeOptions{}) })
	if !tt.HasText("In 3 d") {
		t.Errorf("ahead: %q", tt.Texts())
	}
	settles(t, tt, "badge ahead")
	outside(tt, due, tt.Now())
	if !tt.HasText("Due today") {
		t.Errorf("today: %q", tt.Texts())
	}
	outside(tt, due, tt.Now().AddDate(0, 0, -1))
	tt.Advance(2 * time.Second)
	if !tt.HasText("Overdue") || !moving(tt) {
		t.Errorf("overdue: %q, pulsing %v", tt.Texts(), moving(tt))
	}
	outside(tt, due, tt.Now().AddDate(0, 0, 3))
	settles(t, tt, "badge put off")
}

func TestDateBadgeFlips(t *testing.T) {
	th, day := ui.LightTheme(), ui.NewSignal(time.Date(2026, 3, 4, 0, 0, 0, 0, time.Local))
	accent := th.Resolve(th.Accent)
	tt := show(t, 200, 120, func() { DateBadge(day.Get) })
	settles(t, tt, "DateBadge")
	if !tt.HasText("Mar") || !tt.HasText("4") {
		t.Fatalf("texts %q", tt.Texts())
	}
	r := find(t, tt, "Mar 4, 2026")
	rest := tally(tt, r, accent)
	outside(tt, day, day.Peek().AddDate(0, 1, 1))
	tt.Advance(80 * time.Millisecond)
	if mid := tally(tt, r, accent); mid >= rest {
		t.Errorf("leaf did not turn: header %d of %d pixels", mid, rest)
	}
	settles(t, tt, "flip")
	if !tt.HasText("Apr") || !tt.HasText("5") || tt.HasText("Mar") {
		t.Errorf("after flip %q", tt.Texts())
	}
	panics(t, "datetime: DateBadge needs a day", func() { DateBadge(fixed(time.Time{})) })
}

func TestAgeTurnsOnBirthday(t *testing.T) {
	next := tomorrow(started)
	birth := ui.NewSignal(time.Date(next.Year()-30, next.Month(), next.Day(), 0, 0, 0, 0, time.Local))
	tt := show(t, 300, 80, func() { Age(birth.Get, AgeOptions{}) })
	if !tt.HasText("29") || !tt.HasText("years") {
		t.Fatalf("texts %q", tt.Texts())
	}
	tt.Advance(next.Sub(tt.Now()) + time.Second)
	if !tt.HasText("30") {
		t.Errorf("birthday passed: %q", tt.Texts())
	}
	outside(tt, birth, birth.Peek().AddDate(-10, 0, 0))
	if !tt.HasText("40") {
		t.Errorf("born ten years earlier: %q", tt.Texts())
	}
	late := started.AddDate(1, 0, 0)
	panics(t, fmt.Sprintf("datetime: Age needs a birth date before now, not %v", late), func() { Age(fixed(late), AgeOptions{}) })
}

func TestMoonPhaseLit(t *testing.T) {
	th, day := ui.LightTheme(), ui.NewSignal(newMoon)
	warning := th.Resolve(th.Warning)
	tt := show(t, 200, 200, func() { MoonPhase(day.Get, MoonPhaseOptions{}) })
	for _, c := range []struct {
		days        float64
		name        string
		left, right bool
	}{{0, "New moon", false, false}, {synodic / 4, "First quarter", false, true},
		{synodic / 2, "Full moon", true, true}, {synodic * 3 / 4, "Last quarter", true, false}} {
		outside(tt, day, newMoon.Add(time.Duration(c.days*24*float64(time.Hour))))
		settles(t, tt, c.name)
		r := find(t, tt, c.name)
		lit := func(dx float32) bool { return tally(tt, middleOf(r.X+r.W/2+dx, r.Y+r.H/2), warning) > 8 }
		if lit(-r.W/4) != c.left || lit(r.W/4) != c.right {
			t.Errorf("%s: left lit %v, right lit %v", c.name, lit(-r.W/4), lit(r.W/4))
		}
	}
}

func TestSunArcSun(t *testing.T) {
	th := ui.LightTheme()
	rise, set := ui.NewSignal(started.Add(-time.Hour)), ui.NewSignal(started.Add(time.Hour))
	var arc ui.Element
	tt := show(t, 400, 200, func() { arc = SunArc(rise.Get, set.Get) })
	onMinute(tt)
	outside(tt, rise, tt.Now().Add(-time.Hour))
	outside(tt, set, tt.Now().Add(time.Hour))
	settles(t, tt, "SunArc noon")
	r := arc.LayoutBounds()
	pad, h := th.Space(3), th.Space(24)
	rad := min(r.W/2-pad, h-2*pad)
	cx, cy := r.X+r.W/2, r.Y+h-pad
	if tally(tt, middleOf(cx, cy-rad), th.Resolve(th.Warning)) < 8 {
		t.Error("midday sun is not at the top")
	}
	outside(tt, set, tt.Now().Add(2*time.Hour))
	outside(tt, rise, tt.Now().Add(time.Hour))
	settles(t, tt, "SunArc")
	if tally(tt, middleOf(cx-rad, cy), th.Resolve(th.TextMuted)) < 8 {
		t.Error("before sunrise the sun is not resting at the left")
	}
	const bad = "datetime: SunArc needs a sunset after its sunrise"
	panics(t, bad, func() { SunArc(fixed(started), fixed(started)) })
	panics(t, bad, func() { SunArc(fixed(started), fixed(started.Add(-time.Hour))) })
}

func TestDayProgress(t *testing.T) {
	tt := show(t, 400, 100, func() { DayProgress("Today", DayProgressOptions{}) })
	want := func() string {
		from := midnight(tt.Now())
		pct := int64(tt.Now().Sub(from) * 100 / tomorrow(from).Sub(from))
		return fmt.Sprintf("%s of the day", i18n.FormatNumber("en-US", float64(pct)/100, i18n.NumberOptions{Percent: true}))
	}
	first := want()
	if !tt.HasText(first) {
		t.Fatalf("texts %q, want %q", tt.Texts(), first)
	}
	tt.Advance(15 * time.Minute)
	if want() == first || !tt.HasText(want()) {
		t.Errorf("15 min on: %q, want %q", tt.Texts(), want())
	}
}

func TestDayProgressStillBetweenPercents(t *testing.T) {
	tt := show(t, 400, 100, func() { DayProgress("Today", DayProgressOptions{}) })
	now := tt.Now()
	from := midnight(now)
	length := tomorrow(now).Sub(from)
	next := from.Add((length*time.Duration(now.Sub(from)*100/length+1) + 99) / 100)
	if next.Sub(now) < 3*time.Second {
		tt.Advance(next.Sub(now) + time.Second)
	}
	settles(t, tt, "DayProgress")
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if moving(tt) {
		t.Error("the bar moved between whole percents")
	}
}

func TestFiscalYearFills(t *testing.T) {
	th, month := ui.LightTheme(), monthOf(started)
	begins := ui.NewSignal(month)
	tt := show(t, 400, 100, func() { FiscalYear("FY", begins.Get, FiscalYearOptions{}) })
	lit := func(at time.Time) int {
		outside(tt, begins, at)
		tt.Advance(2 * time.Second)
		return tally(tt, ui.Rect{}, th.Resolve(th.Accent))
	}
	done, part, none := lit(month.AddDate(-2, 0, 0)), lit(month.AddDate(0, -4, 0)), lit(month.AddDate(0, 1, 0))
	if none != 0 || part <= done/4 || part >= done/2 {
		t.Errorf("accent pixels: ended %d, four months in %d, not begun %d", done, part, none)
	}
	const bad = "datetime: FiscalYear needs a label and a start at a month's first midnight"
	panics(t, bad, func() { FiscalYear("FY", fixed(month.AddDate(0, 0, 3)), FiscalYearOptions{}) })
	uitest.Panics(t, bad, func() { begins.Set(month.AddDate(0, 0, 3)) })
}

func TestCalendarHeat(t *testing.T) {
	day := make([]int, 30)
	day[10] = 4
	counts, from := ui.NewSignalFunc(day, nil), time.Date(2026, 3, 1, 0, 0, 0, 0, time.Local)
	tt := show(t, 400, 200, func() { CalendarHeat("Commits", fixed(from), counts, CalendarHeatOptions{}) })
	tt.SetRegion(i18n.Region{Locale: "en-US", FirstWeekday: time.Monday, HourCycle: 12})
	tt.Advance(50 * time.Millisecond)
	if !moving(tt) {
		t.Error("cells did not sweep in")
	}
	settles(t, tt, "CalendarHeat")
	r, th := find(t, tt, "Commits"), ui.LightTheme()
	const lead = 6
	cell := th.Space(2.5) + th.Space(0.5)
	at := func(i int) ui.Point {
		return ui.Point{X: r.X + float32((lead+i)/7)*cell + 4, Y: r.Y + float32((lead+i)%7)*cell + 4}
	}
	accent := func(i int) int {
		return tally(tt, ui.Rect{X: at(i).X - 1, Y: at(i).Y - 1, W: 2, H: 2}, th.Resolve(th.Accent))
	}
	if accent(10) == 0 {
		t.Error("the busiest day is not full accent")
	}
	tt.MoveTo(at(10))
	tt.Frame()
	find(t, tt, "4 on Mar 11, 2026")
	tt.MoveTo(ui.Point{X: 399, Y: 199})
	tt.Frame()
	if tt.HasText("4 on Mar 11, 2026") {
		t.Error("the caption stayed as the pointer left")
	}
	next := make([]int, 30)
	next[20] = 2
	outside(tt, counts, next)
	if accent(20) == 0 || accent(10) != 0 {
		t.Error("counts set from outside do not show")
	}
	panics(t, "datetime: CalendarHeat count 0 is -1", func() {
		CalendarHeat("x", fixed(from), []int{-1}, CalendarHeatOptions{})
	})
}
