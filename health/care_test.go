package health

import (
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestIntervalsRounds(t *testing.T) {
	runs, resets := 0, 0
	tt := open(t, func() {
		Intervals(2*time.Second, time.Second, 2, IntervalsOptions{OnRun: func() { runs++ }, OnReset: func() { resets++ }})
	}, 400, 500)
	if tt.Timers() != 0 {
		t.Errorf("%d timers before the start", tt.Timers())
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Start")
	tt.Advance(2100 * time.Millisecond)
	shows(t, tt, "Rest", "Round 1 of 2")
	tt.Advance(time.Second)
	shows(t, tt, "Work", "Round 2 of 2")
	tt.Advance(2 * time.Second)
	uitest.Cues(t, before, sound.Tap, sound.Notify, sound.Notify, sound.Notify)
	shows(t, tt, "Done")
	if runs != 1 || tt.Timers() != 0 {
		t.Errorf("after the last round: runs %d, %d timers", runs, tt.Timers())
	}
	before = uitest.Baseline()
	uitest.Click(t, tt, "Start")
	tt.Advance(100 * time.Millisecond)
	uitest.Cues(t, before)
	uitest.Click(t, tt, "Reset")
	uitest.Cues(t, before, sound.Tick)
	shows(t, tt, "Round 1 of 2", "0:02")
	if runs != 1 || resets != 1 {
		t.Errorf("runs %d resets %d", runs, resets)
	}
	panics(t, "health: Intervals needs work and rest of 1 s to 1 h and 1 to 50 rounds, got 1s, 1s, 51", func() {
		Intervals(time.Second, time.Second, 51, IntervalsOptions{})
	})
}

func TestIntervalsPauses(t *testing.T) {
	shown := ui.NewSignal(true)
	tt := open(t, func() {
		ui.Show(shown, func() { Intervals(5*time.Second, time.Second, 1, IntervalsOptions{}) })
	}, 400, 500)
	uitest.Click(t, tt, "Start")
	tt.Advance(1500 * time.Millisecond)
	shows(t, tt, "0:04", "Pause")
	uitest.Click(t, tt, "Pause")
	tt.Advance(10 * time.Second)
	shows(t, tt, "0:04", "Start")
	if tt.Timers() != 0 {
		t.Errorf("%d timers while paused", tt.Timers())
	}
	uitest.Click(t, tt, "Start")
	tt.Advance(time.Second)
	shows(t, tt, "0:03")
	shown.Set(false)
	tt.Frame()
	if tt.Timers() != 0 {
		t.Errorf("%d timers outlive the timer", tt.Timers())
	}
}

func TestIntervalsHandsTheFocusOn(t *testing.T) {
	tt := open(t, func() { Intervals(time.Second, time.Second, 1, IntervalsOptions{}) }, 400, 500)
	if err := tt.Focus("Start"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Advance(1100 * time.Millisecond)
	shows(t, tt, "Done")
	if !tt.Focused("Reset") {
		t.Error("Start turned off with the focus on it")
	}
}

func TestBreathePhases(t *testing.T) {
	running, changed := ui.NewSignal(false), 0
	tt := open(t, func() { Breathe(running, BreatheOptions{}).OnChange(func() { changed++ }) }, 400, 500)
	resting := func(when string) {
		t.Helper()
		shows(t, tt, "Ready when you are", "Start")
		if tt.Animating() || tt.FrameRequested() || tt.Timers() != 0 {
			t.Errorf("%s: animating %v, %d timers", when, tt.Animating(), tt.Timers())
		}
	}
	resting("at first")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Start")
	uitest.Cues(t, before, sound.Tap)
	tt.Frame()
	if !running.Peek() || changed != 1 {
		t.Errorf("running %v changed %d", running.Peek(), changed)
	}
	shows(t, tt, "Breathe in", "4", "Stop")
	tt.Advance(4100 * time.Millisecond)
	shows(t, tt, "Hold")
	if !tt.Animating() {
		t.Error("the circle rests while running")
	}
	tt.Advance(4 * time.Second)
	shows(t, tt, "Breathe out")
	uitest.Click(t, tt, "Stop")
	uitest.Rests(t, tt, "stop")
	resting("stopped")
	if running.Peek() || changed != 2 {
		t.Errorf("running %v changed %d", running.Peek(), changed)
	}
	running.Set(true)
	tt.Advance(100 * time.Millisecond)
	shows(t, tt, "Breathe in", "Stop")
	running.Set(false)
	uitest.Rests(t, tt, "outside stop")
	resting("stopped from outside")
	if changed != 2 {
		t.Errorf("the app's own Set counts as an edit: %d", changed)
	}
	panics(t, "health: Breathe phases need 1 to 60 s, got 500ms", func() {
		Breathe(ui.NewSignal(false), BreatheOptions{Hold: 500 * time.Millisecond})
	})
	panics(t, "health: Breathe needs a running state", func() { Breathe(nil, BreatheOptions{}) })
}

func TestMoodPicks(t *testing.T) {
	const need = `health: Mood "Mood" needs a mood of -1 to 4 and at most 7 past days`
	mood, changed := ui.NewSignal(-1), 0
	week := list(MoodDay{ID: "mon", Label: "Mon", Mood: 3}, MoodDay{ID: "tue", Label: "Tue", Mood: -1})
	tt := open(t, func() { Mood(week, mood, MoodOptions{}).OnChange(func() { changed++ }) }, 420, 400)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Good")
	uitest.Click(t, tt, "Good")
	uitest.Cues(t, before, sound.Select)
	if mood.Peek() != 3 || changed != 1 {
		t.Errorf("mood %d changed %d", mood.Peek(), changed)
	}
	redraws(t, tt, "mood", uitest.Find(t, tt, "Awful"), func() { mood.Set(0) })
	if !tt.Checked("Awful") || tt.Checked("Good") {
		t.Error("an outside mood is not the checked one")
	}
	week.Set([]MoodDay{{ID: "tue", Label: "Tuesday", Mood: 1}})
	uitest.Rests(t, tt, "another week")
	shows(t, tt, "Tuesday")
	lacks(t, tt, "Mon")
	uitest.Panics(t, need, func() { mood.Set(5) })
	panics(t, need, func() { Mood([]MoodDay(nil), ui.NewSignal(5), MoodOptions{}) })
	panics(t, need, func() { Mood([]MoodDay{}, nil, MoodOptions{}) })
	panics(t, `health: Mood day "a" has mood 9`, func() { Mood([]MoodDay{{Label: "a", Mood: 9}}, ui.NewSignal(0), MoodOptions{}) })
	panics(t, `health: Mood "Mood" duplicate key x (keys must be unique)`, func() {
		Mood([]MoodDay{{ID: "x", Label: "a"}, {ID: "x", Label: "b"}}, ui.NewSignal(0), MoodOptions{})
	})
}

func TestHabitsToggle(t *testing.T) {
	habits := list(Habit{"stretch", "Stretch"}, Habit{"read", "Read"})
	days := []HabitDay{{"fri", "Fri"}, {"sat", "Sat"}, {"sun", "Sun"}}
	done, changed := list([]bool{true, true, false}, []bool{false, true, true}), 0
	tt := open(t, func() { Habits(habits, days, done, HabitsOptions{}).OnChange(func() { changed++ }) }, 460, 400)
	first := done.Peek()
	before := uitest.Baseline()
	uitest.Click(t, tt, "Stretch on Sun")
	uitest.Cues(t, before, sound.Toggle)
	if !done.Peek()[0][2] || changed != 1 || first[0][2] {
		t.Errorf("toggle: %v, changed %d, the old marks %v", done.Peek(), changed, first)
	}
	shows(t, tt, "3")
	swapUnderPress(t, tt, "Read on Fri", func() {
		h, d := habits.Peek(), done.Peek()
		habits.Set([]Habit{h[1], h[0]})
		done.Set([][]bool{d[1], d[0]})
	})
	if d := done.Peek(); d[0][0] || !d[1][0] || changed != 1 {
		t.Errorf("a reorder under the press toggled %v", d)
	}
	uitest.Rests(t, tt, "reorder")
	redraws(t, tt, "mark", uitest.Find(t, tt, "Read on Fri"), func() { done.Set([][]bool{{true, true, true}, {true, true, false}}) })
	shows(t, tt, "0")
	uitest.Panics(t, `health: Habits "Habits" needs habits, 1 to 14 days and a row of marks per habit`, func() { done.Set(nil) })
	panics(t, `health: Habits "Habits" row "a" has 2 marks for 3 days`, func() {
		Habits([]Habit{{"a", "a"}}, []HabitDay{{"x", "x"}, {"y", "y"}, {"z", "z"}}, list([]bool{true, true}), HabitsOptions{})
	})
	panics(t, `health: Habits "Habits" duplicate key a (keys must be unique)`, func() {
		Habits([]Habit{{"a", "a"}, {"a", "b"}}, []HabitDay{{"x", "x"}}, list([]bool{true}, []bool{true}), HabitsOptions{})
	})
	panics(t, `health: Habits "Habits" duplicate key x (keys must be unique)`, func() {
		Habits([]Habit{{"a", "a"}}, []HabitDay{{"x", "x"}, {"x", "y"}}, list([]bool{true, true}), HabitsOptions{})
	})
}

func TestWeightChange(t *testing.T) {
	const need = `health: Weight "Weight" needs 2 to 120 points and a goal of 0 to 1000`
	points, goal := list(WeightPoint{"Aug 2", 68.4}, WeightPoint{"Sep 1", 67.5}, WeightPoint{"Oct 25", 66.6}), ui.NewSignal(65.0)
	tt := open(t, func() { Weight(points, WeightOptions{Goal: goal.Get}) }, 420, 400)
	shows(t, tt, "66.6", "-1.8 kg", "Goal 65.0 kg", "Aug 2", "Oct 25")
	line := plot(t, tt, ui.RoleImage, "Weight")
	before := pixels(tt, line)
	next := slices.Clone(points.Peek())
	next[2].Value = 68.8
	points.Set(next)
	uitest.Rests(t, tt, "a gain")
	shows(t, tt, "+0.4 kg")
	if string(before) == string(pixels(tt, line)) {
		t.Error("the line keeps the old points")
	}
	goal.Set(0)
	uitest.Rests(t, tt, "no goal")
	lacks(t, tt, "Goal 65.0 kg")
	uitest.Panics(t, need, func() { goal.Set(2000) })
	panics(t, need, func() { Weight([]WeightPoint{{"a", 1}}, WeightOptions{}) })
	panics(t, `health: Weight "Weight" point 1 needs a label and a value of 0 to 1000`, func() {
		Weight([]WeightPoint{{"a", 1}, {"b", -1}}, WeightOptions{})
	})
}

func TestMedicationMarks(t *testing.T) {
	doses := list(Dose{ID: "d", Name: "Vitamin D", At: "08:00", Taken: true}, Dose{ID: "i8", Name: "Iron", At: "08:00"},
		Dose{ID: "i20", Name: "Iron", At: "20:00"})
	changed := 0
	tt := open(t, func() { Medication(doses, MedicationOptions{}).OnChange(func() { changed++ }) }, 420, 400)
	first := doses.Peek()
	before := uitest.Baseline()
	uitest.Click(t, tt, "Iron at 08:00")
	uitest.Cues(t, before, sound.Toggle)
	if !doses.Peek()[1].Taken || changed != 1 || first[1].Taken {
		t.Errorf("mark: %v, changed %d, the old doses %v", doses.Peek(), changed, first)
	}
	shows(t, tt, "2 of 3 taken")
	swapUnderPress(t, tt, "Iron at 20:00", func() {
		d := doses.Peek()
		doses.Set([]Dose{d[0], d[2], d[1]})
	})
	if d := doses.Peek(); d[1].Taken || !d[2].Taken || changed != 1 {
		t.Errorf("a reorder under the press marked %v", d)
	}
	uitest.Click(t, tt, "Iron at 20:00")
	uitest.Rests(t, tt, "all taken")
	shows(t, tt, "All taken")
	redraws(t, tt, "mark", uitest.Find(t, tt, "Vitamin D at 08:00"), func() {
		next := slices.Clone(doses.Peek())
		next[0].Taken = false
		doses.Set(next)
	})
	shows(t, tt, "2 of 3 taken")
	uitest.Panics(t, `health: Medication "Medication" needs doses`, func() { doses.Set(nil) })
	panics(t, `health: Medication item "\"a\" \"1\"" is blank or repeated`, func() {
		Medication(list(Dose{ID: "1", Name: "a", At: "1"}, Dose{ID: "2", Name: "a", At: "1"}), MedicationOptions{})
	})
	panics(t, `health: Medication "Medication" duplicate key 1 (keys must be unique)`, func() {
		Medication(list(Dose{ID: "1", Name: "a", At: "1"}, Dose{ID: "1", Name: "a", At: "2"}), MedicationOptions{})
	})
	panics(t, `health: Medication "Medication" needs doses`, func() { Medication(nil, MedicationOptions{}) })
}

func TestMealAndVitals(t *testing.T) {
	dish := ui.NewSignalFunc(Dish{Name: "Salmon bowl", Calories: 1640, Protein: 38, Items: []string{"Rice"}}, nil)
	tt := open(t, func() { Meal(dish.Get, MealOptions{}) }, 400, 500)
	shows(t, tt, "1,640 kcal", "38g", "Rice")
	dish.Set(Dish{Name: "Toast", Kind: "Lunch", At: "12:40", Calories: 300, Items: []string{"Bread", "Butter"}})
	uitest.Rests(t, tt, "another dish")
	shows(t, tt, "Toast", "Lunch", "12:40", "300 kcal", "Bread", "Butter")
	uitest.Panics(t, `health: Meal "" needs a name and nutrients of 0 or more`, func() { dish.Set(Dish{}) })
	panics(t, `health: Meal "a" needs a name and nutrients of 0 or more`, func() {
		Meal(func() Dish { return Dish{Name: "a", Fat: -1} }, MealOptions{})
	})

	vitals := list(Vital{ID: "bp", Name: "Blood pressure", Value: "128/84", Icon: "heart", Range: High},
		Vital{ID: "o2", Name: "Oxygen", Value: "98", Icon: "wind"})
	tt = open(t, func() { Vitals(vitals, VitalsOptions{}) }, 420, 400)
	shows(t, tt, "High", "Normal", "128/84")
	vitals.Set([]Vital{{ID: "o2", Name: "Oxygen", Value: "88", Icon: "wind", Range: Low}})
	uitest.Rests(t, tt, "other vitals")
	shows(t, tt, "Low", "88")
	lacks(t, tt, "128/84")
	uitest.Panics(t, `health: Vitals "Vitals" needs readings`, func() { vitals.Set(nil) })
	panics(t, `health: Vitals item "a" is blank or repeated`, func() {
		Vitals([]Vital{{"1", "a", "1", "", "heart", InRange}, {"2", "a", "2", "", "heart", Low}}, VitalsOptions{})
	})
	panics(t, `health: Vitals "Vitals" duplicate key 1 (keys must be unique)`, func() {
		Vitals([]Vital{{"1", "a", "1", "", "heart", InRange}, {"1", "b", "2", "", "heart", Low}}, VitalsOptions{})
	})
}

func TestBodyMapPicks(t *testing.T) {
	const need = `health: BodyMap "Where does it hurt?" needs a region of -1 to 6`
	region, changed := ui.NewSignal(-1), 0
	tt := open(t, func() { BodyMap(region, BodyMapOptions{}).OnChange(func() { changed++ }) }, 400, 500)
	// Every region's name shows; the picked one is last.
	last := func(want string) {
		t.Helper()
		if all := tt.Texts(); all[len(all)-1] != want {
			t.Errorf("below the figure stands %q, want %q", all[len(all)-1], want)
		}
	}
	last("Tap an area")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Left arm")
	uitest.Click(t, tt, "Left arm")
	uitest.Cues(t, before, sound.Select)
	if region.Peek() != 4 || changed != 1 {
		t.Errorf("region %d changed %d", region.Peek(), changed)
	}
	uitest.Rests(t, tt, "pick")
	last("Left arm")
	if uitest.Find(t, tt, "Right arm").X >= uitest.Find(t, tt, "Left arm").X {
		t.Error("the right arm should sit on the viewer's left")
	}
	redraws(t, tt, "region", uitest.Find(t, tt, "Chest"), func() { region.Set(1) })
	last("Chest")
	uitest.Panics(t, need, func() { region.Set(7) })
	panics(t, need, func() { BodyMap(ui.NewSignal(7), BodyMapOptions{}) })
	panics(t, need, func() { BodyMap(nil, BodyMapOptions{}) })
}

func TestGoalStreakRuns(t *testing.T) {
	const need = `health: GoalStreak "Goal streak" needs 1 to 31 days`
	days := list(true, true, true, false, true)
	tt := open(t, func() { GoalStreak(days, GoalStreakOptions{}) }, 400, 300)
	shows(t, tt, "1 day in a row", "Best 3")
	redraws(t, tt, "dot", uitest.Find(t, tt, "Day 4, missed"), func() { days.Set([]bool{true, false, true, true, true, true}) })
	shows(t, tt, "4 days in a row", "Best 4")
	uitest.Find(t, tt, "Day 4, met")
	uitest.Find(t, tt, "Day 6, met")
	uitest.Panics(t, need, func() { days.Set(nil) })
	panics(t, need, func() { GoalStreak([]bool(nil), GoalStreakOptions{}) })
}
