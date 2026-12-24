package dashboard

import (
	"fmt"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestWidgetFrameRefreshReloadsBody(t *testing.T) {
	tt := open(t, func() { WidgetFrame("Signups", WidgetFrameOptions{}, func() { ui.Text("1,246") }) }, 500, 300)
	uitest.Click(t, tt, "Widget actions")
	if err := tt.ChooseMenuItem("Refresh"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	r := uitest.Find(t, tt, "1,246")
	tt.Advance(40 * time.Millisecond)
	mid := tt.Image()
	uitest.Settles(t, tt, "the body")
	end, moved := tt.Image(), 0
	for y := int(r.Y) - 4; y < int(r.Y+r.H)+4; y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if mid.RGBAAt(x, y) != end.RGBAAt(x, y) {
				moved++
			}
		}
	}
	if moved == 0 {
		t.Error("the body did not reload on refresh")
	}
}

func TestWidgetGridHighlightsDropTarget(t *testing.T) {
	titles := list("Revenue", "Churn")
	tt := open(t, func() { WidgetGrid(titles, WidgetGridOptions{}) }, 500, 300)
	a, b := uitest.Find(t, tt, "Revenue"), uitest.Find(t, tt, "Churn")
	before := tt.Image().RGBAAt(int(b.X+b.W-6), int(b.Y+b.H/2))
	// The ghost then covers only the target's left side.
	onto := ui.Point{X: b.X + 8, Y: b.Y + b.H/2}
	tt.Press(ui.Point{X: a.X + a.W - 8, Y: a.Y + a.H/2}, 0)
	tt.MoveTo(onto)
	tt.Advance(time.Second)
	over := tt.Image().RGBAAt(int(b.X+b.W-6), int(b.Y+b.H/2))
	tt.Release(onto)
	tt.Frame()
	if over == before {
		t.Error("the drop target does not light up under a drag")
	}
	holdsList(t, "titles", titles, "Churn", "Revenue")
	panicsSaying(t, "WidgetGrid name", func() { WidgetGrid(list("A", "A"), WidgetGridOptions{}) })
	panicsSaying(t, "dashboard: WidgetGrid needs widgets", func() { WidgetGrid(nil, WidgetGridOptions{}) })
}

func TestReportExportDoneState(t *testing.T) {
	format, exported := ui.NewSignal("PDF"), ui.NewSignal(false)
	tt := open(t, func() { ReportExport(format, []string{"PDF", "CSV"}, exported, func() {}, ReportExportOptions{}) }, 500, 400)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Export")
	uitest.Settles(t, tt, "the banner")
	holds(t, "exported", exported, true)
	shows(t, tt, "PDF report ready")
	uitest.Click(t, tt, "CSV")
	uitest.Settles(t, tt, "a new format")
	holds(t, "exported after a new format", exported, false)
	lacks(t, tt, "report ready")
	uitest.Cues(t, before, sound.Success, sound.Select)
	panicsSaying(t, `format "DOCX"`, func() {
		ReportExport(ui.NewSignal("DOCX"), []string{"PDF"}, exported, func() {}, ReportExportOptions{})
	})
}

func TestRangeBarStepsByItsLength(t *testing.T) {
	first := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	start, end, compare := ui.NewSignal(first), ui.NewSignal(first.AddDate(0, 0, 14)), ui.NewSignal(false)
	tt := open(t, func() { RangeBar(start, end, compare, RangeBarOptions{}) }, 600, 200)
	shows(t, tt, "14 days", "Oct 1, 2026 – Oct 15, 2026")
	uitest.Click(t, tt, "Next")
	if start.Peek().Day() != 15 || end.Peek().Day() != 29 {
		t.Errorf("stepped to %v – %v", start.Peek(), end.Peek())
	}
	far0, far1 := time.Date(1700, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2300, 1, 1, 0, 0, 0, 0, time.UTC)
	want := fmt.Sprintf("%d days", (far1.Unix()-far0.Unix())/86400)
	one, day := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	ft := open(t, func() {
		RangeBar(ui.NewSignal(far0), ui.NewSignal(far1), compare, RangeBarOptions{})
		RangeBar(ui.NewSignal(one), ui.NewSignal(day), compare, RangeBarOptions{Compare: "Versus"})
	}, 600, 300)
	showsExactly(t, ft, want, "1 day")
}

func TestChurnRiseReadsRed(t *testing.T) {
	points := []Point{{Label: "Sep", Value: 2}, {Label: "Oct", Value: 2.5}}
	tt := open(t, func() { Churn(2.5, points, ChurnOptions{}) }, 500, 300)
	shows(t, tt, "+0.5 pts")
}

func TestAnomalyFlags(t *testing.T) {
	points := []Point{{Label: "14:00", Value: 400}, {Label: "14:05", Value: 1180}, {Label: "14:10", Value: 410}}
	tt := pulsing(t, func() { Anomaly(points, []int{1}, AnomalyOptions{}) }, 500, 400)
	shows(t, tt, "1 flagged", "14:05", "1,180")
	panicsSaying(t, "unique point index", func() { Anomaly(points, []int{1, 1}, AnomalyOptions{}) })
}

func TestScorecardAndHealthBands(t *testing.T) {
	goals := []ScoreGoal{{ID: "a", Label: "ARR", Current: 14, Target: 10}, {ID: "c", Label: "CSAT", Current: 91, Target: 95}}
	tt := open(t, func() { Scorecard(goals, ScorecardOptions{}) }, 500, 300)
	shows(t, tt, "1 of 2 met", "91 of 95")
	showsExactly(t, tt, "Met", "Behind")
	panicsSaying(t, "Scorecard name", func() {
		Scorecard([]ScoreGoal{{ID: "a", Label: "A", Target: 1}, {ID: "b", Label: "A", Target: 1}}, ScorecardOptions{})
	})
	for score, band := range map[int]string{80: "Healthy", 79: "Needs attention", 50: "Needs attention", 49: "Critical"} {
		ht := uitest.Open(t, uitest.Padded(func() { HealthRing(score, HealthRingOptions{}) }), 500, 300)
		ht.Frame()
		showsExactly(t, ht, band)
	}
}

func TestQueueLatencyAndSignups(t *testing.T) {
	days := list(SignupDay{ID: "m", Label: "Mon", Count: 1200}, SignupDay{ID: "t", Label: "Tue", Count: 34})
	tt := open(t, func() {
		Queue(1284, 36, QueueOptions{})
		Latency(84, 212, 1480, LatencyOptions{})
		Signups(days, SignupsOptions{})
	}, 600, 1000)
	shows(t, tt, "1,284", "36", "84 ms", "1.48 s", "1,234 total", "Tue")
	mon := uitest.Find(t, tt, "Mon")
	hover(tt, mon.X+mon.W/2, mon.Y-30)
	showsExactly(t, tt, "1,200")
	// The hovered day leaves: the last one reads again.
	days.Set([]SignupDay{{ID: "t", Label: "Tue", Count: 34}})
	tt.Advance(time.Second)
	showsExactly(t, tt, "34")
	panicsSaying(t, "Queue", func() { Queue(1<<62, 1<<62, QueueOptions{}) })
	panicsSaying(t, "p50 ≤ p95 ≤ p99", func() { Latency(10, 5, 20, LatencyOptions{}) })
}

func TestErrorRateMRRNPSAndBanner(t *testing.T) {
	tt := open(t, func() {
		ErrorRate(1, 2, ErrorRateOptions{History: func() []float64 { return []float64{1, 3, 1} }})
		MRR(1000, 100, 0, 1100, "USD", MRROptions{})
		NPSWidget(50, 25, 25, NPSWidgetOptions{})
		WelcomeBanner("Good morning", "All green.", WelcomeBannerOptions{
			Stats: func() []BannerStat { return []BannerStat{{ID: "s", Label: "Signups", Value: "241"}} }})
	}, 600, 1400)
	shows(t, tt, "Within limit", "Net new USD -1,000.00", "NPS 25", "50%", "Signups", "241")
	panicsSaying(t, "at most four stats", func() {
		WelcomeBanner("Hi", "Day", WelcomeBannerOptions{Stats: func() []BannerStat { return make([]BannerStat, 5) }})
	})
}

func TestInsightsEmptyAndMetric(t *testing.T) {
	cards := list[Insight]()
	tt := open(t, func() { Insights(cards, InsightsOptions{}) }, 500, 400)
	shows(t, tt, "No insights yet")
	cards.Set([]Insight{{ID: "t", Title: "Trials up", Body: "More trials.", Metric: "+18%"}})
	tt.Frame()
	uitest.Settles(t, tt, "a new card")
	shows(t, tt, "+18%")
	lacks(t, tt, "No insights yet")
}
