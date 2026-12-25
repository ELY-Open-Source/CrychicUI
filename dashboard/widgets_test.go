package dashboard

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestChurn(t *testing.T) {
	points := []Point{{Label: "Jan", Value: 2}, {Label: "Feb", Value: 3}}
	tt := open(t, func() { Churn(3, points, ChurnOptions{}) }, 500, 250)
	shows(t, tt, "Churn rate", "3.0%")
}

func TestChurnHistoryValidation(t *testing.T) {
	panicsSaying(t, `dashboard: Churn point "A" must be in [0,100]`, func() {
		Churn(3, []Point{{Label: "A", Value: -1}, {Label: "B", Value: 120}}, ChurnOptions{})
	})
}

func TestMRR(t *testing.T) {
	tt := open(t, func() { MRR(1000, 100, 50, 25, "USD", MRROptions{}) }, 500, 250)
	shows(t, tt, "USD 1,000.00", "Expansion")
}

func TestMRRCopy(t *testing.T) {
	tt := uitest.Open(t, uitest.Padded(func() {
		MRR(1000, 100, 50, 25, "USD", MRROptions{New: "New money", Expansion: "Expanded", Churn: "Lost"})
	}), 500, 250)
	shows(t, tt, "New money", "Expanded", "Lost")
}

func TestRangeBar(t *testing.T) {
	first := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	start, end, compare := ui.NewSignal(first), ui.NewSignal(first.Add(7*24*time.Hour)), ui.NewSignal(false)
	changes := 0
	tt := open(t, func() { RangeBar(start, end, compare, RangeBarOptions{}).OnChange(func() { changes++ }) }, 600, 180)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Previous")
	if start.Peek().Day() != 24 {
		t.Errorf("start %v", start.Peek())
	}
	uitest.Click(t, tt, "Compare")
	holds(t, "compare", compare, true)
	uitest.Cues(t, before, sound.Select, sound.Select)
	compare.Set(false)
	start.Set(first)
	end.Set(first.AddDate(0, 0, 1))
	tt.Frame()
	uitest.Rests(t, tt, "a range from outside")
	showsExactly(t, tt, "Oct 1, 2026 – Oct 2, 2026", "1 day")
	if changes != 2 || tt.Checked("Compare") {
		t.Errorf("%d changes, want the 2 clicks; compare shown %v", changes, tt.Checked("Compare"))
	}
	panicsSaying(t, "dashboard: RangeBar needs a start before its end", func() { RangeBar(end, start, compare, RangeBarOptions{}) })
	panicsSaying(t, "dashboard: RangeBar needs a start before its end", func() { RangeBar(start, end, nil, RangeBarOptions{}) })
}

func TestRangeBarDST(t *testing.T) {
	zone, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	first := time.Date(2024, 11, 2, 0, 0, 0, 0, zone)
	start, end := ui.NewSignal(first), ui.NewSignal(first.AddDate(0, 0, 7))
	tt := open(t, func() { RangeBar(start, end, ui.NewSignal(false), RangeBarOptions{}) }, 600, 180)
	uitest.Click(t, tt, "Next")
	if start.Peek().Day() != 9 {
		t.Errorf("start %v", start.Peek())
	}
}

func TestWidgetFrame(t *testing.T) {
	changed := 0
	tt := open(t, func() {
		WidgetFrame("Revenue", WidgetFrameOptions{}, func() { ui.Text("Body") }).OnChange(func() { changed++ })
	}, 500, 220)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Widget actions")
	if err := tt.ChooseMenuItem("Refresh"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if changed != 1 {
		t.Errorf("changed %d", changed)
	}
	uitest.Cues(t, before, sound.Tap)
}

// drag moves one named widget onto another.
func drag(t *testing.T, tt *ui.Tester, from, to string) {
	t.Helper()
	tt.Drag(uitest.Find(t, tt, from).Center(), uitest.Find(t, tt, to).Center())
	tt.Frame()
}

func TestWidgetGrid(t *testing.T) {
	titles, changes := list("Alpha", "Beta"), 0
	tt := open(t, func() { WidgetGrid(titles, WidgetGridOptions{}).OnChange(func() { changes++ }) }, 500, 300)
	before := uitest.Baseline()
	drag(t, tt, "Alpha", "Beta")
	holdsList(t, "titles", titles, "Beta", "Alpha")
	uitest.Cues(t, before, sound.Drop)
	uitest.Rests(t, tt, "dropped")
	titles.Set([]string{"Alpha", "Beta", "Gamma"})
	tt.Frame()
	uitest.Rests(t, tt, "an order from outside")
	if a, b := uitest.Find(t, tt, "Alpha"), uitest.Find(t, tt, "Beta"); a.X >= b.X || a.Y != b.Y {
		t.Errorf("Alpha at %v, Beta at %v after the app's own order", a, b)
	}
	shows(t, tt, "Gamma")
	if changes != 1 {
		t.Errorf("%d changes, want the drop alone", changes)
	}
}

func TestWidgetGridUpward(t *testing.T) {
	titles := list("Alpha", "Beta")
	tt := open(t, func() { WidgetGrid(titles, WidgetGridOptions{}) }, 500, 300)
	drag(t, tt, "Beta", "Alpha")
	holdsList(t, "titles", titles, "Beta", "Alpha")
}

// Alt and arrows move the focused widget as drags do.
func TestWidgetGridKeys(t *testing.T) {
	titles, changes := list("Alpha", "Beta", "Gamma", "Delta"), 0
	tt := open(t, func() { WidgetGrid(titles, WidgetGridOptions{}).OnChange(func() { changes++ }) }, 500, 300)
	if err := tt.Focus("Alpha"); err != nil {
		t.Fatal(err)
	}
	press := func(key ui.Key, want ...string) {
		t.Helper()
		tt.Key(ui.Alt, key)
		tt.Frame()
		holdsList(t, "titles", titles, want...)
		if !tt.Focused("Alpha") {
			t.Error("Alpha lost the focus")
		}
	}
	before := uitest.Baseline()
	press(ui.KeyRight, "Beta", "Alpha", "Gamma", "Delta")
	uitest.Cues(t, before, sound.Drop)
	press(ui.KeyDown, "Beta", "Gamma", "Delta", "Alpha")
	press(ui.KeyUp, "Beta", "Alpha", "Gamma", "Delta")
	press(ui.KeyLeft, "Alpha", "Beta", "Gamma", "Delta")
	if changes != 4 {
		t.Errorf("%d changes, want 4", changes)
	}
	before = uitest.Baseline()
	press(ui.KeyLeft, "Alpha", "Beta", "Gamma", "Delta")
	press(ui.KeyUp, "Alpha", "Beta", "Gamma", "Delta")
	uitest.Cues(t, before)
	if changes != 4 {
		t.Errorf("%d changes, a move past the start counts", changes)
	}
	uitest.Rests(t, tt, "moved by keys")
}

// Right to left, Left goes on in the order.
func TestWidgetGridKeysMirrored(t *testing.T) {
	for _, tc := range []struct {
		name        string
		window, box ui.Direction
		want        []string
	}{
		{"window", ui.RightToLeft, ui.RightToLeft, []string{"Beta", "Alpha"}},
		{"box in a left to right window", ui.LeftToRight, ui.RightToLeft, []string{"Beta", "Alpha"}},
		{"left to right box in a right to left window", ui.RightToLeft, ui.LeftToRight, []string{"Alpha", "Beta"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			titles := list("Alpha", "Beta")
			tt := open(t, func() {
				ui.Box().Direction(tc.box).Children(func() { WidgetGrid(titles, WidgetGridOptions{}) })
			}, 500, 300)
			tt.SetDirection(tc.window)
			if err := tt.Focus("Alpha"); err != nil {
				t.Fatal(err)
			}
			tt.Key(ui.Alt, ui.KeyLeft)
			tt.Frame()
			holdsList(t, "titles", titles, tc.want...)
		})
	}
}

// Padding does not change a card's column.
func TestWidgetGridKeysPadded(t *testing.T) {
	ran := 0
	for _, pad := range []struct {
		name string
		room s.Attr
	}{
		{"8", s.Padding(8)},
		{"150", s.Padding(150)},
		{"200", s.Padding(200)},
		{"left only", s.Padding(0, 0, 0, 300)},
		{"right only", s.Padding(0, 300, 0, 0)},
	} {
		for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
			// on goes to the other column, off leaves the grid.
			on, off := ui.KeyRight, ui.KeyLeft
			if dir == ui.RightToLeft {
				on, off = off, on
			}
			for _, tc := range []struct {
				name, focus string
				key         ui.Key
				from, want  []string
			}{
				{"first outward", "Alpha", off, []string{"Alpha", "Beta"}, []string{"Alpha", "Beta"}},
				{"first across", "Alpha", on, []string{"Alpha", "Beta"}, []string{"Beta", "Alpha"}},
				{"second across", "Beta", off, []string{"Alpha", "Beta"}, []string{"Beta", "Alpha"}},
				{"odd one back", "Gamma", off, []string{"Alpha", "Beta", "Gamma"}, []string{"Alpha", "Gamma", "Beta"}},
				{"alone outward", "Alpha", off, []string{"Alpha"}, []string{"Alpha"}},
				{"alone across", "Alpha", on, []string{"Alpha"}, []string{"Alpha"}},
			} {
				t.Run(fmt.Sprintf("%s/%d/%s", pad.name, dir, tc.name), func(t *testing.T) {
					ran++
					titles, changes := list(tc.from...), 0
					tt := open(t, func() {
						ui.Box().Direction(dir).Children(func() {
							WidgetGrid(titles, WidgetGridOptions{}).Style(pad.room).OnChange(func() { changes++ })
						})
					}, 500, 300)
					if err := tt.Focus(tc.focus); err != nil {
						t.Fatal(err)
					}
					before := uitest.Baseline()
					tt.Key(ui.Alt, tc.key)
					tt.Frame()
					holdsList(t, "titles", titles, tc.want...)
					if slices.Equal(tc.from, tc.want) {
						uitest.Cues(t, before)
						if changes != 0 {
							t.Errorf("%d changes, want none", changes)
						}
					} else if changes != 1 {
						t.Errorf("%d changes, want 1", changes)
					}
				})
			}
		}
	}
	if ran == 0 {
		t.Fatal("ran no case")
	}
}

func TestWidgetGridIsolation(t *testing.T) {
	one, two := list("Alpha", "Beta"), list("Gamma", "Alpha")
	tt := open(t, func() {
		WidgetGrid(one, WidgetGridOptions{})
		WidgetGrid(two, WidgetGridOptions{})
	}, 500, 450)
	drag(t, tt, "Alpha", "Gamma")
	holdsList(t, "cross-grid drop, first", one, "Alpha", "Beta")
	holdsList(t, "cross-grid drop, second", two, "Gamma", "Alpha")
}

func TestReportExport(t *testing.T) {
	format, exported := ui.NewSignal("PDF"), ui.NewSignal(false)
	changes, exports := 0, 0
	tt := open(t, func() {
		ReportExport(format, []string{"PDF", "CSV"}, exported, func() { exports++ }, ReportExportOptions{}).OnChange(func() { changes++ })
	}, 500, 300)
	before := uitest.Baseline()
	uitest.Click(t, tt, "CSV")
	uitest.Click(t, tt, "Export")
	holds(t, "format", format, "CSV")
	holds(t, "exported", exported, true)
	uitest.Cues(t, before, sound.Select, sound.Success)
	if changes != 2 || exports != 1 {
		t.Errorf("%d changes and %d exports, want 2 and 1", changes, exports)
	}
	uitest.Rests(t, tt, "exported")
	uitest.Click(t, tt, "Export")
	if changes != 2 || exports != 2 {
		t.Errorf("a second export: %d changes and %d exports, want 2 and 2", changes, exports)
	}
	format.Set("PDF")
	tt.Frame()
	uitest.Rests(t, tt, "a format from outside")
	shows(t, tt, "PDF report ready")
	if !tt.Checked("PDF") || tt.Checked("CSV") || changes != 2 {
		t.Errorf("a format set from outside does not show, or counts: %d changes", changes)
	}
}

func TestInsights(t *testing.T) {
	cards := []Insight{{ID: "g", Title: "Growth", Body: "Revenue rose"}}
	tt := open(t, func() { Insights(cards, InsightsOptions{}) }, 500, 180)
	shows(t, tt, "Growth", "Revenue rose")
}

func TestAnomaly(t *testing.T) {
	points := []Point{{Label: "A", Value: 1}, {Label: "B", Value: 3}}
	tt := pulsing(t, func() { Anomaly(points, []int{1}, AnomalyOptions{}) }, 500, 250)
	moves(t, tt, "anomaly point")
}

// inked counts the pixels of ink in a box.
func inked(tt *ui.Tester, ink s.Color, x0, y0, x1, y1 int) (n int) {
	img := tt.Image()
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if got := img.RGBAAt(x, y); got.R == ink.R && got.G == ink.G && got.B == ink.B {
				n++
			}
		}
	}
	return n
}

func TestAnomalyPosition(t *testing.T) {
	points := []Point{{Label: "A", Value: 1}, {Label: "B", Value: 3}}
	tt := pulsing(t, func() { Anomaly(points, []int{1}, AnomalyOptions{}) }, 500, 400)
	head, row := uitest.Find(t, tt, "1 flagged"), uitest.Find(t, tt, "B")
	red := func(x0, x1 int) int {
		return inked(tt, ui.LightTheme().Danger, x0, int(head.Y+head.H), x1, int(row.Y))
	}
	if right, left := red(int(head.X+head.W)-40, int(head.X+head.W)), red(10, 60); right == 0 || left != 0 {
		t.Errorf("flag should sit at the last point: right %d, left %d", right, left)
	}
}

func TestAnomalyOffscreenValidation(t *testing.T) {
	panicking(t, "dashboard: Anomaly flag -1 must be a unique point index", func() {
		ui.NewTester(func() {
			ui.Box().Style(s.Height(1000))
			Anomaly([]Point{{Label: "A", Value: 1}, {Label: "B", Value: 2}}, []int{-1}, AnomalyOptions{})
		}, 500, 100)
	})
}

func TestScorecard(t *testing.T) {
	goals := []ScoreGoal{{ID: "r", Label: "Revenue", Current: 100, Target: 100}}
	tt := open(t, func() { Scorecard(goals, ScorecardOptions{}) }, 500, 180)
	shows(t, tt, "Revenue", "Met")
}

func TestHealthRing(t *testing.T) {
	tt := open(t, func() { HealthRing(90, HealthRingOptions{}) }, 500, 220)
	shows(t, tt, "Health", "Healthy")
	showsExactly(t, tt, "90")
}

func TestServerLoad(t *testing.T) {
	tt := open(t, func() { ServerLoad(60, 70, ServerLoadOptions{}) }, 500, 220)
	shows(t, tt, "CPU", "60%", "70%")
}

func TestQueue(t *testing.T) {
	tt := open(t, func() { Queue(3, 2, QueueOptions{}) }, 500, 180)
	shows(t, tt, "Waiting", "Running")
}

func TestErrorRate(t *testing.T) {
	tt := open(t, func() { ErrorRate(3, 2, ErrorRateOptions{}) }, 500, 180)
	shows(t, tt, "errors per minute", "Limit 2", "Over limit")
}

func TestErrorRateLimitLine(t *testing.T) {
	for _, limit := range []float64{2, 1e9} {
		tt := open(t, func() { ErrorRate(3, limit, ErrorRateOptions{}) }, 500, 300)
		r := uitest.Find(t, tt, "3.0")
		if inked(tt, ui.LightTheme().Text, int(r.X), int(r.Y+r.H+8), int(r.X)+20, int(r.Y+r.H+100)) == 0 {
			t.Errorf("limit %g: its line is missing", limit)
		}
	}
}

func TestLatency(t *testing.T) {
	tt := open(t, func() { Latency(10, 20, 30, LatencyOptions{}) }, 500, 180)
	shows(t, tt, "p50", "20 ms", "30 ms")
}

func TestSignups(t *testing.T) {
	days := []SignupDay{{ID: "m", Label: "Mon", Count: 10}}
	tt := open(t, func() { Signups(days, SignupsOptions{}) }, 500, 180)
	shows(t, tt, "Mon", "10")
}

func TestNPSWidget(t *testing.T) {
	tt := open(t, func() { NPSWidget(80, 0, 20, NPSWidgetOptions{}) }, 500, 300)
	shows(t, tt, "NPS 60", "Promoters")
}

func TestNPSWidgetOverflow(t *testing.T) {
	tt := open(t, func() { NPSWidget(math.MaxInt, 0, 0, NPSWidgetOptions{}) }, 500, 300)
	shows(t, tt, "NPS 100")
}

func TestNPSWidgetRounding(t *testing.T) {
	tt := open(t, func() { NPSWidget(100000000000314187, 0, 0, NPSWidgetOptions{}) }, 500, 300)
	shows(t, tt, "NPS 100")
}

func TestWelcomeBanner(t *testing.T) {
	tt := open(t, func() { WelcomeBanner("Good morning", "3 tasks today", WelcomeBannerOptions{}) }, 500, 220)
	shows(t, tt, "Good morning", "3 tasks today")
}
