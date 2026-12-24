package gallery

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/dashboard"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var dashboardEntries2 = []Entry{
	{ID: 1074, Name: "Churn", Category: "dashboard", Summary: "Churn rate with trend.", Demo: demoChurn},
	{ID: 1075, Name: "MRR", Category: "dashboard", Summary: "MRR with new, expansion, churn.", Demo: demoMRR},
	{ID: 1076, Name: "RangeBar", Category: "dashboard", Summary: "Date range and compare toggle; cue Select.", Demo: demoRangeBar},
	{ID: 1077, Name: "WidgetFrame", Category: "dashboard", Summary: "Titled widget with menu and refresh; cue Tap.", Demo: demoWidgetFrame},
	{ID: 1078, Name: "WidgetGrid", Category: "dashboard", Summary: "Widgets reordered by drag; cue Drop.", Demo: demoWidgetGrid},
	{ID: 1079, Name: "ReportExport", Category: "dashboard", Summary: "Format choices and export; cue Success.", Demo: demoReportExport},
	{ID: 1080, Name: "Insights", Category: "dashboard", Summary: "Generated insight cards.", Demo: demoInsights},
	{ID: 1081, Name: "Anomaly", Category: "dashboard", Summary: "Chart with flagged points pulsing.", Demo: demoAnomaly},
	{ID: 1082, Name: "Scorecard", Category: "dashboard", Summary: "Goals with status per row.", Demo: demoScorecard},
	{ID: 1083, Name: "HealthRing", Category: "dashboard", Summary: "Overall health ring.", Demo: demoHealthRing},
	{ID: 1084, Name: "ServerLoad", Category: "dashboard", Summary: "CPU and memory bars that move.", Demo: demoServerLoad},
	{ID: 1085, Name: "Queue", Category: "dashboard", Summary: "Jobs waiting and running.", Demo: demoQueue},
	{ID: 1086, Name: "ErrorRate", Category: "dashboard", Summary: "Errors per minute with limit line.", Demo: demoErrorRate},
	{ID: 1087, Name: "Latency", Category: "dashboard", Summary: "p50, p95, p99 values.", Demo: demoLatency},
	{ID: 1088, Name: "Signups", Category: "dashboard", Summary: "Signups by day bars.", Demo: demoSignups},
	{ID: 1089, Name: "NPSWidget", Category: "dashboard", Summary: "Promoters, passives, detractors.", Demo: demoNPSWidget},
	{ID: 1090, Name: "WelcomeBanner", Category: "dashboard", Summary: "Greeting with the day's summary.", Demo: demoWelcomeBanner},
}

func init() { register(dashboardEntries2...) }

func demoChurn(log func(string)) {
	points := []dashboard.Point{{Label: "May", Value: 3.4}, {Label: "Jun", Value: 3.1}, {Label: "Jul", Value: 3.3},
		{Label: "Aug", Value: 2.9}, {Label: "Sep", Value: 2.6}, {Label: "Oct", Value: 2.3}}
	ui.Column().Style(s.Width(380)).Children(func() {
		dashboard.Churn(2.3, points, dashboard.ChurnOptions{Title: "Monthly logo churn", Note: func() string { return "41 of 1,782 accounts" }})
	})
}

func demoMRR(log func(string)) {
	ui.Column().Style(s.Width(400)).Children(func() {
		dashboard.MRR(128400, 9820, 4310, 3630, "USD", dashboard.MRROptions{Title: "MRR · October"})
	})
}

func demoRangeBar(log func(string)) {
	start := ui.NewSignal(time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC))
	end := ui.NewSignal(time.Date(2026, 10, 8, 0, 0, 0, 0, time.UTC))
	compare := ui.NewSignal(false)
	ui.Column().Style(s.Width(500)).Children(func() {
		dashboard.RangeBar(start, end, compare, dashboard.RangeBarOptions{}).
			OnChange(func() { log(fmt.Sprintf("%v %v", start.Peek().Day(), compare.Peek())) })
	})
}

func demoWidgetFrame(log func(string)) {
	ui.Column().Style(s.Width(400)).Children(func() {
		dashboard.WidgetFrame("Signups this week", dashboard.WidgetFrameOptions{Icon: "user-plus", Note: func() string { return "Updated 2m ago" }}, func() {
			ui.Text("1,246").Style(s.FontWeight(s.Bold), s.FontSize(28))
			ui.Text("Up 9% on last week, led by Thursday's launch post.").Style(s.FontSize(13))
		}).OnChange(func() { log("refreshed") })
	})
}

func demoWidgetGrid(log func(string)) {
	titles := ui.NewSignalFunc([]string{"Revenue", "Active users", "Churn", "Top pages"}, nil)
	ui.Column().Style(s.Width(460)).Children(func() {
		dashboard.WidgetGrid(titles, dashboard.WidgetGridOptions{}).OnChange(func() { log(fmt.Sprint(titles.Peek())) })
	})
}

func demoReportExport(log func(string)) {
	format, exported := ui.NewSignal("PDF"), ui.NewSignal(false)
	ui.Column().Style(s.Width(400)).Children(func() {
		dashboard.ReportExport(format, []string{"PDF", "CSV", "XLSX", "JSON"}, exported,
			func() { log("exported " + format.Peek()) }, dashboard.ReportExportOptions{Title: "Export Q3 board report"}).
			OnChange(func() {
				// An export changes exported, a new format clears it.
				if !exported.Peek() {
					log("format " + format.Peek())
				}
			})
	})
}

func demoInsights(log func(string)) {
	cards := []dashboard.Insight{
		{ID: "Trial conversion is up", Title: "Trial conversion is up", Body: "Teams that invite a colleague in week one convert at twice the rate.", Icon: "trending-up", Metric: "+18%"},
		{ID: "Checkout errors cluster in Europe", Title: "Checkout errors cluster in Europe", Body: "71% of failed payments this week came from eu-west-1.", Icon: "triangle-alert", Metric: "-4.2%"},
		{ID: "Docs drive signups", Title: "Docs drive signups", Body: "Visitors from /docs/getting-started sign up 3.1× more than the site average.", Icon: "book-open", Metric: "3.1×"},
	}
	ui.Column().Style(s.Width(440)).Children(func() { dashboard.Insights(cards, dashboard.InsightsOptions{}) })
}

func demoAnomaly(log func(string)) {
	values := []float64{410, 432, 418, 445, 1180, 452, 437, 461, 448, 120, 470, 466}
	points := make([]dashboard.Point, len(values))
	for i, v := range values {
		points[i] = dashboard.Point{Label: fmt.Sprintf("Oct %d · 14:%02d", 24, i*5), Value: v}
	}
	ui.Column().Style(s.Width(440)).Children(func() {
		dashboard.Anomaly(points, []int{4, 9}, dashboard.AnomalyOptions{Title: "Requests per second"})
	})
}

func demoScorecard(log func(string)) {
	goals := []dashboard.ScoreGoal{{ID: "New ARR", Label: "New ARR", Current: 1.42e6, Target: 1.3e6}, {ID: "Net revenue retention", Label: "Net revenue retention", Current: 112, Target: 110},
		{ID: "Enterprise logos", Label: "Enterprise logos", Current: 14, Target: 18}, {ID: "Support CSAT", Label: "Support CSAT", Current: 91, Target: 95}}
	ui.Column().Style(s.Width(440)).Children(func() { dashboard.Scorecard(goals, dashboard.ScorecardOptions{Title: "Q3 scorecard"}) })
}

func demoHealthRing(log func(string)) {
	ui.Column().Style(s.Width(380)).Children(func() {
		dashboard.HealthRing(86, dashboard.HealthRingOptions{Label: "Platform health", Note: func() string { return "2 of 14 checks degraded: webhooks and email." }})
	})
}

func demoServerLoad(log func(string)) {
	tick := dashboardSeconds()
	cpu := []float64{42, 58, 71, 64, 49, 83, 92, 76}
	mem := []float64{61, 62, 64, 66, 65, 68, 71, 70}
	ui.Column().Style(s.Width(380)).Children(func() {
		dashboard.ServerLoad(func() float64 { return cpu[tick.Get()%len(cpu)] }, func() float64 { return mem[tick.Get()%len(mem)] },
			dashboard.ServerLoadOptions{Host: "api-prod-3"})
	})
}

func demoQueue(log func(string)) {
	ui.Column().Style(s.Width(380)).Children(func() {
		dashboard.Queue(1284, 36, dashboard.QueueOptions{Title: "Email delivery queue"})
	})
}

func demoErrorRate(log func(string)) {
	history := []float64{0.8, 1.1, 0.9, 1.4, 2.6, 3.4, 2.2, 1.6, 1.2, 1.0, 1.3, 2.4}
	ui.Column().Style(s.Width(420)).Children(func() {
		dashboard.ErrorRate(2.4, 2, dashboard.ErrorRateOptions{Title: "Checkout errors", History: func() []float64 { return history }})
	})
}

func demoLatency(log func(string)) {
	ui.Column().Style(s.Width(400)).Children(func() {
		dashboard.Latency(84, 212, 1480, dashboard.LatencyOptions{Title: "API latency · last hour"})
	})
}

func demoSignups(log func(string)) {
	days := []dashboard.SignupDay{{ID: "Mon", Label: "Mon", Count: 184}, {ID: "Tue", Label: "Tue", Count: 212}, {ID: "Wed", Label: "Wed", Count: 198},
		{ID: "Thu", Label: "Thu", Count: 241}, {ID: "Fri", Label: "Fri", Count: 226}, {ID: "Sat", Label: "Sat", Count: 97}, {ID: "Sun", Label: "Sun", Count: 88}}
	ui.Column().Style(s.Width(400)).Children(func() { dashboard.Signups(days, dashboard.SignupsOptions{Title: "Signups this week"}) })
}

func demoNPSWidget(log func(string)) {
	ui.Column().Style(s.Width(400)).Children(func() { dashboard.NPSWidget(412, 168, 96, dashboard.NPSWidgetOptions{}) })
}

func demoWelcomeBanner(log func(string)) {
	stats := []dashboard.BannerStat{{ID: "New signups", Label: "New signups", Value: "241"}, {ID: "Open tickets", Label: "Open tickets", Value: "12"}, {ID: "MRR", Label: "MRR", Value: "$128k"}}
	ui.Column().Style(s.Width(500)).Children(func() {
		dashboard.WelcomeBanner("Good morning, Maya", "Three deploys went out overnight and every check is green.",
			dashboard.WelcomeBannerOptions{Stats: func() []dashboard.BannerStat { return stats }})
	})
}
