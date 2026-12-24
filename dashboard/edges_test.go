package dashboard

import (
	"math"
	"slices"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var width320 = s.Width(320)

func TestCountsStayExactPast2To53(t *testing.T) {
	big := 1<<53 + 1
	tt := pulsing(t, func() {
		Realtime(big, RealtimeOptions{})
		TopPages([]PageView{{ID: "a", Path: "/a", Views: big}, {ID: "b", Path: "/b", Views: 1}}, TopPagesOptions{})
		Leaders([]Leader{{ID: "ana", Name: "Ana", Score: big}}, LeadersOptions{})
	}, 600, 900)
	if n := len(slices.DeleteFunc(tt.Texts(), func(s string) bool { return s != "9,007,199,254,740,993" })); n != 3 || !tt.HasText("9,007,199,254,740,994 views") {
		t.Errorf("texts %q", tt.Texts())
	}
	panicsSaying(t, "TopPages total overflows", func() {
		TopPages([]PageView{{ID: "a", Path: "/a", Views: math.MaxInt}, {ID: "b", Path: "/b", Views: 1}}, TopPagesOptions{})
	})
}

func TestGoalPercentOverflow(t *testing.T) {
	panicsSaying(t, `GoalProgress "Q1" percent overflows`, func() {
		GoalProgress([]Goal{{ID: "q", Quarter: "Q1", Current: 1, Target: 1e-308}}, GoalProgressOptions{})
	})
}

func TestRevenueSwitchFitsNarrowCard(t *testing.T) {
	period := ui.NewSignal("Day")
	points := []Point{{Label: "a", Value: 1}, {Label: "b", Value: 2}}
	tt := open(t, narrow(func() {
		Revenue(points, "USD", period, []string{"Day", "Week", "Month", "Quarter", "Half", "Year"}, RevenueOptions{})
	}), 500, 500)
	last := uitest.Find(t, tt, "Year")
	if last.X+last.W > 10+320+0.5 || last.W <= 0 {
		t.Fatalf("Year at %v runs past the 320 card", last)
	}
	uitest.Click(t, tt, "Year")
	holds(t, "period", period, "Year")
}

func TestCohortDenseAndLongLabel(t *testing.T) {
	values := make([]float64, 12)
	for i := range values {
		values[i] = 1 - float64(i)/100
	}
	long := "Customers who signed up during the August launch week"
	tt := open(t, narrow(func() {
		Cohort([]CohortRow{{ID: "a", Label: long, Size: 10, Values: values}}, CohortOptions{})
	}), 500, 400)
	a, b := uitest.Find(t, tt, "100%"), uitest.Find(t, tt, "99%")
	if a.X+a.W > b.X {
		t.Errorf("cells overlap: %v then %v", a, b)
	}
	hover(tt, b.X+b.W/2, b.Y+b.H/2)
	r := uitest.Find(t, tt, long+" · Week 1 · 99%")
	if r.X+r.W > 10+320+0.5 {
		t.Errorf("readout %v runs past the 320 card", r)
	}
}

func TestPanicsNameTheCaller(t *testing.T) {
	panicsSaying(t, `MetricTile "MRR"`, func() { MetricTile("MRR", "$1", "+1%", []float64{1}, MetricTileOptions{}) })
	panicsSaying(t, `MetricTile "MRR" value`, func() { MetricTile("MRR", "$1", "+1%", []float64{1, math.NaN()}, MetricTileOptions{}) })
	panicsSaying(t, `Incident "Checkout errors"`, func() { Incident("Checkout errors", []IncidentEvent(nil), IncidentOptions{}) })
	panicsSaying(t, `KPIGrid tile "Revenue"`, func() {
		KPIGrid([]KPI{{ID: "r", Label: "Revenue", Value: "1", Points: []float64{1, math.Inf(1)}}})
	})
}

func TestAnotherSpacing(t *testing.T) {
	var c *ui.Context
	tt := open(t, func() {
		c = ui.Current()
		Signups([]SignupDay{{ID: "m", Label: "Mon", Count: 3}}, SignupsOptions{})
		Cohort([]CohortRow{{ID: "a", Label: "Aug", Values: slices.Repeat([]float64{1}, 12)}}, CohortOptions{})
	}, 500, 700)
	check := func(at string, chart, pitch float32) {
		t.Helper()
		h := plotAt(t, tt, ui.RoleImage, "Signups").H
		a, b := uitest.Find(t, tt, "Week 1"), uitest.Find(t, tt, "Week 2")
		if math.Abs(float64(h-chart)) > 0.1 || math.Abs(float64(b.X-a.X-pitch)) > 0.1 {
			t.Errorf("at %s the chart is %v high, columns %v apart; want %v, %v", at, h, b.X-a.X, chart, pitch)
		}
	}
	check("4", 104, 46)
	theme := ui.LightTheme()
	theme.Spacing = 5
	c.SetTheme(theme)
	uitest.Rests(t, tt, "another spacing")
	check("5", 130, 57.5)
}

// plotCase is a plot and a change it shows.
type plotCase struct {
	name   string
	view   func()
	role   ui.AccessRole
	plot   string
	change func()
}

func plotCases() []plotCase {
	points := list(Point{"a", 1}, Point{"b", 5}, Point{"c", 2})
	values, past := []Point{{"a", 9}, {"b", 1}, {"c", 1}, {"d", 6}}, list(1.0, 3, 1)
	counts, rate, score := list(4, 9, 2), ui.NewSignal(1.0), ui.NewSignal(90.0)
	return []plotCase{
		{"churn", func() { Churn(1, points, ChurnOptions{}) }, ui.RoleImage, "Churn rate", func() { points.Set(values) }},
		{"anomaly", func() { Anomaly(points, []int{0}, AnomalyOptions{}) }, ui.RoleImage, "Anomalies",
			func() { points.Set([]Point{{"a", 5}, {"b", 1}}) }},
		{"errors", func() { ErrorRate(1, 2, ErrorRateOptions{History: past.Get}) }, ui.RoleImage, "Error rate",
			func() { past.Set([]float64{4, 0, 1, 2}) }},
		{"visitors", func() { Realtime(9, RealtimeOptions{History: counts.Get}) }, ui.RoleImage, "Visitors now",
			func() { counts.Set([]int{9, 1}) }},
		{"queue", func() { Queue(9, rate, QueueOptions{}) }, ui.RoleImage, "Job queue", func() { rate.Set(20) }},
		{"latency", func() { Latency(rate, 30, 60, LatencyOptions{}) }, ui.RoleImage, "Latency", func() { rate.Set(10) }},
		{"load", func() { ServerLoad(score, 10, ServerLoadOptions{}) }, ui.RoleMeter, "CPU", func() { score.Set(20) }},
		{"nps", func() { NPSWidget(score, 1, 30, NPSWidgetOptions{}) }, ui.RoleImage, "Net Promoter Score", func() { score.Set(2) }},
		{"ring", func() { HealthRing(score, HealthRingOptions{}) }, ui.RoleMeter, "Health", func() { score.Set(60) }},
	}
}
