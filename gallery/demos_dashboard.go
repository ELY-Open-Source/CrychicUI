package gallery

import (
	"fmt"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/dashboard"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var dashboardEntries = []Entry{
	{ID: 1056, Name: "KPIGrid", Category: "dashboard", Summary: "Grid of KPI tiles; values roll.", Demo: demoKPIGrid},
	{ID: 1057, Name: "MetricTile", Category: "dashboard", Summary: "Value, delta and sparkline.", Demo: demoMetricTile},
	{ID: 1058, Name: "GoalProgress", Category: "dashboard", Summary: "Goal bars by quarter.", Demo: demoGoalProgress},
	{ID: 1059, Name: "Revenue", Category: "dashboard", Summary: "Revenue card with chart and period select; cue Select.", Demo: demoRevenue},
	{ID: 1060, Name: "Users", Category: "dashboard", Summary: "Active users with chart.", Demo: demoUsers},
	{ID: 1061, Name: "Conversion", Category: "dashboard", Summary: "Funnel with rates.", Demo: demoConversion},
	{ID: 1062, Name: "Traffic", Category: "dashboard", Summary: "Sources with shares.", Demo: demoTraffic},
	{ID: 1063, Name: "TopPages", Category: "dashboard", Summary: "Pages with views bars.", Demo: demoTopPages},
	{ID: 1064, Name: "Realtime", Category: "dashboard", Summary: "Live visitor count that ticks.", Demo: demoRealtime},
	{ID: 1065, Name: "ActivityFeed", Category: "dashboard", Summary: "Recent events stream; slide in.", Demo: demoActivityFeed},
	{ID: 1066, Name: "Leaders", Category: "dashboard", Summary: "Top performers with ranks.", Demo: demoLeaders},
	{ID: 1067, Name: "Uptime", Category: "dashboard", Summary: "Day bars colored by status.", Demo: demoUptime},
	{ID: 1068, Name: "StatusGrid", Category: "dashboard", Summary: "Services as colored cells.", Demo: demoStatusGrid},
	{ID: 1069, Name: "Incident", Category: "dashboard", Summary: "Incident card with timeline.", Demo: demoIncident},
	{ID: 1070, Name: "SLA", Category: "dashboard", Summary: "Met percentage against target.", Demo: demoSLA},
	{ID: 1071, Name: "Regions", Category: "dashboard", Summary: "Regions with values bars.", Demo: demoRegions},
	{ID: 1072, Name: "Devices", Category: "dashboard", Summary: "Desktop, mobile, tablet shares.", Demo: demoDevices},
	{ID: 1073, Name: "Cohort", Category: "dashboard", Summary: "Retention grid shaded.", Demo: demoCohort},
}

func init() { register(dashboardEntries...) }

func demoKPIGrid(log func(string)) {
	tiles := []dashboard.KPI{
		{ID: "Revenue", Label: "Revenue", Value: "$48.2k", Delta: "+12.4%", Icon: "dollar-sign", Points: []float64{31, 34, 33, 38, 41, 44, 48}},
		{ID: "Active users", Label: "Active users", Value: "8,941", Delta: "+5.1%", Icon: "users", Points: []float64{80, 82, 85, 84, 86, 88, 89}},
		{ID: "Churn", Label: "Churn", Value: "2.3%", Delta: "-0.4%", Icon: "user-minus", Points: []float64{3.1, 2.9, 2.8, 2.7, 2.5, 2.4, 2.3}},
		{ID: "Avg. session", Label: "Avg. session", Value: "6m 12s", Delta: "+0.8%", Icon: "timer", Points: []float64{5.8, 6, 5.9, 6.1, 6, 6.2, 6.2}},
	}
	ui.Column().Style(s.Width(500)).Children(func() { dashboard.KPIGrid(tiles) })
}

func demoMetricTile(log func(string)) {
	ui.Column().Style(s.Width(360)).Children(func() {
		dashboard.MetricTile("Monthly recurring revenue", "$128,400", "+8.2%",
			[]float64{96, 101, 104, 109, 112, 118, 121, 128}, dashboard.MetricTileOptions{Icon: "trending-up", Note: func() string { return "vs. $118,700 last month" }})
	})
}

func demoGoalProgress(log func(string)) {
	goals := []dashboard.Goal{{ID: "Q1 2026", Quarter: "Q1 2026", Current: 1240, Target: 1200}, {ID: "Q2 2026", Quarter: "Q2 2026", Current: 1310, Target: 1400},
		{ID: "Q3 2026", Quarter: "Q3 2026", Current: 1590, Target: 1600}, {ID: "Q4 2026", Quarter: "Q4 2026", Current: 640, Target: 1800}}
	ui.Column().Style(s.Width(400)).Children(func() {
		dashboard.GoalProgress(goals, dashboard.GoalProgressOptions{Title: "New customers"})
	})
}

func demoRevenue(log func(string)) {
	period := ui.NewSignal("Week")
	sets := map[string][]dashboard.Point{
		"Week": {{Label: "Mon", Value: 6120}, {Label: "Tue", Value: 7340}, {Label: "Wed", Value: 6980}, {Label: "Thu", Value: 8210},
			{Label: "Fri", Value: 9050}, {Label: "Sat", Value: 5430}, {Label: "Sun", Value: 4980}},
		"Month": {{Label: "Oct 1", Value: 41200}, {Label: "Oct 8", Value: 44800}, {Label: "Oct 15", Value: 43100}, {Label: "Oct 22", Value: 48110}},
		"Year": {{Label: "Nov 2025", Value: 98000}, {Label: "Feb", Value: 121000}, {Label: "May", Value: 134000},
			{Label: "Aug", Value: 152000}, {Label: "Oct 2026", Value: 176500}},
	}
	ui.Column().Style(s.Width(460)).Children(func() {
		dashboard.Revenue(func() []dashboard.Point { return sets[period.Get()] }, "USD", period, []string{"Week", "Month", "Year"}, dashboard.RevenueOptions{}).
			OnChange(func() { log("period " + period.Peek()) })
	})
}

func demoUsers(log func(string)) {
	counts := []float64{3120, 3380, 3290, 3510, 3720, 2410, 2280, 3460, 3640, 3590, 3810, 3920, 2560, 2490}
	points := make([]dashboard.Point, len(counts))
	for i, v := range counts {
		points[i] = dashboard.Point{Label: fmt.Sprintf("Oct %d", 11+i), Value: v}
	}
	ui.Column().Style(s.Width(440)).Children(func() { dashboard.Users(points, dashboard.UsersOptions{Title: "Daily active users"}) })
}

func demoConversion(log func(string)) {
	stages := []dashboard.FunnelStage{{ID: "Visited pricing", Label: "Visited pricing", Count: 18420}, {ID: "Started trial", Label: "Started trial", Count: 4210},
		{ID: "Invited a teammate", Label: "Invited a teammate", Count: 1960}, {ID: "Became paying", Label: "Became paying", Count: 742}}
	ui.Column().Style(s.Width(420)).Children(func() {
		dashboard.Conversion(stages, dashboard.ConversionOptions{Title: "Trial funnel"})
	})
}

func demoTraffic(log func(string)) {
	sources := []dashboard.Share{{ID: "Organic search", Name: "Organic search", Icon: "search", Share: 0.42}, {ID: "Direct", Name: "Direct", Icon: "mouse-pointer-click", Share: 0.24},
		{ID: "Referral", Name: "Referral", Icon: "link", Share: 0.16}, {ID: "Social", Name: "Social", Icon: "share-2", Share: 0.11}, {ID: "Email", Name: "Email", Icon: "mail", Share: 0.07}}
	ui.Column().Style(s.Width(400)).Children(func() { dashboard.Traffic(sources, dashboard.TrafficOptions{}) })
}

func demoTopPages(log func(string)) {
	pages := []dashboard.PageView{{ID: "/pricing", Path: "/pricing", Views: 28410}, {ID: "/docs/getting-started", Path: "/docs/getting-started", Views: 19230},
		{ID: "/blog/launch-week-2026", Path: "/blog/launch-week-2026", Views: 12880}, {ID: "/changelog", Path: "/changelog", Views: 7640}, {ID: "/careers", Path: "/careers", Views: 3120}}
	ui.Column().Style(s.Width(420)).Children(func() { dashboard.TopPages(pages, dashboard.TopPagesOptions{}) })
}

func demoRealtime(log func(string)) {
	tick := dashboardSeconds()
	wave := []int{0, 3, 5, 2, -1, -4, -2, 1, 4, 6, 3, 0, -3, -5, -2}
	history := func() []int {
		out := make([]int, 20)
		for i := range out {
			out[i] = 128 + wave[(tick.Get()+i)%len(wave)]
		}
		return out
	}
	ui.Column().Style(s.Width(360)).Children(func() {
		dashboard.Realtime(func() float64 { return float64(history()[19]) },
			dashboard.RealtimeOptions{Note: func() string { return "on acme.dev in the last 30 minutes" }, History: history})
	})
}

func demoActivityFeed(log func(string)) {
	events := []dashboard.Activity{
		{ID: "e1", Actor: "Maya Chen", Text: "deployed api v2.14.0 to production", Time: "2m"},
		{ID: "e2", Icon: "credit-card", Text: "Northwind Traders upgraded to the Business plan", Time: "18m"},
		{ID: "e3", Actor: "Diego Alvarez", Text: "closed 4 issues in Billing", Time: "1h"},
		{ID: "e4", Icon: "triangle-alert", Text: "Error rate on /checkout crossed 2%", Time: "2h"},
		{ID: "e5", Actor: "Priya Raman", Text: "invited 3 people to Acme Design", Time: "3h"},
	}
	ui.Column().Style(s.Width(440)).Children(func() { dashboard.ActivityFeed(events, dashboard.ActivityFeedOptions{}) })
}

func demoLeaders(log func(string)) {
	people := []dashboard.Leader{{ID: "Sofia Okafor", Name: "Sofia Okafor", Detail: "Enterprise, EMEA", Score: 412000}, {ID: "James Whitfield", Name: "James Whitfield", Detail: "Mid-market", Score: 365500},
		{ID: "Aiko Tanaka", Name: "Aiko Tanaka", Detail: "Enterprise, APAC", Score: 318200}, {ID: "Lucas Moreau", Name: "Lucas Moreau", Detail: "SMB", Score: 241900},
		{ID: "Hannah Becker", Name: "Hannah Becker", Detail: "Mid-market", Score: 198400}}
	ui.Column().Style(s.Width(420)).Children(func() {
		dashboard.Leaders(people, dashboard.LeadersOptions{Title: "Q3 bookings (USD)"})
	})
}

func demoUptime(log func(string)) {
	days := make([]dashboard.UptimeDay, 45)
	for i := range days {
		days[i] = dashboard.UptimeDay{ID: strconv.Itoa(i), Label: time.Date(2026, 9, 10+i, 0, 0, 0, 0, time.UTC).Format("Jan 2")}
	}
	days[12].Status, days[13].Status, days[31].Status = dashboard.Degraded, dashboard.Down, dashboard.Degraded
	ui.Column().Style(s.Width(460)).Children(func() { dashboard.Uptime(days, dashboard.UptimeOptions{Title: "api.acme.dev"}) })
}

func demoStatusGrid(log func(string)) {
	services := []dashboard.Service{{ID: "API", Name: "API", Detail: "42 ms"}, {ID: "Dashboard", Name: "Dashboard", Detail: "118 ms"},
		{ID: "Webhooks", Name: "Webhooks", Detail: "Delayed 4 min", Status: dashboard.Degraded}, {ID: "Search", Name: "Search", Detail: "61 ms"},
		{ID: "Payments", Name: "Payments", Detail: "Stripe", Status: dashboard.Up}, {ID: "Email", Name: "Email", Detail: "Bounces high", Status: dashboard.Down}}
	ui.Column().Style(s.Width(460)).Children(func() { dashboard.StatusGrid(services, dashboard.StatusGridOptions{}) })
}

func demoIncident(log func(string)) {
	events := []dashboard.IncidentEvent{
		{ID: "Investigating", Stage: "Investigating", Text: "Checkout requests are failing for some customers in eu-west-1.", Time: "09:42"},
		{ID: "Identified", Stage: "Identified", Text: "A database failover left the payment worker pool on a read-only replica.", Time: "09:58"},
		{ID: "Monitoring", Stage: "Monitoring", Text: "Workers restarted on the primary; error rate is back under 0.1%.", Time: "10:21"},
	}
	ui.Column().Style(s.Width(460)).Children(func() {
		dashboard.Incident("Elevated checkout errors in Europe", events, dashboard.IncidentOptions{Meta: func() string { return "Major · Payments, Checkout" }})
	})
}

func demoSLA(log func(string)) {
	ui.Column().Style(s.Width(360), s.Gap(12)).Children(func() {
		dashboard.SLA(99.97, 99.9, dashboard.SLAOptions{Title: "API availability · October"})
		dashboard.SLA(99.81, 99.9, dashboard.SLAOptions{Title: "Webhook delivery · October"})
	})
}

func demoRegions(log func(string)) {
	regions := []dashboard.RegionValue{{ID: "United States", Name: "United States", Code: "US", Value: 48210}, {ID: "Germany", Name: "Germany", Code: "DE", Value: 17430},
		{ID: "United Kingdom", Name: "United Kingdom", Code: "GB", Value: 14980}, {ID: "Japan", Name: "Japan", Code: "JP", Value: 9120}, {ID: "Brazil", Name: "Brazil", Code: "BR", Value: 6540}}
	ui.Column().Style(s.Width(420)).Children(func() { dashboard.Regions(regions, dashboard.RegionsOptions{Title: "Sessions by country"}) })
}

func demoDevices(log func(string)) {
	shares := []dashboard.DeviceShare{{ID: "Desktop", Kind: "Desktop", Share: 0.58}, {ID: "Mobile", Kind: "Mobile", Share: 0.36}, {ID: "Tablet", Kind: "Tablet", Share: 0.06}}
	ui.Column().Style(s.Width(400)).Children(func() { dashboard.Devices(shares, dashboard.DevicesOptions{}) })
}

func demoCohort(log func(string)) {
	rows := []dashboard.CohortRow{
		{ID: "Aug 4", Label: "Aug 4", Size: 1204, Values: []float64{1, 0.62, 0.48, 0.41, 0.37, 0.35}},
		{ID: "Aug 11", Label: "Aug 11", Size: 1381, Values: []float64{1, 0.66, 0.51, 0.44, 0.40}},
		{ID: "Aug 18", Label: "Aug 18", Size: 1129, Values: []float64{1, 0.59, 0.46, 0.39}},
		{ID: "Aug 25", Label: "Aug 25", Size: 1460, Values: []float64{1, 0.68, 0.53}},
		{ID: "Sep 1", Label: "Sep 1", Size: 1512, Values: []float64{1, 0.71}},
	}
	ui.Column().Style(s.Width(500)).Children(func() { dashboard.Cohort(rows, dashboard.CohortOptions{Title: "Weekly retention"}) })
}

// dashboardSeconds counts the seconds a demo is open.
func dashboardSeconds() *ui.Signal[int] {
	c, n := ui.Current(), ui.NewSignal(0)
	var stop func()
	var tick func()
	tick = func() {
		n.Set(n.Peek() + 1)
		stop = c.After(time.Second, tick)
	}
	stop = c.After(time.Second, tick)
	ui.OnCleanup(func() { stop() })
	return n
}
