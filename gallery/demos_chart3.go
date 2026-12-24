package gallery

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/chart"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var chartEntries2 = []Entry{
	{741, "Spline", "chart", "A smooth curve through points.", demoSpline},
	{742, "Combo", "chart", "Bars and a line on two axes.", demoCombo},
	{743, "RangeBand", "chart", "A line in a shaded band.", demoRangeBand},
	{744, "ErrorBars", "chart", "Points with error whiskers.", demoErrorBars},
	{745, "DotPlot", "chart", "A dot per category.", demoDotPlot},
	{746, "Lollipop", "chart", "Stems with dots.", demoLollipop},
	{747, "Dumbbell", "chart", "Two dots joined per category.", demoDumbbell},
	{748, "Slope", "chart", "Lines between two columns.", demoSlope},
	{749, "Bump", "chart", "Ranks over time.", demoBump},
	{750, "Stream", "chart", "Areas stacked around a center.", demoStream},
	{751, "Waffle", "chart", "A grid of cells by share.", demoWaffle},
	{752, "Pictogram", "chart", "Rows of icons by count.", demoPictogram},
	{753, "YearHeat", "chart", "A year of day cells.", demoYearHeat},
	{754, "Gantt", "chart", "Task bars on a time axis.", demoGantt},
	{755, "NetworkGraph", "chart", "Nodes and edges; nodes drag.", demoNetworkGraph},
	{756, "TreeDiagram", "chart", "A hierarchy of linked boxes.", demoTreeDiagram},
	{757, "Dendrogram", "chart", "A cluster tree of joins.", demoDendrogram},
	{758, "Parallel", "chart", "Lines across parallel axes.", demoParallel},
	{759, "Venn", "chart", "Overlapping sets with counts.", demoVenn},
	{760, "Rings", "chart", "Concentric progress rings.", demoChartRings},
	{761, "Streaming", "chart", "A line that scrolls as values arrive.", demoStreaming},
	{762, "ZoomChart", "chart", "A line with a brush to zoom.", demoZoomChart},
	{763, "Crosshair", "chart", "A crosshair with value readouts.", demoCrosshair},
	{764, "ToggleLegend", "chart", "A legend that hides series.", demoToggleLegend},
	{765, "Annotated", "chart", "Notes on points.", demoAnnotated},
	{766, "Threshold", "chart", "Points past a limit turn red.", demoThreshold},
	{767, "Population", "chart", "Back-to-back bars by group.", demoPopulation},
	{768, "Marimekko", "chart", "Stacked bars of variable width.", demoMarimekko},
	{769, "WeekdayBars", "chart", "Bars by weekday per week.", demoWeekdayBars},
	{770, "ChartCard", "chart", "Title, value, change and a chart.", demoChartCard},
}

func init() { register(chartEntries2...) }

func demoSpline(log func(string)) {
	chartBox(log, 560, func(shift func() int, at *ui.Signal[int]) ui.Element {
		return chart.Spline("Visits", chartMonths, chartTwo(shift), at, chart.SplineOptions{})
	})
}

func demoCombo(log func(string)) {
	chartBox(log, 560, func(shift func() int, at *ui.Signal[int]) ui.Element {
		sales, margin := chartRow("Sales", chartWeb, shift), chartRow("Margin %", []float64{22, 25, 21, 30, 33, 29}, shift)
		return chart.Combo("Sales and margin", chartMonths, sales, margin, at, chart.ComboOptions{})
	})
}

func demoRangeBand(log func(string)) {
	chartBox(log, 560, func(shift func() int, at *ui.Signal[int]) ui.Element {
		mid := turned(chartWeb, shift)
		off := func(by float64) func() []float64 {
			return func() []float64 {
				vs := mid()
				for i := range vs {
					vs[i] += by
				}
				return vs
			}
		}
		return chart.RangeBand("Forecast", chartMonths, mid, off(-3), off(4), at, chart.RangeBandOptions{})
	})
}

func demoErrorBars(log func(string)) {
	chartBox(log, 560, func(shift func() int, at *ui.Signal[int]) ui.Element {
		return chart.ErrorBars("Load time", chartMonths, turned(chartWeb, shift), []float64{2, 3, 1.5, 4, 2, 3}, at, chart.ErrorBarsOptions{})
	})
}

func demoDotPlot(log func(string)) {
	chartBox(log, 520, func(shift func() int, at *ui.Signal[int]) ui.Element {
		return chart.DotPlot("Users", chartShares, turned(chartUsers, shift), at, chart.DotPlotOptions{})
	})
}

func demoLollipop(log func(string)) {
	chartBox(log, 560, func(shift func() int, at *ui.Signal[int]) ui.Element {
		return chart.Lollipop("Signups", chartMonths, turned(chartApp, shift), at, chart.LollipopOptions{})
	})
}

func demoDumbbell(log func(string)) {
	chartBox(log, 520, func(shift func() int, at *ui.Signal[int]) ui.Element {
		before, after := chartRow("2025", chartUsers, shift), chartRow("2026", []float64{48, 26, 25, 12}, shift)
		return chart.Dumbbell("Users", chartShares, before, after, at, chart.DumbbellOptions{})
	})
}

func demoSlope(log func(string)) {
	chartBox(log, 480, func(shift func() int, at *ui.Signal[int]) ui.Element {
		before, after := chartRow("2025", chartUsers, shift), chartRow("2026", []float64{48, 33, 21, 12}, shift)
		return chart.Slope("Share by platform", chartShares, before, after, at, chart.SlopeOptions{})
	})
}

func demoBump(log func(string)) {
	chartBox(log, 560, func(shift func() int, at *ui.Signal[int]) ui.Element {
		two, third := chartTwo(shift), chartRow("Mac", []float64{14, 12, 20, 18, 22, 25}, shift)
		return chart.Bump("Rank by visits", chartMonths, func() []chart.Series { return append(two(), third()) }, at, chart.BumpOptions{})
	})
}

func demoStream(log func(string)) {
	chartBox(log, 560, func(shift func() int, at *ui.Signal[int]) ui.Element {
		two, third := chartTwo(shift), chartRow("Mac", []float64{4, 8, 6, 9, 7, 10}, shift)
		return chart.Stream("Listening", chartMonths, func() []chart.Series { return append(two(), third()) }, at, chart.StreamOptions{})
	})
}

func demoWaffle(log func(string)) {
	chartBox(log, 320, func(shift func() int, at *ui.Signal[int]) ui.Element {
		return chart.Waffle("Users", chartShares, turned(chartUsers, shift), at, chart.WaffleOptions{Size: 240})
	})
}

func demoPictogram(log func(string)) {
	chartBox(log, 520, func(shift func() int, at *ui.Signal[int]) ui.Element {
		return chart.Pictogram("Team size", chartShares, turned([]float64{8, 5, 3, 2}, shift), "user", at, chart.PictogramOptions{})
	})
}

func demoYearHeat(log func(string)) {
	chartBox(log, 600, func(shift func() int, at *ui.Signal[int]) ui.Element {
		counts := func() []float64 {
			out := make([]float64, 140)
			for i := range out {
				out[i] = float64((i*7 + shift()*13) % 11)
			}
			return out
		}
		start := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
		return chart.YearHeat("Commits", start, counts, at, chart.YearHeatOptions{})
	})
}

func demoGantt(log func(string)) {
	chartBox(log, 560, func(shift func() int, at *ui.Signal[int]) ui.Element {
		day := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)
		return chart.Gantt("Launch plan", func() []chart.Task {
			stretch := shift() % 3
			return []chart.Task{
				{Name: "Design", Start: day, End: day.AddDate(0, 0, 5)},
				{Name: "Build", Start: day.AddDate(0, 0, 4), End: day.AddDate(0, 0, 14+stretch)},
				{Name: "Test", Start: day.AddDate(0, 0, 12), End: day.AddDate(0, 0, 18+stretch)},
				{Name: "Ship", Start: day.AddDate(0, 0, 18+stretch), End: day.AddDate(0, 0, 20+stretch)},
			}
		}, at, chart.GanttOptions{})
	})
}

func demoNetworkGraph(log func(string)) {
	at, was := ui.NewSignal(-1), -1
	names := []string{"Ada", "Bo", "Cy", "Di", "Ed", "Flo"}
	edges := []chart.Edge{{From: 0, To: 1}, {From: 1, To: 2}, {From: 2, To: 0}, {From: 2, To: 3}, {From: 3, To: 4}, {From: 4, To: 5}}
	ui.Column().Style(s.Width(520)).Children(func() {
		chart.NetworkGraph("Friends", names, edges, at, chart.NetworkGraphOptions{}).OnChange(func() {
			if at.Peek() != was {
				was = at.Peek()
				log(fmt.Sprintf("chose %d", was))
			} else {
				log("moved a node")
			}
		})
	})
}
