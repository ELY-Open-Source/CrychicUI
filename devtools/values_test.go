package devtools

import (
	"math"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

// TestChangesReportOnlyUserEdits edits by hand, then from outside.
func TestChangesReportOnlyUserEdits(t *testing.T) {
	word := ui.NewSignal("")
	pick := func(name string) func(t *testing.T, tt *ui.Tester) {
		return func(t *testing.T, tt *ui.Tester) { uitest.Click(t, tt, name) }
	}
	enter := func(name string) func(t *testing.T, tt *ui.Tester) {
		return func(t *testing.T, tt *ui.Tester) { uitest.Click(t, tt, name); tt.Type("x") }
	}
	set := func(to string) func() { return func() { word.Set(to) } }
	follow, levels, tab := ui.NewSignal(true), ui.NewSignal([4]bool{}), ui.NewSignal(0)
	flags := list(Flag{Key: "gift", Description: "Gift cards"}, Flag{Key: "dark", Description: "Dark theme"})
	lines := []LogLine{{ID: "1", Time: "10:00", Message: "up"}}
	spans := []Span{{ID: "a", Name: "root", Service: "web", Duration: 9}, {ID: "b", Parent: "a", Name: "load", Service: "api", Duration: 5}}
	deploys := []DeployRecord{{ID: "2", Version: "v2", Commit: "b", Author: "Maya", When: "now", Current: true},
		{ID: "1", Version: "v1", Commit: "a", Author: "Maya", When: "Oct 1"}}
	for _, k := range []struct {
		name string
		view func() ui.Element
		edit func(t *testing.T, tt *ui.Tester)
		set  func()
	}{
		{"LogView follow", func() ui.Element { return LogView(lines, word, follow, LogViewOptions{}) }, pick("Follow"), func() { follow.Set(true) }},
		{"LevelFilter", func() ui.Element { return LevelFilter(levels, fixed([4]int{}), LevelFilterOptions{}) }, pick("Debug"), func() { levels.Set([4]bool{}) }},
		{"Traces", func() ui.Element { return Traces(spans, word, TracesOptions{}) }, pick("load"), set("a")},
		{"Requests", func() ui.Element {
			return Requests([]Request{{ID: "1", Method: "GET", Path: "/a", Status: 200}}, word, RequestsOptions{})
		}, pick("GET /a"), set("")},
		{"RequestDetail", func() ui.Element {
			return RequestDetail(fixed(RequestInfo{Method: "GET", URL: "/a", Status: 200, Body: "{}"}), tab, RequestDetailOptions{})
		}, pick("Body"), func() { tab.Set(0) }},
		{"FlameGraph", func() ui.Element {
			return FlameGraph(fixed(Frame{Name: "main", Value: 9, Children: []Frame{{Name: "load", Value: 8}}}), word, FlameGraphOptions{})
		}, pick("load"), set("main")},
		{"Events", func() ui.Element {
			return Events([]Event{{ID: "1", Time: "10:00", Name: "open"}}, word, EventsOptions{})
		}, enter("Filter events"), set("open")},
		{"Flags", func() ui.Element { return Flags(flags, FlagsOptions{}) }, pick("gift"), func() { swap(flags) }},
		{"Deploys", func() ui.Element { return Deploys(deploys, word, DeploysOptions{}) }, pick("Roll back to v1"), set("")},
		{"ServiceMap", func() ui.Element {
			return ServiceMap([]Service{{Name: "web"}, {Name: "api"}}, []Call{{From: "web", To: "api"}}, word, ServiceMapOptions{})
		}, pick("api"), set("web")},
		{"Tables", func() ui.Element { return Tables([]Table{{Name: "a"}, {Name: "b"}}, word, TablesOptions{}) }, pick("a"), set("b")},
		{"Webhooks", func() ui.Element {
			return Webhooks([]Delivery{{ID: "1", Event: "e", URL: "u", Attempts: 1}}, word, WebhooksOptions{})
		}, pick("Retry e"), set("")},
		{"Errors", func() ui.Element {
			return Errors([]ErrorGroup{{ID: "a", Type: "T", Message: "x", Count: 1}, {ID: "b", Type: "U", Message: "y", Count: 1}}, word, ErrorsOptions{})
		}, pick("T: x"), set("b")},
		{"Inspector", func() ui.Element {
			return Inspector(fixed(Node{ID: "app", Tag: "App", Children: []Node{{ID: "btn", Tag: "Button"}}}), word, InspectorOptions{})
		}, pick("Button btn"), set("app")},
		{"Query", func() ui.Element { return Query(word, func() {}, QueryOptions{}) }, func(t *testing.T, tt *ui.Tester) {
			// The heading shares the field's label, so press by place.
			at := uitest.Find(t, tt, "1 line").Center()
			at.Y -= 40
			tt.PressButton(at, 0, 1)
			tt.ReleaseButton(at, 0)
			tt.Type("x")
		}, set("SELECT 1")},
	} {
		t.Run(k.name, func(t *testing.T) {
			word.Set("")
			changes := 0
			tt := open(t, func() { k.view().OnChange(func() { changes++ }) }, 520, 500)
			k.edit(t, tt)
			tt.Frame()
			if changes != 1 {
				t.Errorf("one edit reported %d changes", changes)
			}
			k.set()
			tt.Frame()
			if changes != 1 {
				t.Errorf("an outside set reported %d changes", changes-1)
			}
		})
	}
}

func TestAnotherSpacing(t *testing.T) {
	var c *ui.Context
	tt := open(t, func() {
		c = ui.Current()
		Secrets([]Secret{{Name: "KEY", Value: "abc"}}, SecretsOptions{})
		Cache(fixed(CacheStats{Hits: 3, Misses: 1, Capacity: 1}), CacheOptions{})
	}, 500, 600)
	eye, ring := uitest.Find(t, tt, "Reveal KEY"), uitest.Find(t, tt, "hit rate")
	theme := ui.LightTheme()
	theme.Spacing = 5
	c.SetTheme(theme)
	uitest.Settles(t, tt, "another spacing")
	for name, was := range map[string]float32{"Reveal KEY": eye.W, "hit rate": ring.W} {
		if now := uitest.Find(t, tt, name).W; math.Abs(float64(now-was*1.25)) > 0.01 {
			t.Errorf("%s is %v wide, was %v", name, now, was)
		}
	}
}

func TestDataMovesUnderTheSameKeys(t *testing.T) {
	lines, rows := list(LogLine{ID: "1", Time: "10:00", Message: "starting"}), list([]string{"1", "Maya"})
	kids := list(StateNode{Key: "cart", Value: "null"})
	tt := open(t, func() {
		LogView(lines, ui.NewSignal(""), ui.NewSignal(true), LogViewOptions{Height: 100})
		QueryResult([]string{"id", "name"}, rows, fixed(time.Millisecond), QueryResultOptions{})
		StateTree(func() StateNode { return StateNode{Key: "store", Children: kids.Get()} }, StateTreeOptions{})
	}, 600, 800)
	shows(t, tt, "starting", "Maya", "null")
	lines.Set([]LogLine{{ID: "1", Time: "10:00", Message: "started"}})
	rows.Set([][]string{{"1", "Priya"}})
	kids.Set([]StateNode{{Key: "cart", Children: []StateNode{{Key: "items", Value: "2"}, {Key: "total", Value: "48"}}}})
	uitest.Rests(t, tt, "new data")
	shows(t, tt, "started", "Priya", "{2}")
	lacks(t, tt, "starting", "Maya", "null")
	uitest.Click(t, tt, "cart")
	uitest.Rests(t, tt, "a new branch")
	shows(t, tt, "48")
	kids.Set([]StateNode{{Key: "cart", Value: "true"}})
	uitest.Rests(t, tt, "a value again")
	shows(t, tt, "true")
	lacks(t, tt, "{2}", "48")
}
