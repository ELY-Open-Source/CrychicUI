package chart

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

var (
	two     = []Series{{Name: "Web", Values: []float64{3, 5, 2}}, {Name: "App", Values: []float64{1, 2, 4}}}
	candles = []Candle{{"Jan", 10, 14, 9, 13}, {"Feb", 13, 15, 11, 12}, {"Mar", 12, 16, 12, 15}}
)

func webSeries() Series { return two[0] }
func appSeries() Series { return two[1] }

// markCases are the charts whose marks take a click.
func markCases() []chartCase {
	day := time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)
	tree := []Node{{Name: "Root", Children: []Node{{Name: "Left"}, {Name: "Right"}}}}
	week := []Series{{Name: "W1", Values: []float64{1, 2, 3, 4, 5, 6, 7}}, {Name: "W2", Values: []float64{1, 2, 3, 4, 5, 6, 7}}}
	vs := two[0].Values
	type at = *ui.Signal[int]
	return []chartCase{
		{"HBars", func(a at) ui.Element { return HBars("x", months, []float64{3, 6, 1}, a, HBarsOptions{}) }, "Mar: 1", 2},
		{"GroupedBars", func(a at) ui.Element { return GroupedBars("x", months, two, a, GroupedBarsOptions{}) }, "Feb, App: 2", 1},
		{"StackedBars", func(a at) ui.Element { return StackedBars("x", months, two, a, StackedBarsOptions{}) }, "Mar, Web: 2", 2},
		{"Histogram", func(a at) ui.Element {
			return Histogram("x", []float64{0, 1, 1, 2, 3, 3, 3, 4}, a, HistogramOptions{Bins: 4})
		}, "3–4: 4", 3},
		{"Waterfall", func(a at) ui.Element {
			return Waterfall("x", []string{"Start", "Loss"}, []float64{10, -4}, a, WaterfallOptions{})
		}, "Total: +6", 2},
		{"Heatmap", func(a at) ui.Element {
			return Heatmap("x", []string{"A", "B"}, []string{"X", "Y"}, [][]float64{{1, 2}, {3, 4}}, a, HeatmapOptions{})
		}, "B, X: 3", 2},
		{"Treemap", func(a at) ui.Element {
			return Treemap("x", []Node{{Name: "Big", Value: 6}, {Name: "Mid", Value: 3}, {Name: "Low", Value: 1}}, a, TreemapOptions{})
		}, "Mid: 3", 1},
		{"Scatter", func(a at) ui.Element {
			return Scatter("x", []Point{{Name: "a", X: 1, Y: 2}, {Name: "b", X: 3, Y: 1}}, a, ScatterOptions{})
		}, "b: 3, 1", 1},
		{"Bubble", func(a at) ui.Element {
			return Bubble("x", []Point{{Name: "a", X: 1, Y: 2, Size: 9}, {Name: "b", X: 3, Y: 1, Size: 1}}, a, BubbleOptions{})
		}, "a: 1, 2", 0},
		{"BoxPlot", func(a at) ui.Element {
			return BoxPlot("x", []Group{{"A", []float64{1, 2, 3, 4, 5}}, {"B", []float64{2, 4, 6}}}, a, BoxPlotOptions{})
		}, "B: median 4, 3–5", 1},
		{"Candles", func(a at) ui.Element { return Candles("x", candles, a, CandlesOptions{}) }, "Feb: open 13, high 15, low 11, close 12", 1},
		{"Funnel", func(a at) ui.Element {
			return Funnel("x", []string{"Visit", "Cart", "Buy"}, []float64{100, 40, 10}, a, FunnelOptions{})
		}, "Cart: 40", 1},
		{"Sankey", func(a at) ui.Element {
			return Sankey("x", []string{"Ads", "Site", "Buy"}, []Flow{{0, 1, 5}, {1, 2, 3}}, a, SankeyOptions{})
		}, "Site: 5", 1},
		{"ErrorBars", func(a at) ui.Element { return ErrorBars("x", months, vs, []float64{1, 1, 1}, a, ErrorBarsOptions{}) }, "Feb: 5 ± 1", 1},
		{"DotPlot", func(a at) ui.Element { return DotPlot("x", months, vs, a, DotPlotOptions{}) }, "Feb: 5", 1},
		{"Lollipop", func(a at) ui.Element { return Lollipop("x", months, vs, a, LollipopOptions{}) }, "Mar: 2", 2},
		{"Dumbbell", func(a at) ui.Element { return Dumbbell("x", months, webSeries, appSeries, a, DumbbellOptions{}) }, "Feb: Web 5, App 2", 1},
		{"Slope", func(a at) ui.Element { return Slope("x", months, webSeries, appSeries, a, SlopeOptions{}) }, "Mar: Web 2, App 4", 2},
		{"Bump", func(a at) ui.Element { return Bump("x", months, two, a, BumpOptions{}) }, "App: #1 in Mar", 1},
		{"Parallel", func(a at) ui.Element { return Parallel("x", months, two, a, ParallelOptions{}) }, "App, Feb: 2", 1},
		{"Population", func(a at) ui.Element { return Population("x", months, webSeries, appSeries, a, PopulationOptions{}) }, "Feb: Web 5, App 2", 1},
		{"Marimekko", func(a at) ui.Element { return Marimekko("x", months, two, a, MarimekkoOptions{}) }, "Mar, App: 4 (67%)", 2},
		{"WeekdayBars", func(a at) ui.Element { return WeekdayBars("x", week, a, WeekdayBarsOptions{}) }, "Wed, W2: 3", 2},
		{"Gantt", func(a at) ui.Element {
			return Gantt("x", []Task{{"Plan", day, day.AddDate(0, 0, 3)}, {"Build", day.AddDate(0, 0, 2), day.AddDate(0, 0, 9)}}, a, GanttOptions{})
		}, "Build: Jan 7 – Jan 14", 1},
		{"Combo", func(a at) ui.Element { return Combo("x", months, webSeries, appSeries, a, ComboOptions{}) }, "Feb: Web 5, App 2", 1},
		{"Pictogram", func(a at) ui.Element { return Pictogram("x", months, vs, "user", a, PictogramOptions{}) }, "Feb: 5", 1},
		{"TreeDiagram", func(a at) ui.Element { return TreeDiagram("x", tree, a, TreeDiagramOptions{}) }, "Right", 2},
		{"Dendrogram", func(a at) ui.Element {
			return Dendrogram("x", []string{"a", "b", "c"}, []Join{{0, 1, 1}, {3, 2, 3}}, a, DendrogramOptions{})
		}, "c", 2},
		{"NetworkGraph", func(a at) ui.Element {
			return NetworkGraph("x", []string{"Ann", "Bo", "Cy"}, []Edge{{0, 1}, {1, 2}}, a, NetworkGraphOptions{})
		}, "Bo", 1},
	}
}

func TestMarksPick(t *testing.T) {
	runAll(t, markCases(), chartCase.title, func(t *testing.T, k chartCase) {
		at, changed := none(), 0
		tt := uitest.Open(t, func() { k.view(at).OnChange(func() { changed++ }) }, 600, 400)
		uitest.Settles(t, tt, "chart")
		before := uitest.Baseline()
		// A dot can cover its bar.
		tt.ClickAt(uitest.Find(t, tt, k.tip).Center())
		if at.Peek() != k.want || changed != 1 {
			t.Errorf("at %d, want %d; changed %d", at.Peek(), k.want, changed)
		}
		uitest.Cues(t, before, sound.Select)
		uitest.Rests(t, tt, "pick")
	})
}

// A choice set from outside shows and tells nobody.
func TestOutsideChoiceShows(t *testing.T) {
	runAll(t, append(markCases(), drawnCases()...), chartCase.title, func(t *testing.T, k chartCase) {
		at, changed := none(), 0
		tt := uitest.Open(t, func() { k.view(at).OnChange(func() { changed++ }) }, 600, 400)
		uitest.Settles(t, tt, "chart")
		plain := tt.Image()
		at.Set(k.want)
		tt.Frame()
		uitest.Rests(t, tt, "choice")
		diff := 0
		for i, p := range tt.Image().Pix {
			if p != plain.Pix[i] {
				diff++
			}
		}
		if diff < 20 || changed != 0 {
			t.Errorf("%d bytes changed, OnChange heard %d", diff, changed)
		}
	})
}

// drawnCases are the charts that pick the hovered label.
func drawnCases() []chartCase {
	type at = *ui.Signal[int]
	hidden := func() *ui.Signal[[]bool] { return followed([]bool{false, false}) }
	return []chartCase{
		{"Line", func(a at) ui.Element { return Line("x", months, two, a, LineOptions{}) }, "Feb: Web 5, App 2", 1},
		{"Area", func(a at) ui.Element { return Area("x", months, two, a, AreaOptions{}) }, "Feb: Web 5, App 2", 1},
		{"StackedArea", func(a at) ui.Element { return StackedArea("x", months, two, a, StackedAreaOptions{}) }, "Feb: Web 5, App 2", 1},
		{"StepLine", func(a at) ui.Element { return StepLine("x", months, two, a, StepLineOptions{}) }, "Feb: Web 5, App 2", 1},
		{"Spline", func(a at) ui.Element { return Spline("x", months, []Series{web, app}, a, SplineOptions{}) }, "Feb: Web 5.5, App 2.5", 1},
		{"Stream", func(a at) ui.Element { return Stream("x", months, []Series{web, app}, a, StreamOptions{}) }, "Feb: Web 5.5, App 2.5", 1},
		{"Crosshair", func(a at) ui.Element { return Crosshair("x", months, []Series{web}, a, CrosshairOptions{}) }, "Feb: Web 5.5", 1},
		{"Annotated", func(a at) ui.Element {
			return Annotated("x", months, []Series{web}, []Note{{At: 0, Text: "Launch"}}, a, AnnotatedOptions{})
		}, "Feb: Web 5.5", 1},
		{"Threshold", func(a at) ui.Element { return Threshold("x", months, web.Values, 4, a, ThresholdOptions{}) }, "Feb: x 5.5", 1},
		{"ToggleLegend", func(a at) ui.Element {
			return ToggleLegend("x", months, []Series{web, app}, hidden(), a, ToggleLegendOptions{})
		}, "Feb: Web 5.5, App 2.5", 1},
		{"RangeBand", func(a at) ui.Element {
			return RangeBand("x", months, web.Values, []float64{2, 4, 1}, []float64{4, 7, 3}, a, RangeBandOptions{})
		}, "Feb: 5.5 (4–7)", 1},
		{"OHLC", func(a at) ui.Element { return OHLC("x", candles, a, OHLCOptions{}) }, "Feb: open 13, high 15, low 11, close 12", 1},
		{"Violin", func(a at) ui.Element {
			return Violin("x", []Group{{"Jan", []float64{1, 2, 3}}, {"Feb", []float64{2, 4, 4, 6}}, {"Mar", []float64{5}}}, a, ViolinOptions{})
		}, "Feb: median 4, 4 values", 1},
	}
}

func TestDrawnPick(t *testing.T) {
	runAll(t, drawnCases(), chartCase.title, func(t *testing.T, k chartCase) {
		at, changed := none(), 0
		tt := uitest.Open(t, func() { k.view(at).OnChange(func() { changed++ }) }, 500, 340)
		uitest.Settles(t, tt, "chart")
		feb := uitest.Find(t, tt, "Feb")
		tt.MoveTo(pt(feb.X+feb.W/2, 120))
		tt.Frame()
		if !tt.HasText(k.tip) {
			t.Fatalf("no tip %q in %q", k.tip, tt.Texts())
		}
		before := uitest.Baseline()
		tt.ClickAt(pt(feb.X+feb.W/2, 120))
		if at.Peek() != k.want || changed != 1 {
			t.Errorf("at %d, changed %d", at.Peek(), changed)
		}
		uitest.Cues(t, before, sound.Select)
		uitest.Rests(t, tt, "pick")
	})
}

// Another Spacing scales the default height and gaps.
func TestSpacingScales(t *testing.T) {
	runAll(t, append(markCases(), drawnCases()...), chartCase.title, func(t *testing.T, k chartCase) {
		high := func(spacing float32) float32 {
			var root ui.Element
			tt := uitest.Open(t, func() {
				th := *ui.LightTheme()
				th.Spacing = spacing
				ui.Current().SetTheme(&th)
				root = k.view(none())
			}, 700, 700)
			uitest.Rests(t, tt, "chart")
			return root.LayoutBounds().H
		}
		if a, b := high(4), high(6); b < a*1.2 {
			t.Errorf("height %v at 4, %v at 6", a, b)
		}
	})
}
