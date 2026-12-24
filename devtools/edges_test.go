package devtools

import (
	"fmt"
	"image"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

func manyLines(n int) []LogLine {
	lines := make([]LogLine, n)
	for i := range lines {
		lines[i] = LogLine{ID: fmt.Sprint(i), Time: "10:00", Message: fmt.Sprintf("job %02d done", i), Level: LevelInfo}
	}
	return lines
}

// inView says whether text lies whole within the window's height.
func inView(tt *ui.Tester, text string, height float32) bool {
	r, ok := tt.Find(text)
	return ok && r.H > 0 && r.Y+r.H <= height
}

func TestFollowResumes(t *testing.T) {
	lines, follow := list(manyLines(40)...), ui.NewSignal(false)
	tt := open(t, func() { LogView(lines, ui.NewSignal(""), follow, LogViewOptions{}) }, 600, 420)
	if inView(tt, "job 39 done", 420) {
		t.Fatal("the last line shows before Follow")
	}
	uitest.Click(t, tt, "Follow")
	uitest.Settles(t, tt, "the change")
	if !inView(tt, "job 39 done", 420) {
		t.Error("Follow did not bring the end into view")
	}
	lines.Set(manyLines(60))
	uitest.Settles(t, tt, "the change")
	if !inView(tt, "job 59 done", 420) {
		t.Error("a followed log did not go on to its new end")
	}
	uitest.Click(t, tt, "Follow")
	lines.Set(manyLines(80))
	uitest.Settles(t, tt, "the change")
	if inView(tt, "job 79 done", 420) || !inView(tt, "job 59 done", 420) {
		t.Error("a log not followed moved to its new end")
	}
}

func TestFollowStartsAtTheEndAndYields(t *testing.T) {
	lines := list(manyLines(40)...)
	tt := open(t, func() { LogView(lines, ui.NewSignal(""), ui.NewSignal(true), LogViewOptions{}) }, 600, 420)
	if !inView(tt, "job 39 done", 420) {
		t.Fatal("a followed log does not start at its end")
	}
	at := uitest.Find(t, tt, "job 39 done").Center()
	tt.Scroll(at, 0, -400)
	tt.Advance(2 * time.Second)
	lines.Set(manyLines(60))
	uitest.Settles(t, tt, "the change")
	if inView(tt, "job 59 done", 420) {
		t.Error("following took the user away from what they scrolled to")
	}
}

func TestFlameReorderKeepsPick(t *testing.T) {
	kids := list(Frame{Name: "checkout", Value: 50}, Frame{Name: "products", Value: 50})
	selected := ui.NewSignal("")
	tt := open(t, func() {
		FlameGraph(func() Frame { return Frame{Name: "main", Value: 100, Children: kids.Get()} }, selected, FlameGraphOptions{})
	}, 600, 300)
	swapUnderPress(t, tt, "checkout", func() { swap(kids) })
	if selected.Peek() == "products" {
		t.Error("a press on checkout picked products after the swap")
	}
}

func TestTracesAxisMatchesBars(t *testing.T) {
	spans := []Span{
		{ID: "a", Name: "checkout", Service: "api", Duration: 800 * time.Millisecond},
		{ID: "b", Parent: "a", Name: "charge", Service: "pay", Duration: 400 * time.Millisecond},
	}
	tt := uitest.Open(t, plain(func() { Traces(spans, ui.NewSignal(""), TracesOptions{}) }), 600, 300)
	uitest.Settles(t, tt, "arrival")
	tick, start := uitest.Find(t, tt, "400 ms"), uitest.Find(t, tt, "0 ms")
	row := uitest.Find(t, tt, "charge")
	img := tt.Image()
	y := int(row.Y + row.H/2)
	bar := img.RGBAAt(int(tick.X)-10, y)
	lo, hi := int(tick.X)-10, int(tick.X)-10
	for img.RGBAAt(lo-1, y) == bar {
		lo--
	}
	for img.RGBAAt(hi+1, y) == bar {
		hi++
	}
	// Labels sit the same distance past their ticks.
	if at := tick.X - (start.X - float32(lo)); math.Abs(float64(float32(hi+1)-at)) > 2 {
		t.Errorf("the 400 ms bar runs %d..%d, its tick sits at %v", lo, hi, at)
	}
}

func TestTraceTicksDoNotOverflow(t *testing.T) {
	spans := []Span{{ID: "a", Name: "batch", Service: "jobs", Duration: math.MaxInt64 / 2}}
	tt := open(t, func() { Traces(spans, ui.NewSignal(""), TracesOptions{}) }, 600, 300)
	for _, s := range tt.Texts() {
		if strings.HasPrefix(s, "-") {
			t.Errorf("tick %q is negative", s)
		}
	}
}

func TestMetricsChangeBounds(t *testing.T) {
	panics(t, `devtools: Metrics "Latency" change overflows`, func() {
		Metrics([]Metric{{Name: "Latency", Points: []float64{1e-306, 10}}}, MetricsOptions{})
	})
	metrics := []Metric{{Name: "Signups", Points: []float64{1, 1.234567e100}}, {Name: "Queue", Points: []float64{3, 4}}}
	tt := open(t, func() { Metrics(metrics, MetricsOptions{}) }, 320, 300)
	// Names fill their tiles, so they mark each tile's edges.
	left, right := uitest.Find(t, tt, "Signups"), uitest.Find(t, tt, "Queue")
	for _, s := range tt.Texts() {
		r, _ := tt.Find(s)
		tile := left
		if r.X >= right.X {
			tile = right
		}
		if r.X+r.W > tile.X+tile.W+1 {
			t.Errorf("%q ends at %v past its tile at %v", s, r.X+r.W, tile.X+tile.W)
		}
	}
}

func TestChartsScaleHugeValues(t *testing.T) {
	huge := 1.7e308
	tt := uitest.Open(t, plain(func() { Memory([]float64{0.3 * huge, 0.6 * huge}, huge, MemoryOptions{}) }), 400, 320)
	uitest.Settles(t, tt, "arrival")
	heap := uitest.Find(t, tt, "Heap")
	if n := inked(tt.Image(), image.Rect(20, int(heap.Y)+80, 380, 320)); n < 4000 {
		t.Errorf("Memory chart drew %d pixels at huge values", n)
	}
	tt = uitest.Open(t, plain(func() { FPS([]float64{0.5 * huge, huge}, FPSOptions{}) }), 320, 160)
	uitest.Settles(t, tt, "arrival")
	if n := inked(tt.Image(), image.Rect(160, 0, 305, 160)); n < 2000 {
		t.Errorf("FPS chart drew %d pixels at huge values", n)
	}
}

func TestCPUManyCores(t *testing.T) {
	cores := make([]float64, 32)
	for i := range cores {
		cores[i] = float64(i+50) / 100
	}
	tt := open(t, func() { CPU(cores, CPUOptions{}) }, 320, 300)
	a, b := uitest.Find(t, tt, "50%"), uitest.Find(t, tt, "51%")
	if b.X < a.X+a.W {
		t.Errorf("core labels overlap: %v %v", a, b)
	}
	tt.Scroll(ui.Point{X: a.X + a.W/2, Y: a.Y + a.H/2 + 40}, 2000, 0)
	tt.Advance(2 * time.Second)
	last, ok := tt.Find("81%")
	if !ok || last.W <= 0 || last.X+last.W > 320 {
		t.Errorf("the last core is out of reach: %v %v", last, ok)
	}
}

func TestLongTextKeepsNeighbors(t *testing.T) {
	long := strings.Repeat("checkout_", 10)
	events := []Event{{ID: "1", Time: "10:00", Name: long, Detail: "paid"}}
	lines := []LogLine{{ID: "1", Time: "10:00", Message: "charged card", Source: "internal/" + long + ".go:88", Level: LevelInfo}}
	tt := open(t, func() {
		StateTree(fixed(StateNode{Key: "cart", Children: []StateNode{{Key: long, Value: "42"}}}), StateTreeOptions{})
		Events(events, ui.NewSignal(""), EventsOptions{})
		LogView(lines, ui.NewSignal(""), ui.NewSignal(false), LogViewOptions{Height: 60})
	}, 320, 700)
	for _, s := range []string{"42", "paid", "charged card"} {
		r, ok := tt.Find(s)
		if !ok || r.W <= 0 || r.X+r.W > 320 {
			t.Errorf("%q lost its room: %v %v", s, r, ok)
		}
	}
}
