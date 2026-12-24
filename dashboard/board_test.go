package dashboard

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

func TestRevenueKeepsPeriodAcrossReorder(t *testing.T) {
	period, periods := ui.NewSignal("Week"), list("Week", "Month", "Year")
	points := []Point{{Label: "Mon", Value: 100}, {Label: "Sun", Value: 150}}
	tt := open(t, func() { Revenue(points, "USD", period, periods, RevenueOptions{}) }, 500, 500)
	shows(t, tt, "USD 250.00", "+50.0%")
	at := uitest.Find(t, tt, "Year").Center()
	tt.PressButton(at, 0, 1)
	tt.Frame()
	periods.Set([]string{"Week", "Year", "Month"})
	tt.Frame()
	tt.ReleaseButton(at, 0)
	tt.Frame()
	holds(t, "released over a moved choice, period", period, "Week")
}

func TestRevenueRejectsBadPeriods(t *testing.T) {
	points := []Point{{Label: "a", Value: 1}, {Label: "b", Value: 2}}
	panicsWith(t, func() { Revenue(points, "USD", ui.NewSignal("Day"), []string{"Week", "Month"}, RevenueOptions{}) })
	panicsSaying(t, "Revenue name", func() { Revenue(points, "USD", ui.NewSignal("Week"), []string{"Week", "Week"}, RevenueOptions{}) })
	panicsSaying(t, "dashboard: Revenue needs two points, a currency and periods", func() {
		Revenue(points, "USD", nil, []string{"Week"}, RevenueOptions{})
	})
	period := ui.NewSignal("Week")
	open(t, func() { Revenue(points, "USD", period, []string{"Week"}, RevenueOptions{}) }, 500, 500)
	panicking(t, `dashboard: Revenue period "Day" is not among ["Week"]`, func() { period.Set("Day") })
}

func TestRevenueChartMorphs(t *testing.T) {
	period := ui.NewSignal("Week")
	sets := map[string][]Point{"Week": {{Label: "a", Value: 1}, {Label: "b", Value: 3}}, "Year": {{Label: "a", Value: 3}, {Label: "b", Value: 1}}}
	tt := open(t, func() {
		Revenue(func() []Point { return sets[period.Get()] }, "USD", period, []string{"Week", "Year"}, RevenueOptions{})
	}, 500, 500)
	top, axis := uitest.Find(t, tt, "USD 4.00"), uitest.Find(t, tt, "a")
	uitest.Click(t, tt, "Year")
	tt.Advance(80 * time.Millisecond)
	mid := tt.Image()
	uitest.Settles(t, tt, "the line")
	end, moved := tt.Image(), 0
	for y := int(top.Y + top.H + 4); y < int(axis.Y-4); y++ {
		for x := int(axis.X); x < int(axis.X+300); x++ {
			if mid.RGBAAt(x, y) != end.RGBAAt(x, y) {
				moved++
			}
		}
	}
	if period.Peek() != "Year" || moved == 0 {
		t.Errorf("period %q; the line jumped instead of morphing", period.Peek())
	}
}

func TestUsersHoverShowsDay(t *testing.T) {
	points := []Point{{Label: "Mon", Value: 1200}, {Label: "Tue", Value: 3400}, {Label: "Wed", Value: 2000}}
	tt := open(t, func() { Users(points, UsersOptions{}) }, 500, 500)
	shows(t, tt, "2,000", "-41.2%")
	chart := uitest.Find(t, tt, "Mon")
	hover(tt, chart.X+5, chart.Y-40)
	shows(t, tt, "1,200")
}

func TestUptimeHoverNamesDay(t *testing.T) {
	days := []UptimeDay{{ID: "m", Label: "Mon"}, {ID: "t", Label: "Tue", Status: Down}}
	tt := open(t, func() { Uptime(days, UptimeOptions{}) }, 500, 300)
	end := uitest.Find(t, tt, "Tue")
	hover(tt, end.X+end.W-4, end.Y-20)
	shows(t, tt, "Outage")
	hover(tt, 1, 1)
	lacks(t, tt, "Outage")
	shows(t, tt, "Mon")
}

func TestCohortHoverReadsCell(t *testing.T) {
	rows := []CohortRow{{ID: "4", Label: "Aug 4", Size: 1204, Values: []float64{1, 0.62}}, {ID: "11", Label: "Aug 11", Size: 90, Values: []float64{1}}}
	tt := open(t, func() { Cohort(rows, CohortOptions{}) }, 500, 400)
	shows(t, tt, "1,204 users")
	cell := uitest.Find(t, tt, "62%").Center()
	hover(tt, cell.X, cell.Y)
	shows(t, tt, "Aug 4 · Week 1 · 62%")
	panicsWith(t, func() { Cohort([]CohortRow{{ID: "a", Label: "a", Values: []float64{1.2}}}, CohortOptions{}) })
}

func TestStatusGridSummary(t *testing.T) {
	for want, services := range map[string][]Service{
		"All systems operational": {{ID: "a", Name: "API"}, {ID: "w", Name: "Web"}},
		"1 issue":                 {{ID: "a", Name: "API", Status: Degraded}, {ID: "w", Name: "Web"}},
		"2 issues":                {{ID: "a", Name: "API", Status: Down}, {ID: "w", Name: "Web", Status: Degraded}},
	} {
		tt := uitest.Open(t, uitest.Padded(func() { StatusGrid(services, StatusGridOptions{}) }), 500, 400)
		tt.Frame()
		showsExactly(t, tt, want)
	}
	panicsSaying(t, `dashboard: StatusGrid name "API" must be unique`, func() {
		StatusGrid([]Service{{ID: "a", Name: "API"}, {ID: "b", Name: "API"}}, StatusGridOptions{})
	})
}

func TestSLABudget(t *testing.T) {
	for _, tc := range []struct {
		actual, target float64
		want           []string
	}{
		{99.97, 99.9, []string{"Met", "70% of error budget left"}},
		{99.81, 99.9, []string{"Missed", "0% of error budget left"}},
		{100, 100, []string{"Met", "100% of error budget left"}},
		{99.99, 100, []string{"Missed", "0% of error budget left"}},
	} {
		tt := open(t, func() { SLA(tc.actual, tc.target, SLAOptions{}) }, 500, 300)
		shows(t, tt, tc.want...)
	}
}

func TestRankedListsValidate(t *testing.T) {
	panicsSaying(t, "sorted", func() {
		Leaders([]Leader{{ID: "a", Name: "A", Score: 1}, {ID: "b", Name: "B", Score: 2}}, LeadersOptions{})
	})
	panicsSaying(t, "Leaders name", func() {
		Leaders([]Leader{{ID: "a", Name: "A", Score: 2}, {ID: "b", Name: "A", Score: 1}}, LeadersOptions{})
	})
	panicsSaying(t, "no larger than the one before", func() {
		Conversion([]FunnelStage{{ID: "a", Label: "a", Count: 10}, {ID: "b", Label: "b", Count: 20}}, ConversionOptions{})
	})
	panicsSaying(t, "Traffic shares exceed one", func() {
		Traffic([]Share{{ID: "a", Name: "a", Share: 0.7}, {ID: "b", Name: "b", Share: 0.4}}, TrafficOptions{})
	})
	panicsSaying(t, "KPIGrid name", func() {
		KPIGrid([]KPI{{ID: "a", Label: "a", Value: "1"}, {ID: "b", Label: "a", Value: "2"}})
	})
	panicsSaying(t, "TopPages name", func() {
		TopPages([]PageView{{ID: "a", Path: "/a"}, {ID: "b", Path: "/a"}}, TopPagesOptions{})
	})
}

func TestTwinIDsPanic(t *testing.T) {
	const twins = " duplicate key x (keys must be unique)"
	for name, view := range map[string]func(){
		`KPIGrid`:                   func() { KPIGrid([]KPI{{"x", "a", "1", "", "", nil}, {"x", "b", "2", "", "", nil}}) },
		`GoalProgress "Goals"`:      func() { GoalProgress([]Goal{{"x", "a", 1, 2}, {"x", "b", 1, 2}}, GoalProgressOptions{}) },
		`Conversion "Conversion"`:   func() { Conversion([]FunnelStage{{"x", "a", 2}, {"x", "b", 1}}, ConversionOptions{}) },
		`Traffic "Traffic sources"`: func() { Traffic([]Share{{"x", "a", "", 0.1}, {"x", "b", "", 0.1}}, TrafficOptions{}) },
		`TopPages "Top pages"`:      func() { TopPages([]PageView{{"x", "a", 2}, {"x", "b", 1}}, TopPagesOptions{}) },
		`Leaders "Leaderboard"`:     func() { Leaders([]Leader{{"x", "a", "", 2}, {"x", "b", "", 1}}, LeadersOptions{}) },
		`Uptime "Uptime"`:           func() { Uptime([]UptimeDay{{"x", "a", Up}, {"x", "b", Up}}, UptimeOptions{}) },
		`StatusGrid "Services"`:     func() { StatusGrid([]Service{{"x", "a", "", Up}, {"x", "b", "", Up}}, StatusGridOptions{}) },
		`Incident "Down"`:           func() { Incident("Down", []IncidentEvent{{"x", "", "a", "1"}, {"x", "", "b", "2"}}, IncidentOptions{}) },
		`Regions "Regions"`:         func() { Regions([]RegionValue{{"x", "a", "", 2}, {"x", "b", "", 1}}, RegionsOptions{}) },
		`Devices "Devices"`:         func() { Devices([]DeviceShare{{"x", "a", "", 0.1}, {"x", "b", "", 0.1}}, DevicesOptions{}) },
		`Cohort "Retention"`:        func() { Cohort([]CohortRow{{"x", "a", 1, []float64{1}}, {"x", "b", 1, []float64{1}}}, CohortOptions{}) },
		`Insights "Insights"`:       func() { Insights([]Insight{{"x", "a", "a", "", ""}, {"x", "b", "b", "", ""}}, InsightsOptions{}) },
		`Scorecard "Scorecard"`:     func() { Scorecard([]ScoreGoal{{"x", "a", 1, 2}, {"x", "b", 1, 2}}, ScorecardOptions{}) },
		`Signups "Signups"`:         func() { Signups([]SignupDay{{"x", "a", 2}, {"x", "b", 1}}, SignupsOptions{}) },
	} {
		panicsSaying(t, "dashboard: "+name+twins, view)
	}
}

func TestActivityFeedEmptyAndArrival(t *testing.T) {
	events := list[Activity]()
	tt := open(t, func() { ActivityFeed(events, ActivityFeedOptions{}) }, 500, 400)
	shows(t, tt, "No activity yet")
	events.Set([]Activity{{ID: "a", Actor: "Maya Chen", Text: "deployed api", Time: "2m"}})
	tt.Frame()
	moves(t, tt, "arrival")
	shows(t, tt, "Maya Chen ")
	uitest.Rests(t, tt, "arrival")
	lacks(t, tt, "No activity yet")
}

func TestNilSlicesShowEmptyLists(t *testing.T) {
	tt := open(t, func() {
		ActivityFeed([]Activity(nil), ActivityFeedOptions{})
		Insights([]Insight(nil), InsightsOptions{})
	}, 500, 400)
	shows(t, tt, "No activity yet", "No insights yet")
}

func TestGoalsMetAndIncidentResolved(t *testing.T) {
	goals := []Goal{{ID: "1", Quarter: "Q1", Current: 1240, Target: 1200}, {ID: "2", Quarter: "Q2", Current: 300, Target: 1200}}
	resolved := ui.NewSignal(true)
	tt := open(t, func() {
		GoalProgress(goals, GoalProgressOptions{})
		Incident("Checkout errors", []IncidentEvent{{ID: "r", Stage: "Resolved", Text: "Fixed.", Time: "10:21"}}, IncidentOptions{Resolved: resolved.Get})
	}, 500, 600)
	shows(t, tt, "1 of 2 met", "1,240 of 1,200", "103%", "Resolved", "Fixed.")
	lacks(t, tt, "Ongoing")
	resolved.Set(false)
	tt.Frame()
	uitest.Rests(t, tt, "reopened")
	shows(t, tt, "Ongoing")
}
