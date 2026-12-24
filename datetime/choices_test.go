package datetime

import (
	"strings"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestAlarmRow(t *testing.T) {
	days, on := ui.NewSignal([7]bool{}), ui.NewSignal(true)
	at := ui.NewSignal(utc(2026, 3, 2, 7, 30))
	var row ui.Element
	before := uitest.Baseline()
	tt, changes := open(t, 600, 160, func() ui.Element {
		row = AlarmRow("Wake up", at.Get, days, on, AlarmRowOptions{})
		return row
	})
	click(t, tt, "Monday")
	r := row.LayoutBounds()
	was := shot(tt)
	tt.ClickAt(ui.Point{X: r.X + r.W - 16 - 12, Y: r.Y + r.H/2})
	tt.Frame()
	if !days.Peek()[1] || on.Peek() {
		t.Fatalf("days %v, on %v", days.Peek(), on.Peek())
	}
	changed(t, changes, 2)
	settles(t, tt, "AlarmRow dims")
	uitest.Cues(t, before, sound.Toggle, sound.Toggle)
	dim := shot(tt)
	if dim == was {
		t.Error("off does not dim")
	}
	outside(tt, on, true)
	settles(t, tt, "AlarmRow lights")
	if shot(tt) == dim {
		t.Error("a switch set from outside does not show")
	}
	outside(tt, days, [7]bool{2: true})
	if tt.Checked("Monday") || !tt.Checked("Tuesday") {
		t.Error("days set from outside do not show")
	}
	outside(tt, at, utc(2026, 3, 2, 8, 45))
	if shown := strings.Join(tt.Texts(), " "); !strings.Contains(shown, "8:45") {
		t.Errorf("a time set from outside shows %q", shown)
	}
	panics(t, "datetime: AlarmRow needs a label, days and a switch", func() { AlarmRow("A", at.Get, days, nil, AlarmRowOptions{}) })
}

func TestZoneSelect(t *testing.T) {
	zone := ui.NewSignal("UTC")
	before := uitest.Baseline()
	tt, changes := open(t, 400, 500, func() ui.Element { return ZoneSelect("Time zone", zone, ZoneSelectOptions{}) })
	settles(t, tt, "ZoneSelect")
	click(t, tt, "Time zone")
	tt.Type("tokyo")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if zone.Peek() != "Asia/Tokyo" {
		t.Errorf("zone %q", zone.Peek())
	}
	uitest.Cues(t, before, sound.Select)
	changed(t, changes, 1)
	outside(tt, zone, "Europe/London")
	settles(t, tt, "ZoneSelect set")
	find(t, tt, "Europe/London")
}

func TestRelativeDate(t *testing.T) {
	date := ui.NewSignal(time.Unix(1_000_000, 0))
	tt, changes := open(t, 500, 200, func() ui.Element { return RelativeDate("Remind me", date, RelativeDateOptions{}) })
	if !tt.Checked("Today") {
		t.Error("today is not chosen")
	}
	before := uitest.Baseline()
	click(t, tt, "Tomorrow")
	if !sameDay(date.Peek(), tt.Now().AddDate(0, 0, 1)) {
		t.Errorf("date %v", date.Peek())
	}
	uitest.Cues(t, before, sound.Select)
	changed(t, changes, 1)
	outside(tt, date, tt.Now().AddDate(0, 0, 7))
	if !tt.Checked("Next week") || tt.Checked("Tomorrow") {
		t.Error("a date set from outside does not show")
	}
	tt.Advance(tomorrow(tt.Now()).Sub(tt.Now()) + time.Second)
	if tt.Checked("Next week") {
		t.Error("the choices did not move to the new day")
	}
	panics(t, "datetime: RelativeDate choice of 2 days needs a label", func() {
		RelativeDate("R", date, RelativeDateOptions{Choices: []Relative{{"", 2}}})
	})
}

func TestPresetRange(t *testing.T) {
	from, to := ui.NewSignal(time.Unix(1_000_000, 0)), ui.NewSignal(time.Unix(1_000_000, 0))
	tt, changes := open(t, 600, 300, func() ui.Element { return PresetRange("Period", from, to, PresetRangeOptions{}) })
	if tt.HasText("From") {
		t.Fatal("custom inputs shown for a preset")
	}
	before := uitest.Baseline()
	click(t, tt, "7 days")
	if !sameDay(from.Peek(), tt.Now().AddDate(0, 0, -6)) || !sameDay(to.Peek(), tt.Now()) {
		t.Errorf("range %v to %v", from.Peek(), to.Peek())
	}
	changed(t, changes, 1)
	click(t, tt, "Custom")
	settles(t, tt, "PresetRange custom")
	find(t, tt, "From")
	uitest.Cues(t, before, sound.Select, sound.Select)
	click(t, tt, "7 days")
	settles(t, tt, "PresetRange back")
	if tt.HasText("From") || !tt.Checked("7 days") {
		t.Error("a preset did not end custom")
	}
	outside(tt, from, tt.Now())
	if !tt.Checked("Today") {
		t.Error("dates set from outside do not show")
	}
	outside(tt, from, tt.Now().AddDate(0, 0, -3))
	settles(t, tt, "PresetRange set")
	if !tt.Checked("Custom") {
		t.Error("dates of no preset are not custom")
	}
	find(t, tt, "From")
}

func TestPresetRangeSwapsCustomDates(t *testing.T) {
	now := time.Unix(1_000_000, 0)
	from, to := ui.NewSignal(now.AddDate(0, 0, -3)), ui.NewSignal(now.AddDate(0, 0, -2))
	tt, changes := open(t, 600, 500, func() ui.Element { return PresetRange("Period", from, to, PresetRangeOptions{}) })
	before := uitest.Baseline()
	click(t, tt, "From")
	settles(t, tt, "PresetRange calendar")
	click(t, tt, now.Format("January 2, 2006"))
	if !sameDay(from.Peek(), now.AddDate(0, 0, -2)) || !sameDay(to.Peek(), now) {
		t.Errorf("range %v to %v", from.Peek(), to.Peek())
	}
	changed(t, changes, 1)
	uitest.Cues(t, before, sound.Select)
}

func TestTimeRangeSlider(t *testing.T) {
	from, to := ui.NewSignal(9*time.Hour), ui.NewSignal(17*time.Hour)
	before := uitest.Baseline()
	tt, changes := open(t, 500, 160, func() ui.Element {
		return TimeRangeSlider("Open hours", from, to, TimeRangeSliderOptions{})
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if from.Peek() != 9*time.Hour+30*time.Minute || to.Peek() != 17*time.Hour {
		t.Errorf("from %v, to %v", from.Peek(), to.Peek())
	}
	uitest.Cues(t, before, sound.Tick)
	changed(t, changes, 1)
	was := shot(tt)
	outside(tt, from, 12*time.Hour)
	tt.Key(0, ui.KeyRight)
	if from.Peek() != 12*time.Hour+30*time.Minute || shot(tt) == was {
		t.Errorf("a start set from outside does not show: %v", from.Peek())
	}
	const bad = `datetime: TimeRangeSlider "Open hours" needs 0 <= from <= to <= 24h on a 30m0s step`
	uitest.Panics(t, bad, func() { from.Set(20 * time.Hour) })
	from, to = ui.NewSignal(9*time.Hour), ui.NewSignal(17*time.Hour)
	odd := show(t, 500, 160, func() { TimeRangeSlider("Open hours", from, to, TimeRangeSliderOptions{Step: 90 * time.Second}) })
	odd.Key(0, ui.KeyTab)
	for range 3 {
		odd.Key(0, ui.KeyRight)
		odd.Frame()
	}
	if from.Peek() != 9*time.Hour+270*time.Second {
		t.Errorf("90 s step: from %v", from.Peek())
	}
	off := ui.NewSignal(9*time.Hour + 10*time.Minute)
	panics(t, bad, func() { TimeRangeSlider("Open hours", off, to, TimeRangeSliderOptions{}) })
}
