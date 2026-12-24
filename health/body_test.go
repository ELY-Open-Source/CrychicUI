package health

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestActivityRingsLegend(t *testing.T) {
	const need = " needs a label, a goal of 1 or more and a value of 0 or more"
	rings := ui.NewSignal([3]Ring{{Label: "Move", Value: 1300, Goal: 600, Unit: "kcal"}, {Label: "Exercise", Value: 38, Goal: 30, Unit: "min"},
		{Label: "Stand", Value: 9, Goal: 12, Unit: "h"}})
	tt := open(t, func() { ActivityRings(rings.Get, ActivityRingsOptions{}) }, 420, 300)
	shows(t, tt, "1,300 / 600 kcal", "9 / 12 h")
	redraws(t, tt, "rings", plot(t, tt, ui.RoleImage, "Move, Exercise, Stand"), func() {
		next := rings.Peek()
		next[2].Value = 3
		rings.Set(next)
	})
	shows(t, tt, "3 / 12 h")
	uitest.Panics(t, `health: ActivityRings ring "Move"`+need, func() {
		next := rings.Peek()
		next[0].Value = -1
		rings.Set(next)
	})
	panics(t, `health: ActivityRings ring "a"`+need, func() {
		ActivityRings(func() [3]Ring { return [3]Ring{{Label: "a"}, {Label: "b", Goal: 1}, {Label: "c", Goal: 1}} }, ActivityRingsOptions{})
	})
	panics(t, `health: ActivityRings item "a" is blank or repeated`, func() {
		ActivityRings(func() [3]Ring { return [3]Ring{{Label: "a", Goal: 1}, {Label: "a", Goal: 1}, {Label: "c", Goal: 1}} }, ActivityRingsOptions{})
	})
	panics(t, `health: ActivityRings ring ""`+need, func() { ActivityRings(nil, ActivityRingsOptions{}) })
}

func TestStepsGoal(t *testing.T) {
	const need = `health: Steps "Steps" needs steps of 0 or more, a goal and a label for each of up to 7 days`
	steps, week := ui.NewSignal(7840.0), list(9120, 12030)
	tt := open(t, func() { Steps(steps, 10000, StepsOptions{Week: week.Get, Days: []string{"Fri", "Sat"}}) }, 400, 400)
	shows(t, tt, "7,840", "2,160 to go", "Sat")
	redraws(t, tt, "bar", plot(t, tt, ui.RoleImage, "Fri"), func() { week.Set([]int{2000, 12030}) })
	redraws(t, tt, "meter", plot(t, tt, ui.RoleMeter, "Steps"), func() { steps.Set(10000) })
	shows(t, tt, "Goal reached")
	lacks(t, tt, "2,160 to go")
	uitest.Panics(t, need, func() { steps.Set(-1) })
	panics(t, need, func() {
		Steps(1, 10, StepsOptions{Week: func() []int { return []int{1, 2} }, Days: []string{"Mon"}})
	})
	panics(t, `health: Steps "Steps" has a day of -1 steps`, func() {
		Steps(1, 10, StepsOptions{Week: func() []int { return []int{-1} }, Days: []string{"Mon"}})
	})
}

func TestHeartRateZones(t *testing.T) {
	const need = `health: HeartRate "Heart rate" needs 20 to 250 bpm and two or more samples, got `
	bpm, samples := ui.NewSignal(72.0), list(64, 124, 72)
	tt := uitest.Open(t, uitest.Padded(func() { HeartRate(bpm, samples, HeartRateOptions{}) }), 400, 400)
	tt.Advance(2 * time.Second)
	if !tt.Animating() {
		t.Error("the heart does not beat")
	}
	shows(t, tt, "Resting", "64–124 bpm")
	bpm.Set(150)
	tt.Advance(time.Second)
	shows(t, tt, "Cardio", "150")
	if !tt.Animating() {
		t.Error("the heart stops as its rate changes")
	}
	line := plot(t, tt, ui.RoleImage, "Heart rate")
	before := pixels(tt, line)
	samples.Set([]int{60, 80, 70})
	tt.Frame()
	if string(before) == string(pixels(tt, line)) {
		t.Error("the line keeps its old samples")
	}
	shows(t, tt, "60–80 bpm")
	uitest.Panics(t, need+"300", func() { bpm.Set(300) })
	panics(t, `health: HeartRate "Heart rate" sample 1 is 300 bpm`, func() { HeartRate(70, []int{70, 300}, HeartRateOptions{}) })
	panics(t, need+"70", func() { HeartRate(70, []int{70}, HeartRateOptions{}) })
}

func TestSleepTotals(t *testing.T) {
	const need = " needs a stage and 1 or more minutes within a day"
	spans := list(SleepSpan{Awake, 26}, SleepSpan{Light, 192}, SleepSpan{Deep, 102}, SleepSpan{REM, 106})
	start := time.Date(2026, 10, 24, 23, 10, 0, 0, time.UTC)
	tt := open(t, func() { Sleep(spans, SleepOptions{Start: func() time.Time { return start }}) }, 440, 500)
	shows(t, tt, "6h 40m asleep", "26m", "3h 12m", "23:10", "06:16")
	chart := plot(t, tt, ui.RoleImage, "Sleep")
	before := pixels(tt, chart)
	spans.Set([]SleepSpan{{Deep, 90}, {Awake, 10}})
	tt.Frame()
	if string(before) == string(pixels(tt, chart)) {
		t.Error("the chart keeps the old night")
	}
	shows(t, tt, "1h 30m asleep", "00:50")
	uitest.Panics(t, `health: Sleep "Sleep" needs spans`, func() { spans.Set(nil) })
	panics(t, `health: Sleep "Sleep" span 1`+need, func() { Sleep([]SleepSpan{{Light, 1000}, {Deep, 500}}, SleepOptions{}) })
	panics(t, `health: Sleep "Sleep" span 0`+need, func() { Sleep([]SleepSpan{{Stage(9), 10}}, SleepOptions{}) })
}

func TestWaterGlasses(t *testing.T) {
	const need = `health: Water "Water" needs a goal and glasses of 0 to 12, and a glass of 1 to 2000 ml`
	glasses, changed := ui.NewSignal(5), 0
	tt := open(t, func() { Water(glasses, 8, WaterOptions{}).OnChange(func() { changed++ }) }, 400, 400)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Glass 7")
	uitest.Click(t, tt, "Glass 7")
	uitest.Click(t, tt, "Add a glass")
	uitest.Cues(t, before, sound.Pop, sound.Pop, sound.Pop)
	if glasses.Peek() != 7 || changed != 3 {
		t.Errorf("glasses %d changed %d", glasses.Peek(), changed)
	}
	shows(t, tt, "1,750 of 2,000 ml")
	uitest.Rests(t, tt, "clicks")
	tt.MoveTo(ui.Point{X: 1, Y: 1})
	uitest.Rests(t, tt, "pointer gone")
	redraws(t, tt, "glass", uitest.Find(t, tt, "Glass 2"), func() { glasses.Set(1) })
	shows(t, tt, "250 of 2,000 ml")
	glasses.Set(12)
	tt.Frame()
	before = uitest.Baseline()
	uitest.Click(t, tt, "Add a glass")
	uitest.Cues(t, before)
	if glasses.Peek() != 12 || changed != 3 {
		t.Errorf("added past 12: %d, changed %d", glasses.Peek(), changed)
	}
	uitest.Panics(t, need, func() { glasses.Set(13) })
	panics(t, need, func() { Water(ui.NewSignal(0), 13, WaterOptions{}) })
	panics(t, need, func() { Water(nil, 8, WaterOptions{}) })
}

func TestWaterKeepsTheFocusWhenFull(t *testing.T) {
	glasses := ui.NewSignal(11)
	tt := open(t, func() { Water(glasses, 8, WaterOptions{}) }, 400, 400)
	if err := tt.Focus("Add a glass"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if glasses.Peek() != 12 || !tt.Focused("Glass 12") {
		t.Errorf("%d glasses, the last focused: %v", glasses.Peek(), tt.Focused("Glass 12"))
	}
}

func TestCaloriesLeftAndOver(t *testing.T) {
	const need = `health: Calories "Calories" needs eaten and burned of 0 to 1,000,000 and a goal of 1 or more`
	eaten := ui.NewSignal(1640.0)
	tt := open(t, func() { Calories(eaten, 430, 2100, CaloriesOptions{}) }, 420, 300)
	shows(t, tt, "890 left")
	ring := plot(t, tt, ui.RoleMeter, "Calories")
	ring.H /= 10 // above the text
	redraws(t, tt, "ring", ring, func() { eaten.Set(3430) })
	shows(t, tt, "900 over", "3,430")
	uitest.Panics(t, need, func() { eaten.Set(-1) })
	panics(t, need, func() { Calories(1, 1, 0, CaloriesOptions{}) })
}

func TestMacrosShares(t *testing.T) {
	macros := ui.NewSignal([3]Macro{{92, 120}, {186, 230}, {71, 65}})
	tt := open(t, func() { Macros(macros.Get, MacrosOptions{}) }, 400, 400)
	shows(t, tt, "21%", "42%", "36%", "71g of 65g")
	redraws(t, tt, "meter", plot(t, tt, ui.RoleMeter, "Protein"), func() { macros.Set([3]Macro{{0, 120}, {100, 230}, {0, 65}}) })
	shows(t, tt, "0%", "100%", "0g of 120g")
	macros.Set([3]Macro{{0, 1}, {0, 1}, {0, 1}})
	tt.Frame()
	lacks(t, tt, "100%")
	uitest.Panics(t, `health: Macros "Macros" macro 1 needs grams of 0 to 100,000 and a goal`, func() {
		macros.Set([3]Macro{{1, 1}, {-1, 1}, {1, 1}})
	})
	panics(t, `health: Macros "Macros" macro 0 needs grams of 0 to 100,000 and a goal`, func() {
		Macros(func() [3]Macro { return [3]Macro{{1, 0}, {1, 1}, {1, 1}} }, MacrosOptions{})
	})
}

func TestWorkoutStats(t *testing.T) {
	const need = " needs an icon, a time, 1 to 1440 minutes and stats of 0 or more"
	when := time.Date(2026, 10, 25, 7, 12, 0, 0, time.UTC)
	session := ui.NewSignal(Session{Kind: "Morning run", Icon: "footprints", When: when, Minutes: 42, Calories: 468, Kilometers: 7.6, HeartRate: 152})
	tt := open(t, func() { Workout(session.Get, WorkoutOptions{}) }, 420, 500)
	shows(t, tt, "42", "min", "5'32\"", "7.60", "468", "152", "Sun, Oct 25 · 07:12")
	session.Set(Session{Kind: "Yoga", Icon: "flower", When: when, Minutes: 75})
	uitest.Rests(t, tt, "another session")
	shows(t, tt, "Yoga", "1:15")
	lacks(t, tt, "Pace", "Avg heart rate")
	uitest.Panics(t, `health: Workout "Yoga"`+need, func() { session.Set(Session{Kind: "Yoga", Icon: "flower", When: when}) })
	panics(t, `health: Workout "a"`+need, func() {
		Workout(func() Session { return Session{Kind: "a", Icon: "b", When: when, Minutes: 30, Kilometers: 0.005} }, WorkoutOptions{})
	})
}

func TestCycleDays(t *testing.T) {
	const need = `health: Cycle "Cycle" needs 21 to 45 days, a day within it and 2 to 8 period days`
	day := ui.NewSignal(12.0)
	tt := open(t, func() { Cycle(day, 28, CycleOptions{}) }, 400, 500)
	shows(t, tt, "Day 12", "Fertile", "Period in 17 days")
	wheel := plot(t, tt, ui.RoleImage, "Cycle")
	wheel.H /= 5 // above the text
	redraws(t, tt, "wheel", wheel, func() { day.Set(28) })
	shows(t, tt, "Period tomorrow", "Luteal")
	day.Set(2)
	uitest.Rests(t, tt, "day 2")
	shows(t, tt, "Period")
	uitest.Panics(t, need, func() { day.Set(29) })
	panics(t, need, func() { Cycle(1, 50, CycleOptions{}) })
}

func TestBMIBands(t *testing.T) {
	const need = `health: BMI "BMI" needs 2 to 500 kg and 0.4 to 2.6 m, got `
	kg, m := ui.NewSignal(66.6), ui.NewSignal(1.68)
	tt := open(t, func() { BMI(kg, m, BMIOptions{}) }, 400, 300)
	for _, c := range []struct {
		kg, m       float64
		shown, band string
	}{{66.6, 1.68, "23.5", "Healthy"}, {70.55, 1.68, "24.9", "Healthy"}, {84.7, 1.68, "30.0", "Obese"}, {84.67, 1.68, "29.9", "Overweight"}, {50, 1.7, "17.3", "Underweight"}} {
		kg.Set(c.kg)
		m.Set(c.m)
		uitest.Rests(t, tt, c.shown)
		shows(t, tt, c.shown)
		if a, ok := tt.AccessByRole(ui.RoleMeter, "BMI"); !ok || a.Value != c.shown+" "+c.band {
			t.Errorf("%v kg %v m reads %q", c.kg, c.m, a.Value)
		}
		// The scale below names every band once more.
		n := 0
		for _, s := range tt.Texts() {
			if s == c.band {
				n++
			}
		}
		if n != 2 {
			t.Errorf("%v kg %v m: %q", c.kg, c.m, tt.Texts())
		}
	}
	marks := plot(t, tt, ui.RoleMeter, "BMI")
	marks.X, marks.Y, marks.W, marks.H = marks.X+17, marks.Y+marks.H-60, marks.W-34, 20
	redraws(t, tt, "marker", marks, func() { kg.Set(100) })
	uitest.Panics(t, need+"1 and 1.7", func() { kg.Set(1) })
	panics(t, need+"70 and 3", func() { BMI(70, 3, BMIOptions{}) })
}
