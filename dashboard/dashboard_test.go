package dashboard

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestKPIGrid(t *testing.T) {
	tiles := list(KPI{ID: "r", Label: "Revenue", Value: "$12k", Delta: "+8%", Points: []float64{1, 2}})
	tt := open(t, func() { KPIGrid(tiles) }, 500, 300)
	shows(t, tt, "Revenue", "$12k", "+8%")
	tiles.Set([]KPI{{ID: "r", Label: "Revenue", Value: "$13k"}})
	tt.Frame()
	moves(t, tt, "a new value")
	uitest.Rests(t, tt, "a new value")
	shows(t, tt, "$13k")
	lacks(t, tt, "$12k", "+8%")
}

func TestMetricTile(t *testing.T) {
	value, delta := ui.NewSignal("1,200"), ui.NewSignal("+8%")
	tt := open(t, func() { MetricTile("Users", value, delta, []float64{1, 2}, MetricTileOptions{}) }, 500, 220)
	shows(t, tt, "Users", "1,200", "+8%")
	value.Set("1,100")
	delta.Set("-9%")
	tt.Frame()
	moves(t, tt, "a new value")
	uitest.Rests(t, tt, "a new value")
	shows(t, tt, "1,100", "-9%")
}

func TestMetricTileOfPlainValues(t *testing.T) {
	tt := open(t, func() { MetricTile("Users", "1,200", "-8%", []float64{1, 2}, MetricTileOptions{}) }, 500, 220)
	shows(t, tt, "Users", "1,200", "-8%")
}

func TestGoalProgress(t *testing.T) {
	goals := []Goal{{ID: "q1", Quarter: "Q1", Current: 80, Target: 100}}
	tt := open(t, func() { GoalProgress(goals, GoalProgressOptions{}) }, 500, 180)
	shows(t, tt, "Q1", "80 of 100", "80%")
}

func TestRevenue(t *testing.T) {
	period, changes := ui.NewSignal("Month"), 0
	points := []Point{{Label: "Jan", Value: 10}, {Label: "Feb", Value: 20}}
	tt := open(t, func() {
		Revenue(points, "USD", period, []string{"Month", "Year"}, RevenueOptions{}).OnChange(func() { changes++ })
	}, 500, 300)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Year")
	holds(t, "period", period, "Year")
	uitest.Click(t, tt, "Year")
	uitest.Cues(t, before, sound.Select)
	if changes != 1 {
		t.Errorf("%d changes, want 1", changes)
	}
	uitest.Rests(t, tt, "Year")
	year := pixels(t, tt, uitest.Find(t, tt, "Month"))
	period.Set("Month")
	tt.Frame()
	moves(t, tt, "the thumb")
	uitest.Rests(t, tt, "Month")
	if !tt.Checked("Month") || tt.Checked("Year") || slices.Equal(year, pixels(t, tt, uitest.Find(t, tt, "Month"))) {
		t.Error("a period set from outside does not show")
	}
	if changes != 1 {
		t.Errorf("%d changes after the app's own Set, want 1", changes)
	}
}

func TestUsers(t *testing.T) {
	points := []Point{{Label: "Jan", Value: 10}, {Label: "Feb", Value: 20}}
	tt := open(t, func() { Users(points, UsersOptions{}) }, 500, 250)
	shows(t, tt, "Active users", "20")
}

func TestUsersNegative(t *testing.T) {
	panicsSaying(t, `dashboard: Users point "B" needs a label and a count of zero or more`, func() {
		Users([]Point{{Label: "A", Value: 1}, {Label: "B", Value: -1}}, UsersOptions{})
	})
}

func TestConversion(t *testing.T) {
	stages := []FunnelStage{{ID: "v", Label: "Visits", Count: 100}, {ID: "s", Label: "Signups", Count: 20}}
	tt := open(t, func() { Conversion(stages, ConversionOptions{}) }, 500, 300)
	shows(t, tt, "Visits", "20%", "20% overall")
}

func TestConversionZeroStage(t *testing.T) {
	stages := []FunnelStage{{ID: "v", Label: "Visits", Count: 100}, {ID: "s", Label: "Signups"}, {ID: "a", Label: "Active"}}
	tt := open(t, func() { Conversion(stages, ConversionOptions{}) }, 500, 400)
	if !tt.HasText("0%") || strings.Contains(strings.Join(tt.Texts(), " "), "NaN") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestTraffic(t *testing.T) {
	sources := []Share{{ID: "s", Name: "Search", Share: 0.6}}
	tt := open(t, func() { Traffic(sources, TrafficOptions{}) }, 500, 180)
	shows(t, tt, "Search", "60%")
}

func TestTopPages(t *testing.T) {
	pages := []PageView{{ID: "h", Path: "/home", Views: 100}}
	tt := open(t, func() { TopPages(pages, TopPagesOptions{}) }, 500, 180)
	shows(t, tt, "/home", "100")
}

func TestRealtime(t *testing.T) {
	count := ui.NewSignal(10.0)
	tt := uitest.Open(t, uitest.Padded(func() {
		Realtime(count, RealtimeOptions{History: func() []int { return []int{4, 8, 10} }})
	}), 500, 300)
	tt.Frame()
	shows(t, tt, "Visitors now", "10")
	count.Set(12)
	tt.Advance(time.Second)
	shows(t, tt, "12")
	moves(t, tt, "the pulse")
	panicsSaying(t, "dashboard: Realtime needs a count of zero or more", func() { Realtime(-1, RealtimeOptions{}) })
}

func TestActivityFeed(t *testing.T) {
	first := Activity{ID: "a", Text: "Deployed", Time: "2m ago"}
	events := list(first)
	tt := open(t, func() { ActivityFeed(events, ActivityFeedOptions{}) }, 500, 180)
	events.Set([]Activity{{ID: "n", Text: "New event", Time: "now"}, first})
	tt.Frame()
	shows(t, tt, "New event")
	moves(t, tt, "a new event")
	uitest.Rests(t, tt, "a new event")
}

func TestLeaders(t *testing.T) {
	people := []Leader{{ID: "ana", Name: "Ana", Score: 100}}
	tt := open(t, func() { Leaders(people, LeadersOptions{}) }, 500, 180)
	shows(t, tt, "1", "Ana")
}

func TestUptime(t *testing.T) {
	days := []UptimeDay{{ID: "m", Label: "Mon", Status: Up}, {ID: "t", Label: "Tue", Status: Down}}
	tt := open(t, func() { Uptime(days, UptimeOptions{}) }, 500, 250)
	shows(t, tt, "50.00% uptime", "Mon", "Tue")
}

func TestStatusGrid(t *testing.T) {
	services := []Service{{ID: "api", Name: "API", Status: Up}}
	tt := open(t, func() { StatusGrid(services, StatusGridOptions{}) }, 500, 250)
	shows(t, tt, "API")
}

func TestStatusGridMotion(t *testing.T) {
	services := list(Service{ID: "api", Name: "API", Status: Up})
	tt := open(t, func() { StatusGrid(services, StatusGridOptions{}) }, 500, 250)
	services.Set([]Service{{ID: "api", Name: "API", Status: Down}})
	tt.Frame()
	moves(t, tt, "status color")
	uitest.Rests(t, tt, "status color")
	shows(t, tt, "Outage", "1 issue")
}

func TestIncident(t *testing.T) {
	events := []IncidentEvent{{ID: "i", Text: "Investigating", Time: "10:00"}}
	tt := open(t, func() { Incident("API outage", events, IncidentOptions{}) }, 500, 220)
	shows(t, tt, "API outage", "Investigating")
}

func TestSLA(t *testing.T) {
	actual := ui.NewSignal(99.9)
	tt := open(t, func() { SLA(actual, 99.5, SLAOptions{}) }, 500, 180)
	shows(t, tt, "99.90%", "Target 99.50%")
	panicking(t, "dashboard: SLA needs actual in [0,100]", func() { actual.Set(150) })
}

func TestSLAValidation(t *testing.T) {
	panicsSaying(t, "dashboard: SLA needs actual in [0,100]", func() { SLA(150, 99.5, SLAOptions{}) })
}

func TestRegions(t *testing.T) {
	regions := []RegionValue{{ID: "us", Name: "US", Value: 100}}
	tt := open(t, func() { Regions(regions, RegionsOptions{}) }, 500, 180)
	shows(t, tt, "US", "100")
}

func TestDevices(t *testing.T) {
	shares := []DeviceShare{{ID: "m", Kind: "Mobile", Share: 0.7}}
	tt := open(t, func() { Devices(shares, DevicesOptions{}) }, 500, 180)
	shows(t, tt, "Mobile", "70%")
}

func TestCohortMotion(t *testing.T) {
	rows := list(CohortRow{ID: "jan", Label: "Jan", Values: []float64{1, 0.8, 0.6, 0.4, 0.2}})
	tt := open(t, func() { Cohort(rows, CohortOptions{}) }, 500, 300)
	rows.Set([]CohortRow{{ID: "jan", Label: "Jan", Values: []float64{1, 0.2, 0.6, 0.4, 0.2}}})
	tt.Frame()
	moves(t, tt, "retention color")
	uitest.Rests(t, tt, "retention color")
	lacks(t, tt, "80%")
}

func TestCohort(t *testing.T) {
	rows := []CohortRow{{ID: "jan", Label: "Jan", Values: []float64{1, 0.8, 0.6, 0.4, 0.2}}}
	tt := open(t, func() { Cohort(rows, CohortOptions{}) }, 500, 300)
	shows(t, tt, "Jan", "80%")
}
