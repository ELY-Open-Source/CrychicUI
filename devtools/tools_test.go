package devtools

import (
	"math"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func logLines() []LogLine {
	return []LogLine{{ID: "1", Time: "09:12:01", Level: LevelInfo, Message: "server listening"},
		{ID: "2", Time: "09:12:21", Level: LevelError, Message: "inventory sync failed"}}
}

func TestLogViewSearchAndFollow(t *testing.T) {
	query, follow := ui.NewSignal(""), ui.NewSignal(true)
	tt := open(t, func() { LogView(logLines(), query, follow, LogViewOptions{Height: 200}) }, 600, 400)
	shows(t, tt, "ERROR", "2")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Follow")
	if follow.Peek() {
		t.Error("follow did not turn off")
	}
	uitest.Cues(t, before, sound.Toggle)
	uitest.Click(t, tt, "Search logs")
	tt.Type("zzz")
	tt.Frame()
	shows(t, tt, "No matching logs", "0")
}

func TestLevelFilterAndMetrics(t *testing.T) {
	on := ui.NewSignal([4]bool{false, true, true, true})
	tt := open(t, func() { LevelFilter(on, fixed([4]int{2, 3, 4, 5}), LevelFilterOptions{}) }, 600, 200)
	uitest.Click(t, tt, "Debug")
	if !on.Peek()[0] {
		t.Error("Debug did not turn on")
	}
	metrics := []Metric{{Name: "Requests", Unit: "req/s", Points: []float64{100, 150}},
		{Name: "Queue", Unit: "jobs", Points: []float64{0, 5}}}
	tt = open(t, func() { Metrics(metrics, MetricsOptions{}) }, 600, 400)
	shows(t, tt, "+50%", "150")
	lacks(t, tt, "+Inf%", "NaN%")
	panics(t, `devtools: Metrics "A" needs at least two points`, func() {
		Metrics([]Metric{{Name: "A", Points: []float64{1}}}, MetricsOptions{})
	})
}

func TestTracesPickAndGuards(t *testing.T) {
	ms := time.Millisecond
	spans := list(Span{ID: "a", Name: "POST /checkout", Service: "gateway", Duration: 100 * ms},
		Span{ID: "b", Parent: "a", Name: "auth.verify", Service: "auth", Start: 4 * ms, Duration: 20 * ms},
		Span{ID: "c", Parent: "a", Name: "cart.load", Service: "api", Start: 30 * ms, Duration: 40 * ms})
	selected := ui.NewSignal("")
	tt := open(t, func() { Traces(spans, selected, TracesOptions{}) }, 600, 400)
	swapUnderPress(t, tt, "cart.load", func() {
		all := spans.Peek()
		spans.Set([]Span{all[0], all[2], all[1]})
	})
	if selected.Peek() == "b" {
		t.Error("Traces picked the span that slid in")
	}
	selected.Set("")
	uitest.Settles(t, tt, "the change")
	before := uitest.Baseline()
	uitest.Click(t, tt, "auth.verify")
	if selected.Peek() != "b" {
		t.Errorf("selected %q", selected.Peek())
	}
	uitest.Cues(t, before, sound.Select)
	panics(t, `devtools: Traces span "b" comes before its parent "a"`, func() {
		Traces([]Span{{ID: "b", Parent: "a", Name: "x", Service: "s", Duration: time.Millisecond}}, ui.NewSignal(""), TracesOptions{})
	})
	panics(t, `devtools: Traces span "a" ends past the largest duration`, func() {
		Traces([]Span{{ID: "a", Name: "x", Service: "s", Start: math.MaxInt64, Duration: 1}}, ui.NewSignal(""), TracesOptions{})
	})
}

func TestRequestsAndDetail(t *testing.T) {
	reqs := []Request{{ID: "1", Method: "GET", Path: "/api/products", Status: 200, Time: 40 * time.Millisecond, Size: 1024},
		{ID: "2", Method: "POST", Path: "/api/checkout", Status: 502, Time: 1240 * time.Millisecond, Size: 88}}
	selected := ui.NewSignal("")
	tt := open(t, func() { Requests(reqs, selected, RequestsOptions{}) }, 700, 400)
	shows(t, tt, "1.24 s", "40 ms")
	uitest.Click(t, tt, "POST /api/checkout")
	if selected.Peek() != "2" {
		t.Errorf("selected %q", selected.Peek())
	}
	panics(t, `devtools: Requests "1" needs a method, path, status 100-599 and non-negative time and size`, func() {
		Requests([]Request{{ID: "1", Method: "GET", Path: "/", Status: 700}}, ui.NewSignal(""), RequestsOptions{})
	})
	tab := ui.NewSignal(0)
	info := RequestInfo{Method: "POST", URL: "/api/cart", Status: 201, Headers: []Header{{Name: "content-type", Value: "json"}}}
	tt = open(t, func() { RequestDetail(fixed(info), tab, RequestDetailOptions{}) }, 600, 400)
	uitest.Click(t, tt, "Body")
	uitest.Settles(t, tt, "the change")
	if tab.Peek() != 1 {
		t.Errorf("tab %d", tab.Peek())
	}
	shows(t, tt, "No body", "Headers 1")
}

func TestFlameGraphPicksByName(t *testing.T) {
	frame := Frame{Name: "main", Value: 1000, Children: []Frame{
		{Name: "checkout", Value: 400, Children: []Frame{{Name: "json.Encode", Value: 120}}},
		{Name: "products", Value: 300, Children: []Frame{{Name: "json.Encode", Value: 50}}}}}
	selected := ui.NewSignal("")
	tt := open(t, func() { FlameGraph(fixed(frame), selected, FlameGraphOptions{}) }, 700, 400)
	uitest.Click(t, tt, "checkout")
	uitest.Settles(t, tt, "the change")
	if selected.Peek() != "checkout" {
		t.Errorf("selected %q", selected.Peek())
	}
	shows(t, tt, "checkout · 40.0% of samples")
	selected.Set("json.Encode")
	tt.Frame()
	shows(t, tt, "json.Encode · 17.0% of samples")
	nested := Frame{Name: "main", Value: 1000, Children: []Frame{{Name: "render", Value: 500, Children: []Frame{{Name: "render", Value: 200}}}}}
	tt = open(t, func() { FlameGraph(fixed(nested), ui.NewSignal("render"), FlameGraphOptions{}) }, 700, 400)
	shows(t, tt, "render · 50.0% of samples")
	panics(t, `devtools: FlameGraph frame "a" has children over its value`, func() {
		FlameGraph(fixed(Frame{Name: "a", Value: 1, Children: []Frame{{Name: "b", Value: 2}}}), ui.NewSignal(""), FlameGraphOptions{})
	})
}

func TestGauges(t *testing.T) {
	tt := open(t, func() { Memory([]float64{200, 402, 380}, 512, MemoryOptions{}) }, 600, 400)
	shows(t, tt, "Peak 402 MB", "380 MB")
	tt = open(t, func() { CPU([]float64{0.5, 0.6}, CPUOptions{}) }, 600, 400)
	shows(t, tt, "55% average")
	tt = open(t, func() { FPS([]float64{60, 30, 59, 1e300}, FPSOptions{}) }, 600, 300)
	shows(t, tt, "1 dropped", "1e+300")
	panics(t, "devtools: CPU core 0 load 1.5 is outside 0..1", func() { CPU([]float64{1.5}, CPUOptions{}) })
	panics(t, `devtools: Memory "" needs two or more non-negative samples and a positive limit`, func() {
		Memory([]float64{1, 2}, 0, MemoryOptions{})
	})
	panics(t, "devtools: FPS rate -1 is negative", func() { FPS([]float64{-1, 2}, FPSOptions{}) })
}

func TestStateTreeFlashAndFold(t *testing.T) {
	items := ui.NewSignal("2")
	tt := open(t, func() {
		StateTree(func() StateNode {
			return StateNode{Key: "store", Children: []StateNode{{Key: "cart", Children: []StateNode{{Key: "items", Value: items.Get()}}}}}
		}, StateTreeOptions{})
	}, 600, 400)
	shows(t, tt, "cart")
	lacks(t, tt, "items")
	before := uitest.Baseline()
	uitest.Click(t, tt, "cart")
	uitest.Settles(t, tt, "the change")
	shows(t, tt, "items")
	uitest.Cues(t, before, sound.Toggle)
	uitest.Rests(t, tt, "the open tree")
	items.Set("3")
	tt.Frame()
	if atRest(tt) {
		t.Error("a changed value did not flash")
	}
	shows(t, tt, "3")
	uitest.Settles(t, tt, "the flash")
}

func TestFlagsDeploysPods(t *testing.T) {
	flags := list(Flag{Key: "new-checkout", On: true, Rollout: 25}, Flag{Key: "gift-cards", Rollout: 100})
	tt := open(t, func() { Flags(flags, FlagsOptions{}) }, 600, 400)
	swapUnderPress(t, tt, "gift-cards", func() { swap(flags) })
	for _, f := range flags.Peek() {
		if f.Key == "new-checkout" && !f.On {
			t.Error("Flags toggled the row that slid in")
		}
	}
	panics(t, `devtools: Flags "a" rollout 101 is outside 0..100`, func() { Flags(list(Flag{Key: "a", Rollout: 101}), FlagsOptions{}) })
	panics(t, "devtools: EnvBadge stage 9 is not Development to Production", func() { EnvBadge(fixed(Stage(9)), EnvBadgeOptions{}) })

	steps := []DeployStep{{Name: "Build", State: StepDone}, {Name: "Ship", State: StepRunning}}
	tt = uitest.Open(t, uitest.Padded(func() {
		Deploy(fixed(DeployInfo{Commit: "a41f9c2", Message: "Gift cards", Author: "Daniel Okafor", Branch: "main", Steps: steps}), DeployOptions{})
	}), 600, 500)
	tt.Advance(2 * time.Second)
	shows(t, tt, "Building")
	if atRest(tt) {
		t.Error("a running step does not spin")
	}

	rollback := ui.NewSignal("")
	deploys := []DeployRecord{{ID: "d2", Version: "v2", Commit: "b", Author: "Maya", When: "now", Current: true},
		{ID: "d1", Version: "v1", Commit: "a", Author: "Maya", When: "then"}}
	tt = open(t, func() { Deploys(deploys, rollback, DeploysOptions{}) }, 600, 400)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Roll back to v1")
	if rollback.Peek() != "d1" {
		t.Errorf("rollback %q", rollback.Peek())
	}
	uitest.Cues(t, before, sound.Warning)
	panics(t, "devtools: Deploys needs one current deploy, has 0", func() {
		Deploys([]DeployRecord{{ID: "a", Version: "v", Commit: "c", Author: "M", When: "w"}}, ui.NewSignal(""), DeploysOptions{})
	})

	pods := []Pod{{Name: "api-1", Age: "2d", CPU: 0.3, Memory: 0.5}, {Name: "search-0", Status: PodFailed, Age: "1m", Restarts: 4},
		{Name: "worker-2", Status: PodPending, Age: "5s"}}
	tt = uitest.Open(t, uitest.Padded(func() { Pods(pods, PodsOptions{}) }), 700, 400)
	tt.Advance(4 * time.Second)
	shows(t, tt, "1 of 3 ready", "4 restarts")
	if atRest(tt) {
		t.Error("a pending pod does not pulse")
	}
}

func TestDevtoolsRepeatsPanic(t *testing.T) {
	none := func() *ui.Signal[string] { return ui.NewSignal("") }
	cases := map[string]struct {
		item string
		view func()
	}{
		"LogView": {"a", func() {
			l := LogLine{ID: "a", Time: "t", Message: "m"}
			LogView([]LogLine{l, l}, none(), ui.NewSignal(false), LogViewOptions{})
		}},
		"Requests": {"a", func() {
			r := Request{ID: "a", Method: "GET", Path: "/", Status: 200}
			Requests([]Request{r, r}, none(), RequestsOptions{})
		}},
		"Events": {"a", func() {
			e := Event{ID: "a", Time: "t", Name: "n"}
			Events([]Event{e, e}, none(), EventsOptions{})
		}},
		"Pods": {"a", func() {
			p := Pod{Name: "a", Age: "1d"}
			Pods([]Pod{p, p}, PodsOptions{})
		}},
		"StateTree": {"a", func() {
			StateTree(fixed(StateNode{Key: "r", Children: []StateNode{{Key: "a"}, {Key: "a"}}}), StateTreeOptions{})
		}},
	}
	for name, k := range cases {
		t.Run(name, func(t *testing.T) {
			panics(t, "devtools: "+name+` item "`+k.item+`" is blank or repeated`, k.view)
		})
	}
}
