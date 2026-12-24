package gallery

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/health"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var healthEntries = []Entry{
	{ID: 1351, Name: "ActivityRings", Category: "health", Summary: "Three rings closing.", Demo: demoHealthActivityRings},
	{ID: 1352, Name: "Steps", Category: "health", Summary: "Step count toward a goal.", Demo: demoHealthSteps},
	{ID: 1353, Name: "HeartRate", Category: "health", Summary: "Beating line and bpm.", Demo: demoHealthHeartRate},
	{ID: 1354, Name: "Sleep", Category: "health", Summary: "Sleep stages bars.", Demo: demoHealthSleep},
	{ID: 1355, Name: "Water", Category: "health", Summary: "Glasses filled; cue Pop.", Demo: demoHealthWater},
	{ID: 1356, Name: "Calories", Category: "health", Summary: "Eaten, burned, left ring.", Demo: demoHealthCalories},
	{ID: 1357, Name: "Macros", Category: "health", Summary: "Protein, carbs, fat bars.", Demo: demoHealthMacros},
	{ID: 1358, Name: "Workout", Category: "health", Summary: "Workout card with stats.", Demo: demoHealthWorkout},
	{ID: 1359, Name: "Intervals", Category: "health", Summary: "Work and rest timer; cue Notify.", Demo: demoHealthIntervals},
	{ID: 1360, Name: "Breathe", Category: "health", Summary: "Circle growing and shrinking.", Demo: demoHealthBreathe},
	{ID: 1361, Name: "Mood", Category: "health", Summary: "Mood faces by day; cue Select.", Demo: demoHealthMood},
	{ID: 1362, Name: "Habits", Category: "health", Summary: "Habit grid by day; cue Toggle.", Demo: demoHealthHabits},
	{ID: 1363, Name: "Weight", Category: "health", Summary: "Weight trend line.", Demo: demoHealthWeight},
	{ID: 1364, Name: "Medication", Category: "health", Summary: "Doses with taken marks; cue Toggle.", Demo: demoHealthMedication},
	{ID: 1365, Name: "Cycle", Category: "health", Summary: "Cycle day ring.", Demo: demoHealthCycle},
	{ID: 1366, Name: "BMI", Category: "health", Summary: "BMI on a band scale.", Demo: demoHealthBMI},
	{ID: 1367, Name: "Meal", Category: "health", Summary: "Meal card with nutrients.", Demo: demoHealthMeal},
	{ID: 1368, Name: "BodyMap", Category: "health", Summary: "Body regions to pick; cue Select.", Demo: demoHealthBodyMap},
	{ID: 1369, Name: "Vitals", Category: "health", Summary: "Vital tiles.", Demo: demoHealthVitals},
	{ID: 1370, Name: "GoalStreak", Category: "health", Summary: "Days met in a row.", Demo: demoHealthGoalStreak},
}

func init() { register(healthEntries...) }

func demoHealthActivityRings(log func(string)) {
	rings := [3]health.Ring{{Label: "Move", Value: 432, Goal: 600, Unit: "kcal"},
		{Label: "Exercise", Value: 38, Goal: 30, Unit: "min"}, {Label: "Stand", Value: 9, Goal: 12, Unit: "h"}}
	ui.Column().Style(s.Width(420)).Children(func() {
		health.ActivityRings(func() [3]health.Ring { return rings }, health.ActivityRingsOptions{})
	})
}

func demoHealthSteps(log func(string)) {
	week := []int{9120, 11340, 6210, 10480, 8790, 12030, 7840}
	ui.Column().Style(s.Width(400)).Children(func() {
		health.Steps(7840, 10000, health.StepsOptions{Week: func() []int { return week },
			Days: []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}})
	})
}

func demoHealthHeartRate(log func(string)) {
	ui.Column().Style(s.Width(400)).Children(func() {
		health.HeartRate(72, []int{64, 66, 70, 75, 82, 96, 118, 124, 109, 92, 80, 76, 72}, health.HeartRateOptions{})
	})
}

func demoHealthSleep(log func(string)) {
	spans := []health.SleepSpan{{Stage: health.Awake, Minutes: 12}, {Stage: health.Light, Minutes: 48}, {Stage: health.Deep, Minutes: 62},
		{Stage: health.Light, Minutes: 34}, {Stage: health.REM, Minutes: 28}, {Stage: health.Light, Minutes: 52}, {Stage: health.Deep, Minutes: 40},
		{Stage: health.REM, Minutes: 36}, {Stage: health.Awake, Minutes: 6}, {Stage: health.Light, Minutes: 58}, {Stage: health.REM, Minutes: 42},
		{Stage: health.Awake, Minutes: 8}}
	start := time.Date(2026, 10, 24, 23, 10, 0, 0, time.UTC)
	ui.Column().Style(s.Width(440)).Children(func() {
		health.Sleep(spans, health.SleepOptions{Start: func() time.Time { return start }})
	})
}

func demoHealthWater(log func(string)) {
	glasses := ui.NewSignal(5)
	ui.Column().Style(s.Width(380)).Children(func() {
		health.Water(glasses, 8, health.WaterOptions{}).OnChange(func() { log(fmt.Sprintf("glasses %d", glasses.Peek())) })
	})
}

func demoHealthCalories(log func(string)) {
	ui.Column().Style(s.Width(420)).Children(func() { health.Calories(1640, 430, 2100, health.CaloriesOptions{}) })
}

func demoHealthMacros(log func(string)) {
	macros := [3]health.Macro{{Grams: 92, Goal: 120}, {Grams: 186, Goal: 230}, {Grams: 71, Goal: 65}}
	ui.Column().Style(s.Width(400)).Children(func() {
		health.Macros(func() [3]health.Macro { return macros }, health.MacrosOptions{})
	})
}

func demoHealthWorkout(log func(string)) {
	run := health.Session{Kind: "Morning run", Icon: "footprints", When: time.Date(2026, 10, 25, 7, 12, 0, 0, time.UTC),
		Minutes: 42, Calories: 468, Kilometers: 7.6, HeartRate: 152}
	ui.Column().Style(s.Width(400)).Children(func() {
		health.Workout(func() health.Session { return run }, health.WorkoutOptions{})
	})
}

func demoHealthIntervals(log func(string)) {
	ui.Column().Style(s.Width(360)).Children(func() {
		health.Intervals(40*time.Second, 20*time.Second, 8, health.IntervalsOptions{
			OnRun:   func() { log("timer toggled") },
			OnReset: func() { log("timer reset") },
		})
	})
}

func demoHealthBreathe(log func(string)) {
	running := ui.NewSignal(false)
	ui.Column().Style(s.Width(360)).Children(func() {
		health.Breathe(running, health.BreatheOptions{}).OnChange(func() { log(fmt.Sprintf("breathing %v", running.Peek())) })
	})
}

func demoHealthMood(log func(string)) {
	mood := ui.NewSignal(-1)
	week := []health.MoodDay{{ID: "2026-10-19", Label: "Mon", Mood: 3}, {ID: "2026-10-20", Label: "Tue", Mood: 4},
		{ID: "2026-10-21", Label: "Wed", Mood: 2}, {ID: "2026-10-22", Label: "Thu", Mood: 1},
		{ID: "2026-10-23", Label: "Fri", Mood: 3}, {ID: "2026-10-24", Label: "Sat", Mood: -1}}
	ui.Column().Style(s.Width(420)).Children(func() {
		health.Mood(week, mood, health.MoodOptions{}).OnChange(func() { log(fmt.Sprintf("mood %d", mood.Peek())) })
	})
}

func demoHealthHabits(log func(string)) {
	habits := []health.Habit{{ID: "stretch", Name: "Stretch"}, {ID: "read", Name: "Read 20 pages"},
		{ID: "phone", Name: "No phone in bed"}, {ID: "walk", Name: "Walk outside"}}
	days := []health.HabitDay{{ID: "2026-10-19", Label: "Mon"}, {ID: "2026-10-20", Label: "Tue"}, {ID: "2026-10-21", Label: "Wed"},
		{ID: "2026-10-22", Label: "Thu"}, {ID: "2026-10-23", Label: "Fri"}, {ID: "2026-10-24", Label: "Sat"}, {ID: "2026-10-25", Label: "Sun"}}
	done := ui.NewSignalFunc([][]bool{{true, true, false, true, true, true, false}, {true, false, true, true, false, true, true},
		{false, false, true, true, true, true, true}, {true, true, true, false, true, false, false}}, nil)
	ui.Column().Style(s.Width(460)).Children(func() {
		health.Habits(habits, days, done, health.HabitsOptions{}).OnChange(func() {
			n := 0
			for _, row := range done.Peek() {
				for _, m := range row {
					if m {
						n++
					}
				}
			}
			log(fmt.Sprintf("marks %d", n))
		})
	})
}

func demoHealthWeight(log func(string)) {
	values := []float64{68.4, 68.1, 68.3, 67.8, 67.5, 67.6, 67.2, 66.9, 67.0, 66.6}
	points := make([]health.WeightPoint, len(values))
	for i, v := range values {
		points[i] = health.WeightPoint{Label: fmt.Sprintf("Aug %d", 2+7*i), Value: v}
	}
	points[len(points)-1].Label = "Oct 25"
	ui.Column().Style(s.Width(420)).Children(func() {
		health.Weight(points, health.WeightOptions{Goal: func() float64 { return 65 }})
	})
}

func demoHealthMedication(log func(string)) {
	doses := ui.NewSignalFunc([]health.Dose{{ID: "vitamin-d", Name: "Vitamin D", Amount: "1,000 IU", At: "08:00", Taken: true},
		{ID: "iron", Name: "Iron", Amount: "65 mg", At: "08:00"}, {ID: "ibuprofen", Name: "Ibuprofen", Amount: "200 mg", At: "13:00"},
		{ID: "magnesium", Name: "Magnesium", Amount: "250 mg", At: "21:30"}}, nil)
	ui.Column().Style(s.Width(420)).Children(func() {
		health.Medication(doses, health.MedicationOptions{}).OnChange(func() {
			n := 0
			for _, d := range doses.Peek() {
				if d.Taken {
					n++
				}
			}
			log(fmt.Sprintf("taken %d", n))
		})
	})
}

func demoHealthCycle(log func(string)) {
	ui.Column().Style(s.Width(360)).Children(func() { health.Cycle(12, 28, health.CycleOptions{}) })
}

func demoHealthBMI(log func(string)) {
	ui.Column().Style(s.Width(400)).Children(func() { health.BMI(66.6, 1.68, health.BMIOptions{}) })
}

func demoHealthMeal(log func(string)) {
	bowl := health.Dish{Name: "Salmon grain bowl", Kind: "Lunch", At: "12:40", Calories: 640, Protein: 38, Carbs: 62, Fat: 24,
		Items: []string{"Roasted salmon, 120 g", "Brown rice and quinoa", "Edamame, cucumber, avocado", "Miso dressing"}}
	ui.Column().Style(s.Width(360)).Children(func() {
		health.Meal(func() health.Dish { return bowl }, health.MealOptions{})
	})
}

func demoHealthBodyMap(log func(string)) {
	region := ui.NewSignal(-1)
	ui.Column().Style(s.Width(340)).Children(func() {
		health.BodyMap(region, health.BodyMapOptions{}).OnChange(func() { log(fmt.Sprintf("region %d", region.Peek())) })
	})
}

func demoHealthVitals(log func(string)) {
	ui.Column().Style(s.Width(420)).Children(func() {
		health.Vitals([]health.Vital{{ID: "pressure", Name: "Blood pressure", Value: "128/84", Unit: "mmHg", Icon: "heart-pulse", Range: health.High},
			{ID: "heart", Name: "Resting heart", Value: "62", Unit: "bpm", Icon: "heart"},
			{ID: "oxygen", Name: "Blood oxygen", Value: "98", Unit: "%", Icon: "wind"},
			{ID: "temperature", Name: "Temperature", Value: "36.4", Unit: "°C", Icon: "thermometer"}}, health.VitalsOptions{})
	})
}

func demoHealthGoalStreak(log func(string)) {
	days := []bool{true, true, false, true, true, true, true, false, true, true, true, true, true, true}
	ui.Column().Style(s.Width(400)).Children(func() { health.GoalStreak(days, health.GoalStreakOptions{}) })
}
