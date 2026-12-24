package chart

import (
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	web = Series{Name: "Web", Values: []float64{3, 5.5, 2}}
	app = Series{Name: "App", Values: []float64{1, 2.5, 4}}
)

func TestCrosshairReads(t *testing.T) {
	tt := uitest.Open(t, func() { Crosshair("x", months, []Series{web, app}, none(), CrosshairOptions{}) }, 500, 340)
	uitest.Settles(t, tt, "chart")
	if slices.Contains(tt.Texts(), "5.5") {
		t.Fatal("readout shows before hover")
	}
	feb := uitest.Find(t, tt, "Feb")
	tt.MoveTo(pt(feb.X+feb.W/2, 120))
	tt.Frame()
	if !slices.Contains(tt.Texts(), "5.5") || !slices.Contains(tt.Texts(), "2.5") {
		t.Errorf("no readouts in %q", tt.Texts())
	}
}

func TestAnnotatedNote(t *testing.T) {
	tt := uitest.Open(t, func() {
		Annotated("x", months, []Series{web}, []Note{{At: 1, Text: "Launch"}}, none(), AnnotatedOptions{})
	}, 500, 340)
	tt.Frame()
	uitest.Settles(t, tt, "note")
	uitest.Find(t, tt, "Launch")
}

func TestThresholdTurnsDanger(t *testing.T) {
	// A second 9 holds the axis still while Feb drops.
	vs := followed([]float64{3, 9, 2, 9})
	var danger s.Color
	tt := uitest.Open(t, func() {
		themed(&danger, func(t *ui.Theme) s.Color { return t.Danger })
		Threshold("x", []string{"Jan", "Feb", "Mar", "Apr"}, vs, 6, none(), ThresholdOptions{})
	}, 500, 340)
	uitest.Settles(t, tt, "chart")
	all := ui.Rect{W: 500, H: 340}
	past := inkedIn(tt, all, danger)
	vs.Set([]float64{3, 4, 2, 9})
	tt.Frame()
	uitest.Settles(t, tt, "spring")
	if under := inkedIn(tt, all, danger); past-under < 10 {
		t.Errorf("danger pixels %d past, %d under", past, under)
	}
	uitest.Find(t, tt, "Limit 6")
}

func TestToggleLegendHides(t *testing.T) {
	hidden, changed := followed([]bool{false, false}), 0
	var green s.Color
	tt := uitest.Open(t, func() {
		themed(&green, func(t *ui.Theme) s.Color { return tone(t, 1) })
		ToggleLegend("x", months, []Series{web, app}, hidden, none(), ToggleLegendOptions{}).OnChange(func() { changed++ })
	}, 500, 380)
	uitest.Settles(t, tt, "chart")
	all := ui.Rect{W: 500, H: 380}
	shown := inkedIn(tt, all, green)
	first := hidden.Peek()
	before := uitest.Baseline()
	uitest.Click(t, tt, "App")
	if !hidden.Peek()[1] || changed != 1 {
		t.Fatalf("hidden %v, changed %d", hidden.Peek(), changed)
	}
	if first[1] {
		t.Error("the caller's old slice changed")
	}
	uitest.Cues(t, before, sound.Toggle)
	tt.Advance(50 * time.Millisecond)
	uitest.Settles(t, tt, "fade")
	gone := inkedIn(tt, all, green)
	if gone*4 > shown {
		t.Errorf("green pixels %d then %d", shown, gone)
	}
	hidden.Set([]bool{false, false})
	tt.Frame()
	uitest.Settles(t, tt, "return")
	if back := inkedIn(tt, all, green); back*10 < shown*9 || changed != 1 {
		t.Errorf("green pixels %d of %d; changed %d", back, shown, changed)
	}
}

func TestStreamingScrolls(t *testing.T) {
	vs := followed([]float64{1, 3, 2})
	tt := uitest.Open(t, func() { Streaming("Load", vs, StreamingOptions{Window: 5}) }, 500, 340)
	uitest.Settles(t, tt, "chart")
	vs.Set([]float64{1, 3, 2, 7})
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	uitest.Settles(t, tt, "scroll")
	if !slices.Contains(tt.Texts(), "7") {
		t.Errorf("readout missing in %q", tt.Texts())
	}
	// A value within the scale moves the line alone.
	vs.Set([]float64{1, 3, 2, 7, 4})
	tt.Frame()
	// The readout rolls above the plot, so look below it.
	plot := func() string { img := tt.Image(); return string(img.Pix[80*img.Stride:]) }
	start := plot()
	uitest.Settles(t, tt, "scroll alone")
	if start == plot() {
		t.Error("the line jumped to its place")
	}
	// The same value keeps the readout still.
	tt.SetReduceMotion(true)
	vs.Set([]float64{1, 3, 2, 7, 4, 4})
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	if tt.Animating() || tt.FrameRequested() {
		t.Error("scrolled under Reduce Motion")
	}
}

func TestZoomChart(t *testing.T) {
	labels := []string{"a", "b", "c", "d", "e"}
	sr := Series{Name: "s", Values: []float64{1, 4, 2, 5, 3}}
	from, to, changed := ui.NewSignal(0), ui.NewSignal(2), 0
	tt := uitest.Open(t, func() {
		ZoomChart("x", labels, []Series{sr}, from, to, ZoomChartOptions{}).OnChange(func() { changed++ })
	}, 500, 400)
	uitest.Settles(t, tt, "chart")
	before := uitest.Baseline()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if from.Peek() != 1 || to.Peek() != 3 {
		t.Fatalf("Right gave %d–%d", from.Peek(), to.Peek())
	}
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if from.Peek() != 1 || to.Peek() != 2 {
		t.Fatalf("Up gave %d–%d", from.Peek(), to.Peek())
	}
	uitest.Cues(t, before, sound.Tick, sound.Tick)
	uitest.Settles(t, tt, "keys")
	r := uitest.Find(t, tt, "Zoom range")
	tt.Press(pt(r.X+2, r.Y+r.H/2), 0)
	for i := 1; i <= 8; i++ {
		tt.Advance(16 * time.Millisecond)
		tt.MoveTo(pt(r.X+2+(r.W-4)*float32(i)/8, r.Y+r.H/2))
	}
	tt.Release(pt(r.X+r.W-2, r.Y+r.H/2))
	tt.Frame()
	if from.Peek() != 0 || to.Peek() != 4 || changed < 3 {
		t.Errorf("drag gave %d–%d, changed %d", from.Peek(), to.Peek(), changed)
	}
	if !tt.HasText("e") {
		t.Errorf("zoomed chart misses e: %q", tt.Texts())
	}
	told := changed
	to.Set(3)
	tt.Frame()
	if tt.HasExactText("e") || changed != told {
		t.Errorf("outside range: texts %q, changed %d", tt.Texts(), changed-told)
	}
	uitest.Panics(t, "chart: ZoomChart \"x\" needs from < to within 5 labels", func() { to.Set(5) })
}

func TestZoomRangeClearsPick(t *testing.T) {
	from, to, changed := ui.NewSignal(0), ui.NewSignal(4), 0
	tt := uitest.Open(t, func() {
		ZoomChart("x", []string{"a", "b", "c", "d", "e"}, []Series{{Name: "s", Values: []float64{1, 4, 2, 5, 3}}}, from, to, ZoomChartOptions{}).
			OnChange(func() { changed++ })
	}, 500, 400)
	uitest.Settles(t, tt, "chart")
	tt.Key(0, ui.KeyTab)
	for range 4 {
		tt.Key(0, ui.KeyRight)
	}
	plain, before := string(tt.Image().Pix), uitest.Baseline()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	uitest.Cues(t, before, sound.Select)
	if changed != 0 || string(tt.Image().Pix) == plain {
		t.Errorf("a pick told %d changes of the range, or does not show", changed)
	}
	to.Set(1)
	tt.Frame()
	uitest.Settles(t, tt, "zoom")
}

func TestNetworkGraphDrags(t *testing.T) {
	at, changed := none(), 0
	tt := uitest.Open(t, func() {
		NetworkGraph("x", []string{"Ann", "Bo", "Cy"}, []Edge{{0, 1}, {1, 2}}, at, NetworkGraphOptions{}).OnChange(func() { changed++ })
	}, 500, 340)
	uitest.Settles(t, tt, "chart")
	r := uitest.Find(t, tt, "Bo")
	before := uitest.Baseline()
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.Press(pt(x, y), 0)
	for i := 1; i <= 8; i++ {
		tt.Advance(16 * time.Millisecond)
		tt.MoveTo(pt(x+float32(i)*5, y))
	}
	tt.Release(pt(x+40, y))
	tt.Frame()
	if moved := uitest.Find(t, tt, "Bo"); moved.X-r.X < 30 {
		t.Errorf("node at %v after drag from %v", moved, r)
	}
	if at.Peek() != -1 || changed != 1 {
		t.Errorf("at %d, changed %d", at.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Drop)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if changed != 2 {
		t.Errorf("arrow key changed %d", changed)
	}
}

func TestChartCard(t *testing.T) {
	var danger s.Color
	delta := ui.NewSignal(-3.5)
	tt := uitest.Open(t, func() {
		themed(&danger, func(t *ui.Theme) s.Color { return t.Danger })
		ChartCard("Revenue", "$12k", delta, ChartCardOptions{}, func() {
			Sparkline("Trend", []float64{1, 3, 2}, SparklineOptions{})
		})
	}, 400, 300)
	uitest.Settles(t, tt, "card")
	for _, w := range []string{"Revenue", "$12k", "-3.5%"} {
		if !slices.Contains(tt.Texts(), w) {
			t.Errorf("no %q in %q", w, tt.Texts())
		}
	}
	all := ui.Rect{W: 400, H: 300}
	if inkedIn(tt, all, danger) == 0 {
		t.Error("a fall is not danger")
	}
	delta.Set(2)
	tt.Frame()
	uitest.Rests(t, tt, "rise")
	if n := inkedIn(tt, all, danger); n != 0 || !slices.Contains(tt.Texts(), "+2.0%") {
		t.Errorf("a rise has %d danger pixels in %q", n, tt.Texts())
	}
}

func TestComboLinePicks(t *testing.T) {
	at := none()
	tt := uitest.Open(t, func() {
		Combo("x", months, func() Series { return Series{Name: "Bars", Values: []float64{1, 1, 10}} },
			func() Series { return Series{Name: "Line", Values: []float64{0, 5, 10}} }, at, ComboOptions{})
	}, 500, 340)
	uitest.Settles(t, tt, "chart")
	plot, feb := uitest.Find(t, tt, "x"), uitest.Find(t, tt, "Feb")
	before := uitest.Baseline()
	hit := float32(-1)
	for y := plot.Y; y < feb.Y && at.Peek() < 0; y += 2 {
		tt.ClickAt(pt(feb.X+feb.W/2, y))
		hit = y
	}
	// Feb's bar fills only the bottom tenth.
	if at.Peek() != 1 || hit > plot.Y+(feb.Y-plot.Y)*0.7 {
		t.Errorf("at %d, first hit at y %v of %v–%v", at.Peek(), hit, plot.Y, feb.Y)
	}
	uitest.Cues(t, before, sound.Select)
}

func TestMarimekkoThinColumn(t *testing.T) {
	tt := uitest.Open(t, func() {
		Marimekko("x", []string{"a", "b"}, []Series{{Name: "s", Values: []float64{1, 999}}}, none(), MarimekkoOptions{})
	}, 500, 340)
	uitest.Settles(t, tt, "chart")
	if r := uitest.Find(t, tt, "a, s: 1 (100%)"); r.W > 2 {
		t.Errorf("a 0.1%% column is %v wide", r.W)
	}
}
