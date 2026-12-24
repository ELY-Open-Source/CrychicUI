package health

import (
	"bytes"
	"math"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// fine is device pixels a DIP while looking for ink.
const fine = 4

// inkBox sizes what ink covers of r, in device pixels.
func inkBox(tt *ui.Tester, r ui.Rect, ink s.Color) (w, h int) {
	img := tt.Image()
	x0, y0, x1, y1 := math.MaxInt, math.MaxInt, -1, -1
	near := func(a, b uint8) bool { return max(a, b)-min(a, b) < 6 }
	for y := int(r.Y * fine); y < int((r.Y+r.H)*fine); y++ {
		for x := int(r.X * fine); x < int((r.X+r.W)*fine); x++ {
			if p := img.RGBAAt(x, y); near(p.R, ink.R) && near(p.G, ink.G) && near(p.B, ink.B) {
				x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
			}
		}
	}
	return max(0, x1-x0+1), max(0, y1-y0+1)
}

// inked checks whether r holds ink.
func inked(t *testing.T, tt *ui.Tester, what string, r ui.Rect, ink s.Color, want bool) {
	t.Helper()
	if w, _ := inkBox(tt, r, ink); (w > 0) != want {
		t.Errorf("%s: its ink shows %v, want %v", what, w > 0, want)
	}
}

// asNew compares r with the same view built just now.
func asNew(t *testing.T, tt *ui.Tester, what string, r ui.Rect, view func(), width, height float32) {
	t.Helper()
	if !bytes.Equal(pixels(tt, r), pixels(open(t, view, width, height), r)) {
		t.Errorf("%s differs from one built on the same values", what)
	}
}

func TestPlotsEndAsNew(t *testing.T) {
	rings := ui.NewSignal([3]Ring{{"Move", "kcal", 1300, 600}, {"Exercise", "min", 38, 30}, {"Stand", "h", 9, 12}})
	steps, week := ui.NewSignal(7840.0), list(9120, 12030)
	share, day, kg := ui.NewSignal(0.7), ui.NewSignal(12.0), ui.NewSignal(66.6)
	weights := list(WeightPoint{"Aug 2", 68.4}, WeightPoint{"Oct 25", 66.6})
	spans := list(SleepSpan{Light, 192}, SleepSpan{Deep, 102})
	ink := func() s.Color {
		if share.Get() > 1 {
			return s.Palette.Danger
		}
		return s.Palette.Success
	}
	ran := 0
	for _, c := range []struct {
		name   string
		view   func()
		role   ui.AccessRole
		plot   string
		part   float32 // of the height, above any text
		change func()
	}{
		{"rings", func() { ActivityRings(rings.Get, ActivityRingsOptions{}) }, ui.RoleImage, "Move, Exercise, Stand", 1, func() {
			rings.Set([3]Ring{{"Move", "kcal", 200, 600}, {"Exercise", "min", 38, 30}, {"Stand", "h", 3, 12}})
		}},
		{"bar", func() { Steps(steps, 10000, StepsOptions{Week: week.Get, Days: []string{"Fri", "Sat"}}) }, ui.RoleImage, "Fri", 1,
			func() { week.Set([]int{2000, 12030}) }},
		{"meter", func() { Steps(steps, 10000, StepsOptions{}) }, ui.RoleMeter, "Steps", 1, func() { steps.Set(3000) }},
		{"dial", func() { dial(30, share.Get, ink, func() {}).Label("Ring") }, ui.RoleMeter, "Ring", 1, func() { share.Set(0.2) }},
		{"wheel", func() { Cycle(day, 28, CycleOptions{}) }, ui.RoleImage, "Cycle", 0.2, func() { day.Set(28) }},
		{"trend", func() { Weight(weights, WeightOptions{}) }, ui.RoleImage, "Weight", 1,
			func() { weights.Set([]WeightPoint{{"Aug 2", 66}, {"Oct 25", 70}}) }},
		{"night", func() { Sleep(spans, SleepOptions{}) }, ui.RoleImage, "Sleep", 1,
			func() { spans.Set([]SleepSpan{{Deep, 90}, {Awake, 10}}) }},
		{"scale", func() { BMI(kg, 1.68, BMIOptions{}) }, ui.RoleMeter, "BMI", 1, func() { kg.Set(100) }},
	} {
		t.Run(c.name, func(t *testing.T) {
			ran++
			tt := open(t, c.view, 440, 500)
			r := plot(t, tt, c.role, c.plot)
			r.H *= c.part
			redraws(t, tt, c.name, r, c.change)
			asNew(t, tt, c.name, r, c.view, 440, 500)
		})
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

func TestHeartKeepsBeating(t *testing.T) {
	bpm := ui.NewSignal(56.0)
	tt := uitest.Open(t, uitest.Padded(func() { HeartRate(bpm, []int{60, 70}, HeartRateOptions{}) }), 400, 300)
	tt.Advance(time.Second)
	title := uitest.Find(t, tt, "Heart rate")
	tile := ui.Rect{X: title.X - 56, Y: title.Y, W: 44, H: 44}
	// beats counts the heart's swells in eight seconds.
	beats := func(each func(i int)) (n int, rest string) {
		var shown []string
		seen := map[string]int{}
		for i := range 160 {
			each(i)
			tt.Advance(34 * time.Millisecond) // and a frame of 16
			now := string(pixels(tt, tile))
			shown = append(shown, now)
			if seen[now]++; seen[now] > seen[rest] {
				rest = now
			}
		}
		for i := 1; i < len(shown); i++ {
			if shown[i-1] == rest && shown[i] != rest {
				n++
			}
		}
		return n, rest
	}
	if n, _ := beats(func(int) {}); n < 7 || n > 8 {
		t.Errorf("%d beats in 8 s at 56 bpm", n)
	}
	if n, _ := beats(func(i int) {
		if i%10 == 0 {
			bpm.Set(float64(56 + i/10%2))
		}
	}); n < 5 {
		t.Errorf("%d beats in 8 s as the rate changes", n)
	}
	bpm.Set(180)
	n, rest := beats(func(int) {})
	if n < 23 || n > 25 {
		t.Errorf("%d beats in 8 s at 180 bpm", n)
	}
	tt.SetReduceMotion(true)
	uitest.Rests(t, tt, "less motion")
	if string(pixels(tt, tile)) != rest {
		t.Error("the heart stays swollen under less motion")
	}
	bpm.Set(60)
	uitest.Rests(t, tt, "a new rate under less motion")
	tt.SetReduceMotion(false)
	bpm.Set(180)
	if n, _ := beats(func(int) {}); n < 23 || n > 25 {
		t.Errorf("%d beats in 8 s at 180 bpm, less motion over", n)
	}
}

func TestWaterEmptiedByItsCallerKeepsTheFocus(t *testing.T) {
	glasses := ui.NewSignal(11)
	tt := open(t, func() {
		Water(glasses, 12, WaterOptions{}).OnChange(func() {
			if glasses.Peek() == 12 {
				glasses.Set(0)
			}
		})
	}, 400, 400)
	if err := tt.Focus("Add a glass"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if glasses.Peek() != 0 || !tt.Focused("Add a glass") {
		t.Errorf("%d glasses, Add focused: %v", glasses.Peek(), tt.Focused("Add a glass"))
	}
}

func TestWaterLooks(t *testing.T) {
	glasses := ui.NewSignal(11)
	tt := open(t, func() { Water(glasses, 8, WaterOptions{}) }, 400, 400)
	for n := 11; n <= 12; n++ {
		glasses.Set(n)
		tt.Frame()
		if a, ok := tt.AccessByRole(ui.RoleButton, "Add a glass"); !ok || a.Disabled != (n == 12) {
			t.Errorf("at %d glasses Add is found %v, disabled %v", n, ok, a.Disabled)
		}
	}
	uitest.Rests(t, tt, "twelve")
	redraws(t, tt, "hovered glass", uitest.Find(t, tt, "Glass 3"), func() {
		if err := tt.Hover("Glass 3"); err != nil {
			t.Fatal(err)
		}
	})
}

func TestCountsOutOfRangePanic(t *testing.T) {
	const need = `health: Steps "Steps" needs steps of 0 or more, a goal and a label for each of up to 7 days`
	for _, n := range []float64{-0.9, 1e300, math.Inf(1), math.Inf(-1), math.NaN()} {
		panics(t, need, func() { Steps(n, 10, StepsOptions{}) })
	}
	steps := ui.NewSignal(0.9)
	tt := open(t, func() { Steps(steps, 10, StepsOptions{}) }, 400, 300)
	shows(t, tt, "0", "10 to go")
	uitest.Panics(t, need, func() { steps.Set(-0.5) })
	panics(t, `health: Calories "Calories" needs eaten and burned of 0 to 1,000,000 and a goal of 1 or more`, func() {
		Calories(1, -0.5, 100, CaloriesOptions{})
	})
}

func TestBreatheStopsWithItsView(t *testing.T) {
	shown := ui.NewSignal(true)
	tt := open(t, func() {
		ui.Show(shown, func() { Breathe(ui.NewSignal(false), BreatheOptions{}) })
	}, 400, 500)
	uitest.Click(t, tt, "Start")
	tt.Advance(600 * time.Millisecond)
	// The top of the circle, above its number.
	mid := uitest.Find(t, tt, "4").Center()
	top := ui.Rect{X: mid.X - 88, Y: mid.Y - 88, W: 176, H: 70}
	before := pixels(tt, top)
	tt.Advance(200 * time.Millisecond)
	shows(t, tt, "4")
	if bytes.Equal(before, pixels(tt, top)) {
		t.Error("the circle stands still within a second")
	}
	if tt.Timers() != 1 {
		t.Errorf("%d timers while running", tt.Timers())
	}
	shown.Set(false)
	tt.Frame()
	if tt.Timers() != 0 {
		t.Errorf("%d timers outlive the circle", tt.Timers())
	}
}

func TestMoodFaceGrows(t *testing.T) {
	mood, th := ui.NewSignal(-1), ui.LightTheme()
	tt := open(t, func() { Mood([]MoodDay(nil), mood, MoodOptions{}) }, 420, 300)
	tt.SetScale(fine)
	face := uitest.Find(t, tt, "Good")
	face = ui.Rect{X: face.X + 3, Y: face.Y + 3, W: face.W - 6, H: 35}
	small, _ := inkBox(tt, face, th.TextMuted)
	mood.Set(3)
	uitest.Settles(t, tt, "pick")
	big, _ := inkBox(tt, face, th.Accent)
	if ratio := float64(big) / float64(small); !(ratio > 1.15 && ratio < 1.25) {
		t.Errorf("the picked face is %d wide, %d before", big, small)
	}
}

func TestVitalsInks(t *testing.T) {
	th := ui.LightTheme()
	inks := []s.Color{th.Success, th.Danger, th.Warning}
	vitals := []Vital{{ID: "a", Name: "Oxygen", Value: "98", Icon: "wind"}, {ID: "b", Name: "Pressure", Value: "128", Icon: "heart", Range: High},
		{ID: "c", Name: "Sugar", Value: "60", Icon: "wind", Range: Low}}
	tt := open(t, func() { Vitals(vitals, VitalsOptions{}) }, 420, 400)
	tt.SetScale(fine)
	for _, v := range vitals {
		name := uitest.Find(t, tt, v.Name)
		mark := ui.Rect{X: name.X - 22, Y: name.Center().Y - 8, W: 16, H: 16}
		for i, ink := range inks {
			inked(t, tt, v.Name, mark, ink, Range(i) == v.Range)
		}
	}
}

func TestGoalStreakMarksTheRun(t *testing.T) {
	tt := open(t, func() { GoalStreak([]bool{true, false, true, true}, GoalStreakOptions{}) }, 400, 300)
	tt.SetScale(fine)
	for name, run := range map[string]bool{"Day 1, met": false, "Day 2, missed": false, "Day 3, met": true, "Day 4, met": true} {
		inked(t, tt, name, uitest.Find(t, tt, name), ui.LightTheme().Warning, run)
	}
}

func TestMedicationTileFades(t *testing.T) {
	doses, th := list(Dose{ID: "d", Name: "Vitamin D", At: "08:00", Taken: true}, Dose{ID: "i", Name: "Iron", At: "08:00"}), ui.LightTheme()
	tt := open(t, func() { Medication(doses, MedicationOptions{}) }, 420, 300)
	tt.SetScale(fine)
	check := func(name string, taken bool) {
		t.Helper()
		r := uitest.Find(t, tt, name)
		tile := ui.Rect{X: r.X - 48, Y: r.Center().Y - 18, W: 36, H: 36}
		inked(t, tt, name, tile, th.Accent, !taken)
		inked(t, tt, name, tile, th.TextMuted, taken)
	}
	check("Vitamin D", true)
	check("Iron", false)
	uitest.Click(t, tt, "Iron at 08:00")
	uitest.Rests(t, tt, "taken")
	check("Iron", true)
}
