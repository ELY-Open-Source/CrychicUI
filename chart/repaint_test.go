package chart

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

// changeCase is a chart whose data flips.
type changeCase struct {
	name string
	view func(on func() bool)
}

func (k changeCase) title() string { return k.name }

// either is a while on, else b.
func either[T any](on func() bool, a, b T) func() T {
	return func() T {
		if on() {
			return a
		}
		return b
	}
}

// drawn fails where a resting picture is out of date.
func drawn(t *testing.T, tt *ui.Tester, when string) {
	t.Helper()
	shown := tt.Image().Pix
	// Setting the scale draws every element again.
	tt.SetScale(1)
	n, now := 0, tt.Image().Pix
	for i, p := range shown {
		if p != now[i] {
			n++
		}
	}
	if n > 0 {
		t.Errorf("%s: %d bytes show an old picture", when, n)
	}
}

func changeCases() []changeCase {
	names, chain := []string{"Ann", "Bo", "Cy", "Di"}, []Edge{{0, 1}, {1, 2}}
	from, to := ui.NewSignal(0), ui.NewSignal(1)
	return []changeCase{
		{"NetworkNodes", func(on func() bool) {
			NetworkGraph("x", either(on, names, names[:3]), chain, none(), NetworkGraphOptions{})
		}},
		{"NetworkEdges", func(on func() bool) {
			NetworkGraph("x", names, either(on, []Edge{{0, 2}}, chain), none(), NetworkGraphOptions{})
		}},
		{"Combo", func(on func() bool) {
			line := either(on, Series{Name: "Line", Values: []float64{0, 9, 10}}, Series{Name: "Line", Values: []float64{0, 2, 10}})
			Combo("x", months, webSeries, line, none(), ComboOptions{})
		}},
		// The quartiles stay, so only the median moves.
		{"BoxPlot", func(on func() bool) {
			BoxPlot("x", either(on, []Group{{"A", []float64{1, 2, 3.8, 4, 5}}}, []Group{{"A", []float64{1, 2, 2.2, 4, 5}}}), none(), BoxPlotOptions{})
		}},
		{"Bars", func(on func() bool) {
			Bars("x", months, either(on, []float64{3, 9, 2}, []float64{3, 5, 2}), none(), BarsOptions{})
		}},
		{"GaugeChart", func(on func() bool) { GaugeChart("x", either(on, 80.0, 20.0), 0, 100, GaugeChartOptions{}) }},
		{"Sparkline", func(on func() bool) {
			Sparkline("x", either(on, []float64{1, 9, 2}, []float64{1, 3, 2}), SparklineOptions{})
		}},
		// The scale stays, so only the scroll moves the line.
		{"Streaming", func(on func() bool) {
			Streaming("x", either(on, []float64{1, 7, 2, 4}, []float64{1, 7, 2}), StreamingOptions{Window: 5})
		}},
		// The change lies outside the range shown.
		{"ZoomSeries", func(on func() bool) {
			rows := either(on, []Series{{Name: "s", Values: []float64{1, 9, 8, 2}}}, []Series{{Name: "s", Values: []float64{1, 9, 2, 8}}})
			ZoomChart("x", []string{"a", "b", "c", "d"}, rows, from, to, ZoomChartOptions{})
		}},
		{"ZoomRange", func(on func() bool) {
			end := ui.NewSignal(3)
			ui.Watch(either(on, 1, 3), func(i, _ int) { end.Set(i) })
			ZoomChart("x", []string{"a", "b", "c", "d"}, []Series{{Name: "s", Values: []float64{1, 4, 2, 5}}}, from, end, ZoomChartOptions{})
		}},
	}
}

// What grew or changed is drawn at rest.
func TestDrawsWhereItRests(t *testing.T) {
	cases := changeCases()
	choice := func(name string, view func(at *ui.Signal[int]) ui.Element) {
		cases = append(cases, changeCase{name + "Choice", func(on func() bool) {
			at := none()
			ui.Watch(either(on, 1, -1), func(i, _ int) { at.Set(i) })
			view(at)
		}})
	}
	for _, k := range append(markCases(), drawnCases()...) {
		choice(k.name, k.view)
	}
	for _, k := range wheelCases() {
		choice(k.name, k.view)
	}
	runAll(t, cases, changeCase.title, func(t *testing.T, k changeCase) {
		on := ui.NewSignal(false)
		tt := uitest.Open(t, func() { k.view(on.Get) }, 500, 400)
		for _, stage := range []string{"growth", "change"} {
			uitest.Rests(t, tt, stage)
			drawn(t, tt, stage)
			before := string(tt.Image().Pix)
			on.Set(true)
			tt.Frame()
			tt.Advance(time.Second)
			if changed := string(tt.Image().Pix) != before; changed != (stage == "growth") {
				t.Errorf("after %s the flip shows: %v", stage, changed)
			}
		}
	})
}

// A moving chart matches a twin drawn anew.
func TestDrawsEveryFrame(t *testing.T) {
	runAll(t, changeCases(), changeCase.title, func(t *testing.T, k changeCase) {
		on := [2]*ui.Signal[bool]{ui.NewSignal(false), ui.NewSignal(false)}
		var tts [2]*ui.Tester
		for i := range tts {
			tts[i] = uitest.Open(t, func() { k.view(on[i].Get) }, 500, 400)
			uitest.Settles(t, tts[i], "chart")
			on[i].Set(true)
		}
		for frame := range 40 {
			tts[0].Frame()
			tts[1].SetScale(1)
			if string(tts[0].Image().Pix) != string(tts[1].Image().Pix) {
				t.Fatalf("frame %d shows an old picture", frame)
			}
		}
	})
}

// Another count of nodes takes its place on a ring.
func TestNetworkGrowsNewRing(t *testing.T) {
	names, n := []string{"Ann", "Bo", "Cy", "Di"}, ui.NewSignal(3)
	open := func(nodes func() []string) *ui.Tester {
		tt := uitest.Open(t, func() { NetworkGraph("x", nodes, []Edge{{0, 1}}, none(), NetworkGraphOptions{}) }, 500, 340)
		uitest.Settles(t, tt, "chart")
		return tt
	}
	tt, fresh := open(func() []string { return names[:n.Get()] }), open(func() []string { return names })
	n.Set(4)
	tt.Frame()
	uitest.Rests(t, tt, "ring")
	for _, name := range names {
		if got, want := uitest.Find(t, tt, name), uitest.Find(t, fresh, name); got != want {
			t.Errorf("%s at %v, want %v", name, got, want)
		}
	}
}

func TestDrawsWhatInputMoves(t *testing.T) {
	tt := uitest.Open(t, func() {
		Pie("pie", []string{"a", "b", "c"}, []float64{1, 1, 1}, none(), PieOptions{})
		Sparkline("line", []float64{1, 4, 2, 5}, SparklineOptions{Width: 200, Height: 40})
		SparkBars("bars", []float64{1, 4, 2, 5}, SparkBarsOptions{Width: 200, Height: 40})
		NetworkGraph("graph", []string{"Ann", "Bo"}, []Edge{{0, 1}}, none(), NetworkGraphOptions{})
		ui.Button("Next")
	}, 500, 800)
	uitest.Settles(t, tt, "charts")
	for _, name := range []string{"pie", "Ann"} {
		if err := tt.Focus(name); err != nil {
			t.Fatal(err)
		}
		for range 3 {
			tt.Key(0, ui.KeyRight)
			drawn(t, tt, name+" by keys")
		}
	}
	if err := tt.Focus("pie"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	if err := tt.Focus("Next"); err != nil {
		t.Fatal(err)
	}
	if a, _ := tt.AccessNamed("pie"); a.Description != "" {
		t.Errorf("%q stays highlighted after the focus left", a.Description)
	}
	drawn(t, tt, "pie left")
	for _, name := range []string{"line", "bars"} {
		r := uitest.Find(t, tt, name)
		for _, k := range []float32{0.1, 0.4, 0.9} {
			tt.MoveTo(pt(r.X+r.W*k, r.Y+r.H/2))
			drawn(t, tt, name+" by pointer")
		}
	}
}

// Keys with a modifier belong to the app.
func TestModifiedKeysPass(t *testing.T) {
	from, to, changed := ui.NewSignal(0), ui.NewSignal(1), 0
	tt := uitest.Open(t, func() {
		count := func() { changed++ }
		Pie("pie", []string{"a", "b"}, []float64{1, 1}, none(), PieOptions{}).OnChange(count)
		ZoomChart("zoom", months, two, from, to, ZoomChartOptions{}).OnChange(count)
		NetworkGraph("graph", []string{"Ann", "Bo"}, []Edge{{0, 1}}, none(), NetworkGraphOptions{}).OnChange(count)
	}, 500, 900)
	uitest.Settles(t, tt, "charts")
	for _, name := range []string{"pie", "Zoom range", "Ann"} {
		if err := tt.Focus(name); err != nil {
			t.Fatal(err)
		}
		tt.Key(ui.Shift, ui.KeyRight)
		if a, _ := tt.AccessNamed(name); name == "pie" && a.Description != "" {
			t.Errorf("Shift+Right highlights %q", a.Description)
		}
		if changed != 0 {
			t.Fatalf("%s: Shift+Right changed the chart", name)
		}
	}
	tt.Key(0, ui.KeyRight)
	if changed != 1 {
		t.Errorf("Right alone told %d changes, want 1", changed)
	}
}

func TestTipTimerEndsWithChart(t *testing.T) {
	on := ui.NewSignal(true)
	tt := uitest.Open(t, func() {
		ui.Show(on, func() { Pie("x", []string{"a", "b"}, []float64{1, 1}, none(), PieOptions{}) })
	}, 500, 500)
	uitest.Settles(t, tt, "pie")
	r := uitest.Find(t, tt, "x")
	tt.MoveTo(pt(r.X+r.W*0.75, r.Y+r.H/2))
	if tt.Timers() != 1 {
		t.Fatalf("%d timers under the pointer, want the tip's", tt.Timers())
	}
	on.Set(false)
	tt.Frame()
	if n := tt.Timers(); n != 0 {
		t.Errorf("%d timers left behind", n)
	}
}
