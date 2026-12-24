package chart

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

func TestPanics(t *testing.T) {
	day := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	web := []Series{{Name: "s", Values: []float64{1, 2, 3}}}
	one, ab := []string{"a"}, []string{"a", "b"}
	var nilList func() []string
	var nilSeries *ui.Signal[[]Series]
	ran := 0
	for want, fn := range map[string]func(){
		"Venn \"x\" needs 2 or 3 sets; counts run A, B, AB or A, B, C, AB, AC, BC, ABC":   func() { Venn("x", ab, []float64{1, 2}, none(), VennOptions{}) },
		"Venn \"one\" needs 2 or 3 sets; counts run A, B, AB or A, B, C, AB, AC, BC, ABC": func() { Venn("one", one, []float64{1}, none(), VennOptions{}) },
		"Venn \"x\" counts must not be negative":                                          func() { Venn("x", ab, []float64{1, -2, 1}, none(), VennOptions{}) },
		"Rings \"x\" values must run 0 to 1":                                              func() { Rings("x", one, []float64{1.5}, none(), RingsOptions{}) },
		"Waffle \"x\" needs a value above zero":                                           func() { Waffle("x", one, []float64{0}, none(), WaffleOptions{}) },
		"YearHeat needs a label and 1 to 371 days":                                        func() { YearHeat("x", day, make([]float64, 372), none(), YearHeatOptions{}) },
		"Gantt \"x\" tasks must end after they start":                                     func() { Gantt("x", []Task{{"a", day, day}}, none(), GanttOptions{}) },
		"Gantt \"x\" needs tasks":                                                         func() { Gantt("x", []Task{}, none(), GanttOptions{}) },
		"Dendrogram \"x\" joins take each earlier cluster once, no lower": func() {
			Dendrogram("x", ab, []Join{{0, 0, 1}}, none(), DendrogramOptions{})
		},
		"Dendrogram \"low\" joins take each earlier cluster once, no lower": func() {
			Dendrogram("low", []string{"a", "b", "c"}, []Join{{0, 1, 2}, {3, 2, 1}}, none(), DendrogramOptions{})
		},
		"Dendrogram \"x\" needs two leaves and one join fewer": func() { Dendrogram("x", ab, []Join{}, none(), DendrogramOptions{}) },
		"NetworkGraph \"x\" edges need two known nodes":        func() { NetworkGraph("x", ab, []Edge{{0, 0}}, none(), NetworkGraphOptions{}) },
		"Annotated \"x\" notes need text on a known point":     func() { Annotated("x", months, web, []Note{{At: 5, Text: "n"}}, none(), AnnotatedOptions{}) },
		"RangeBand \"x\" bands must hold the line": func() {
			RangeBand("x", months, web[0].Values, []float64{2, 2, 2}, []float64{4, 4, 4}, none(), RangeBandOptions{})
		},
		"RangeBand \"x\" needs a low and high per label": func() {
			RangeBand("x", months, web[0].Values, []float64{2}, []float64{4}, none(), RangeBandOptions{})
		},
		"ErrorBars \"x\" errors must not be negative": func() {
			ErrorBars("x", months, web[0].Values, []float64{1, -1, 1}, none(), ErrorBarsOptions{})
		},
		"ErrorBars \"x\" needs an error per label": func() { ErrorBars("x", months, web[0].Values, []float64{1}, none(), ErrorBarsOptions{}) },
		"Pictogram \"x\" needs 100 icons a row at most; raise Per": func() {
			Pictogram("x", one, []float64{101}, "user", none(), PictogramOptions{})
		},
		"Pictogram \"x\" per must not be negative":        func() { Pictogram("x", one, []float64{1}, "user", none(), PictogramOptions{Per: -1}) },
		"Marimekko \"x\" columns need a value above zero": func() { Marimekko("x", one, []Series{{Name: "s", Values: []float64{0}}}, none(), MarimekkoOptions{}) },
		"Population \"x\" values must not be negative": func() {
			Population("x", one, func() Series { return Series{"l", []float64{-1}} }, func() Series { return Series{"r", []float64{1}} }, none(), PopulationOptions{})
		},
		"Population \"nil\" series need a value per label":               func() { Population("nil", one, nil, nil, none(), PopulationOptions{}) },
		"Streaming \"x\" window must be 2 or more":                       func() { Streaming("x", []float64{1}, StreamingOptions{Window: 1}) },
		"Streaming needs a label and values":                             func() { Streaming("x", []float64{}, StreamingOptions{}) },
		"ZoomChart \"x\" needs from < to within 3 labels":                func() { ZoomChart("x", months, web, ui.NewSignal(2), ui.NewSignal(1), ZoomChartOptions{}) },
		"ZoomChart \"nil\" needs from < to within 3 labels":              func() { ZoomChart("nil", months, web, nil, ui.NewSignal(1), ZoomChartOptions{}) },
		"ToggleLegend \"x\" needs a hidden flag per series":              func() { ToggleLegend("x", months, web, followed([]bool{}), none(), ToggleLegendOptions{}) },
		"ToggleLegend \"nil\" needs a hidden flag per series":            func() { ToggleLegend("nil", months, web, nil, none(), ToggleLegendOptions{}) },
		"ChartCard needs a title and content":                            func() { ChartCard("", "1", 0, ChartCardOptions{}, func() {}) },
		"ChartCard \"x\" values must be finite":                          func() { ChartCard("x", "1", math.NaN(), ChartCardOptions{}, func() {}) },
		"GaugeChart \"x\" needs lo < hi holding the value":               func() { GaugeChart("x", 120, 0, 100, GaugeChartOptions{}) },
		"GaugeChart \"x\" bands must rise within lo to hi":               func() { GaugeChart("x", 1, 0, 100, GaugeChartOptions{Bands: []float64{50, 40}}) },
		"GaugeChart needs a label":                                       func() { GaugeChart("", 1, 0, 100, GaugeChartOptions{}) },
		"Bullet \"x\" bands must rise above zero":                        func() { Bullet("x", 1, 2, BulletOptions{Bands: []float64{5, 3}}) },
		"Bullet \"x\" values must be zero or more, one above":            func() { Bullet("x", -1, 2, BulletOptions{}) },
		"Bullet needs a label":                                           func() { Bullet("", 1, 2, BulletOptions{}) },
		"Sparkline \"x\" values must be finite":                          func() { Sparkline("x", []float64{math.NaN()}, SparklineOptions{}) },
		"SparkBars \"x\" needs values":                                   func() { SparkBars("x", []float64{}, SparkBarsOptions{}) },
		"Sankey \"x\" flows must not loop":                               func() { Sankey("x", ab, []Flow{{0, 1, 1}, {1, 0, 1}}, none(), SankeyOptions{}) },
		"Sankey \"x\" needs flows":                                       func() { Sankey("x", ab, []Flow{}, none(), SankeyOptions{}) },
		"Sankey \"x\" flows need two known nodes and a value above zero": func() { Sankey("x", ab, []Flow{{0, 1, 0}}, none(), SankeyOptions{}) },
		"Treemap \"x\" leaves need values above zero":                    func() { Treemap("x", []Node{{Name: "a"}}, none(), TreemapOptions{}) },
		"Treemap needs a label and nodes":                                func() { Treemap("x", []Node{}, none(), TreemapOptions{}) },
		"TreeDiagram \"x\" nodes need names":                             func() { TreeDiagram("x", []Node{{}}, none(), TreeDiagramOptions{}) },
		"Sunburst \"x\" needs nodes with value":                          func() { Sunburst("x", []Node{{Name: "a"}}, none(), SunburstOptions{}) },
		"Radar \"x\" needs three spokes and a value above zero": func() {
			Radar("x", ab, []Series{{Name: "s", Values: []float64{1, 2}}}, none(), RadarOptions{})
		},
		"Funnel \"x\" first stage must be above zero":                func() { Funnel("x", ab, []float64{0, 1}, none(), FunnelOptions{}) },
		"Histogram \"x\" needs values and bins":                      func() { Histogram("x", []float64{1}, none(), HistogramOptions{Bins: -1}) },
		"Heatmap \"x\" needs a value row per row":                    func() { Heatmap("x", one, ab, [][]float64{}, none(), HeatmapOptions{}) },
		"Heatmap \"x\" rows need a value per column":                 func() { Heatmap("x", one, ab, [][]float64{{1}}, none(), HeatmapOptions{}) },
		"BoxPlot \"x\" groups need values":                           func() { BoxPlot("x", []Group{{Name: "a"}}, none(), BoxPlotOptions{}) },
		"Candles \"x\" needs candles":                                func() { Candles("x", []Candle{}, none(), CandlesOptions{}) },
		"OHLC \"x\" candles need low and high around open and close": func() { OHLC("x", []Candle{{"a", 1, 1, 1, 3}}, none(), OHLCOptions{}) },
		"Scatter \"x\" sizes must not be negative":                   func() { Scatter("x", []Point{{Name: "a", Size: -1}}, none(), ScatterOptions{}) },
		"StackedArea \"x\" stacks values of zero or more": func() {
			StackedArea("x", one, []Series{{Name: "s", Values: []float64{-1}}}, none(), StackedAreaOptions{})
		},
		"Line \"x\" names need text and no twins": func() {
			Line("x", []string{"a", "a"}, []Series{{Name: "s", Values: []float64{1, 2}}}, none(), LineOptions{})
		},
		"Line needs a label and names":           func() { Line("x", nilList, web, none(), LineOptions{}) },
		"Line \"x\" needs series":                func() { Line("x", months, nilSeries, none(), LineOptions{}) },
		"Line \"x\" needs a choice from -1 to 2": func() { Line("x", months, web, ui.NewSignal(3), LineOptions{}) },
		"Pie \"x\" needs a value per name":       func() { Pie("x", ab, []float64{1}, none(), PieOptions{}) },
		"Pie \"x\" needs a choice from -1 to 1":  func() { Pie("x", ab, []float64{1, 1}, nil, PieOptions{}) },
	} {
		ran++
		panics(t, "chart: "+want, fn)
	}
	if ran != 61 {
		t.Errorf("%d cases ran", ran)
	}
	panics(t, "icon: Must no icon \"no-such-icon\"", func() { Pictogram("x", one, []float64{1}, "no-such-icon", none(), PictogramOptions{}) })
}

func TestLaterBadChoicePanics(t *testing.T) {
	last := map[string]int{"Histogram": 3, "Heatmap": 3, "Scatter": 1, "Bubble": 1, "BoxPlot": 1, "Bump": 1, "Parallel": 1, "WeekdayBars": 6, "Gantt": 1}
	runAll(t, append(markCases(), drawnCases()...), chartCase.title, func(t *testing.T, k chartCase) {
		top, ok := last[k.name]
		if !ok {
			top = 2
		}
		at := none()
		uitest.Open(t, func() { k.view(at) }, 500, 400)
		uitest.Panics(t, fmt.Sprintf("chart: %s \"x\" needs a choice from -1 to %d", k.name, top), func() { at.Set(top + 1) })
		at.Set(top)
	})
}

func TestNegativeValuesPanic(t *testing.T) {
	n, v := []string{"a", "b"}, []float64{2, -1}
	ran := 0
	for name, fn := range map[string]func(){
		"Funnel":     func() { Funnel("x", n, v, none(), FunnelOptions{}) },
		"Pictogram":  func() { Pictogram("x", n, v, "user", none(), PictogramOptions{}) },
		"Pie":        func() { Pie("x", n, v, none(), PieOptions{}) },
		"PolarArea":  func() { PolarArea("x", n, v, none(), PolarAreaOptions{}) },
		"RadialBars": func() { RadialBars("x", n, v, none(), RadialBarsOptions{}) },
		"Waffle":     func() { Waffle("x", n, v, none(), WaffleOptions{}) },
	} {
		ran++
		panics(t, "chart: "+name+" \"x\" values must not be negative", fn)
	}
	if ran != 6 {
		t.Errorf("%d cases ran", ran)
	}
}
