package gallery

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/chart"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var chartEntries = []Entry{
	{711, "Line", "chart", "Line series over axes.", demoLine},
	{712, "Area", "chart", "Filled line series.", demoArea},
	{713, "StackedArea", "chart", "Areas stacked.", demoStackedArea},
	{714, "Bars", "chart", "Vertical bars.", demoBars},
	{715, "HBars", "chart", "Horizontal bars.", demoHBars},
	{716, "GroupedBars", "chart", "Bars side by side.", demoGroupedBars},
	{717, "StackedBars", "chart", "Bars stacked.", demoStackedBars},
	{718, "Pie", "chart", "Slices; the chosen one lifts.", demoPie},
	{719, "Donut", "chart", "A ring with its total.", demoDonut},
	{720, "RadialBars", "chart", "Concentric arcs.", demoRadialBars},
	{721, "GaugeChart", "chart", "Bands and a needle.", demoGaugeChart},
	{722, "Scatter", "chart", "Points on two axes.", demoScatter},
	{723, "Bubble", "chart", "Points sized by a third value.", demoBubble},
	{724, "Histogram", "chart", "Binned counts.", demoHistogram},
	{725, "BoxPlot", "chart", "Quartiles and whiskers.", demoBoxPlot},
	{726, "Violin", "chart", "Mirrored density.", demoViolin},
	{727, "Candles", "chart", "Open, high, low, close.", demoCandles},
	{728, "OHLC", "chart", "Ticks on range lines.", demoOHLC},
	{729, "Heatmap", "chart", "Cells shaded by value.", demoHeatmap},
	{730, "Treemap", "chart", "Rectangles sized by value.", demoTreemap},
	{731, "Sunburst", "chart", "Rings of nested shares.", demoSunburst},
	{732, "Funnel", "chart", "Narrowing stages with rates.", demoFunnel},
	{733, "Sankey", "chart", "Flows between nodes.", demoSankey},
	{734, "Radar", "chart", "Values on spokes.", demoRadar},
	{735, "PolarArea", "chart", "Wedges sized by value.", demoPolarArea},
	{736, "Waterfall", "chart", "Steps to a total.", demoWaterfall},
	{737, "Bullet", "chart", "A bar against a target.", demoBullet},
	{738, "Sparkline", "chart", "A tiny line.", demoSparkline},
	{739, "SparkBars", "chart", "Tiny bars.", demoSparkBars},
	{740, "StepLine", "chart", "A line in steps.", demoStepLine},
}

func init() { register(chartEntries...) }

var (
	chartMonths = []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun"}
	chartWeb    = []float64{12, 18, 15, 24, 28, 31}
	chartApp    = []float64{6, 9, 14, 13, 19, 22}
	chartShares = []string{"iOS", "Android", "Web", "Desktop"}
	chartUsers  = []float64{42, 31, 18, 9}
)

// chartBox holds a chart and a shuffle button.
func chartBox(log func(string), w float32, build func(shift func() int, at *ui.Signal[int]) ui.Element) {
	at, shift := ui.NewSignal(-1), ui.NewSignal(0)
	ui.Column().Style(s.Width(w), s.Gap(12)).Children(func() {
		build(shift.Get, at).OnChange(func() { log(fmt.Sprintf("chose %d", at.Peek())) })
		button.Outline("Shuffle data", func() {
			at.Set(-1)
			shift.Set(shift.Peek() + 1)
			log(fmt.Sprintf("data %d", shift.Peek()))
		})
	})
}

// rotated turns vs by n places.
func rotated(vs []float64, n int) []float64 {
	out := make([]float64, len(vs))
	for i := range vs {
		out[i] = vs[(i+n)%len(vs)]
	}
	return out
}

// turned follows shift with vs rotated by it.
func turned(vs []float64, shift func() int) func() []float64 {
	return func() []float64 { return rotated(vs, shift()) }
}

// chartRow is turned as a named series.
func chartRow(name string, vs []float64, shift func() int) func() chart.Series {
	return func() chart.Series { return chart.Series{Name: name, Values: rotated(vs, shift())} }
}

// chartTwo are two series that move with shift.
func chartTwo(shift func() int) func() []chart.Series {
	web, app := chartRow("Web", chartWeb, shift), chartRow("App", chartApp, shift)
	return func() []chart.Series { return []chart.Series{web(), app()} }
}

func demoLine(log func(string)) {
	chartBox(log, 560, func(shift func() int, at *ui.Signal[int]) ui.Element {
		return chart.Line("Visits", chartMonths, chartTwo(shift), at, chart.LineOptions{})
	})
}

func demoArea(log func(string)) {
	chartBox(log, 560, func(shift func() int, at *ui.Signal[int]) ui.Element {
		return chart.Area("Visits", chartMonths, chartTwo(shift), at, chart.AreaOptions{})
	})
}

func demoStackedArea(log func(string)) {
	chartBox(log, 560, func(shift func() int, at *ui.Signal[int]) ui.Element {
		return chart.StackedArea("Visits", chartMonths, chartTwo(shift), at, chart.StackedAreaOptions{})
	})
}

func demoBars(log func(string)) {
	chartBox(log, 560, func(shift func() int, at *ui.Signal[int]) ui.Element {
		return chart.Bars("Sales", chartMonths, turned(chartWeb, shift), at, chart.BarsOptions{})
	})
}

func demoHBars(log func(string)) {
	chartBox(log, 560, func(shift func() int, at *ui.Signal[int]) ui.Element {
		return chart.HBars("Users", chartShares, turned(chartUsers, shift), at, chart.HBarsOptions{})
	})
}

func demoGroupedBars(log func(string)) {
	chartBox(log, 560, func(shift func() int, at *ui.Signal[int]) ui.Element {
		return chart.GroupedBars("Visits", chartMonths, chartTwo(shift), at, chart.GroupedBarsOptions{})
	})
}

func demoStackedBars(log func(string)) {
	chartBox(log, 560, func(shift func() int, at *ui.Signal[int]) ui.Element {
		return chart.StackedBars("Visits", chartMonths, chartTwo(shift), at, chart.StackedBarsOptions{})
	})
}

func demoPie(log func(string)) {
	chartBox(log, 400, func(shift func() int, at *ui.Signal[int]) ui.Element {
		return chart.Pie("Users by platform", chartShares, turned(chartUsers, shift), at, chart.PieOptions{})
	})
}

func demoDonut(log func(string)) {
	chartBox(log, 400, func(shift func() int, at *ui.Signal[int]) ui.Element {
		return chart.Donut("Users by platform", chartShares, turned(chartUsers, shift), at, chart.DonutOptions{})
	})
}

func demoRadialBars(log func(string)) {
	chartBox(log, 400, func(shift func() int, at *ui.Signal[int]) ui.Element {
		return chart.RadialBars("Goals", chartShares, turned(chartUsers, shift), at, chart.RadialBarsOptions{})
	})
}

func demoPolarArea(log func(string)) {
	chartBox(log, 400, func(shift func() int, at *ui.Signal[int]) ui.Element {
		return chart.PolarArea("Users by platform", chartShares, turned(chartUsers, shift), at, chart.PolarAreaOptions{})
	})
}

func demoScatter(log func(string)) {
	chartBox(log, 560, func(shift func() int, at *ui.Signal[int]) ui.Element {
		return chart.Scatter("Height and weight", chartPoints(shift), at, chart.ScatterOptions{})
	})
}

func demoBubble(log func(string)) {
	chartBox(log, 560, func(shift func() int, at *ui.Signal[int]) ui.Element {
		return chart.Bubble("Cities", chartPoints(shift), at, chart.BubbleOptions{})
	})
}

// chartPoints are six named points that move with shift.
func chartPoints(shift func() int) func() []chart.Point {
	return func() []chart.Point {
		var pts []chart.Point
		for i, m := range chartMonths {
			pts = append(pts, chart.Point{Name: m, X: chartWeb[i], Y: rotated(chartApp, shift())[i], Size: chartUsers[i%4]})
		}
		return pts
	}
}
