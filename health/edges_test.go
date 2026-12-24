package health

import (
	"math"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

func TestHabitsDayReorderUnderPress(t *testing.T) {
	days, done := list(HabitDay{"mon", "Mon"}, HabitDay{"tue", "Tue"}), list([]bool{false, false})
	tt := open(t, func() { Habits([]Habit{{"stretch", "Stretch"}}, days, done, HabitsOptions{}) }, 460, 300)
	swapUnderPress(t, tt, "Stretch on Mon", func() { days.Set([]HabitDay{{"tue", "Tue"}, {"mon", "Mon"}}) })
	if d := done.Peek(); d[0][0] || d[0][1] {
		t.Errorf("a day reorder under the press toggled %v", d)
	}
}

func TestBreatheCopyBesideButton(t *testing.T) {
	running := ui.NewSignal(false)
	tt := open(t, func() { Breathe(running, BreatheOptions{Ready: "toggle"}) }, 400, 500)
	uitest.Click(t, tt, "Start")
	if !running.Peek() {
		t.Error("Start did not run")
	}
}

func TestWorkoutHugeValueKeepsUnit(t *testing.T) {
	v := Session{Kind: "Run", Icon: "footprints", When: time.Date(2026, 10, 25, 7, 0, 0, 0, time.UTC), Minutes: 30, Calories: math.MaxInt}
	tt := open(t, func() { Workout(func() Session { return v }, WorkoutOptions{}) }, 320, 400)
	value, unit := uitest.Find(t, tt, "9,223,372,036,854,775,807"), uitest.Find(t, tt, "kcal")
	inside(t, "kcal", unit, value.X+value.W, 294)
}

func TestVitalsLongValueKeepsUnit(t *testing.T) {
	vitals := []Vital{
		{ID: "bp", Name: "Blood pressure", Value: "120/80–130/85", Unit: "mmHg", Icon: "heart"},
		{ID: "pulse", Name: "Resting pulse", Value: "58", Unit: "bpm", Icon: "activity"},
	}
	wide := open(t, func() { Vitals(vitals, VitalsOptions{}) }, 900, 400)
	full := uitest.Find(t, wide, "mmHg").W
	tt := open(t, func() { Vitals(vitals, VitalsOptions{}) }, 320, 400)
	value, unit := uitest.Find(t, tt, "120/80–130/85"), uitest.Find(t, tt, "mmHg")
	inside(t, "mmHg", unit, value.X+value.W, 310)
	if unit.W < full-0.5 {
		t.Errorf("mmHg cut to %.1f of %.1f", unit.W, full)
	}
}

func TestAnotherSpacing(t *testing.T) {
	var c *ui.Context
	tt := open(t, func() {
		c = ui.Current()
		BodyMap(ui.NewSignal(-1), BodyMapOptions{})
		Water(ui.NewSignal(3), 8, WaterOptions{})
	}, 500, 900)
	check := func(at string, want [4]float64) {
		t.Helper()
		head, right, left := uitest.Find(t, tt, "Head"), uitest.Find(t, tt, "Right arm"), uitest.Find(t, tt, "Left arm")
		for i, got := range []float32{head.W, left.X - right.X, right.Y - head.Y, uitest.Find(t, tt, "Glass 1").W} {
			if math.Abs(float64(got)-want[i]) > 0.01 {
				t.Errorf("at %s, size %d is %v, want %v", at, i, got, want[i])
			}
		}
	}
	check("4", [4]float64{40, 116, 48, 36})
	theme := ui.LightTheme()
	theme.Spacing = 5
	c.SetTheme(theme)
	uitest.Rests(t, tt, "another spacing")
	check("5", [4]float64{50, 145, 60, 45})
}

func TestRemovedUnderPress(t *testing.T) {
	var c *ui.Context
	habits, days := list(Habit{"read", "Read"}, Habit{"walk", "Walk"}), list(HabitDay{"mon", "Mon"}, HabitDay{"tue", "Tue"})
	done, edits := list([]bool{false, false}, []bool{false, false}), 0
	doses := list(Dose{ID: "d", Name: "Vitamin D", At: "08:00"}, Dose{ID: "i", Name: "Iron", At: "08:00"})
	tt := open(t, func() {
		c = ui.Current()
		Habits(habits, days, done, HabitsOptions{}).OnChange(func() { edits++ })
		Medication(doses, MedicationOptions{}).OnChange(func() { edits++ })
	}, 460, 600)
	before := uitest.Baseline()
	// A turn's writes are seen together, as in a handler.
	swapUnderPress(t, tt, "Walk on Tue", func() {
		c.Post(func() {
			habits.Set([]Habit{{"read", "Read"}})
			done.Set([][]bool{{false, false}})
		})
	})
	uitest.Rests(t, tt, "habit gone")
	swapUnderPress(t, tt, "Read on Tue", func() {
		c.Post(func() {
			days.Set([]HabitDay{{"mon", "Mon"}})
			done.Set([][]bool{{false}})
		})
	})
	uitest.Rests(t, tt, "day gone")
	swapUnderPress(t, tt, "Iron at 08:00", func() { doses.Set([]Dose{{ID: "d", Name: "Vitamin D", At: "08:00"}}) })
	uitest.Rests(t, tt, "dose gone")
	uitest.Cues(t, before)
	lacks(t, tt, "Walk", "Tue", "Iron")
	if edits != 0 || done.Peek()[0][0] || doses.Peek()[0].Taken {
		t.Errorf("a press on what is gone edits: %d, %v, %v", edits, done.Peek(), doses.Peek())
	}
}
