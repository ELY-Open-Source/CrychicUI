package gallery

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/chart"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func demoTreeDiagram(log func(string)) {
	chartBox(log, 560, func(shift func() int, at *ui.Signal[int]) ui.Element {
		return chart.TreeDiagram("Org", func() []chart.Node {
			team := []chart.Node{{Name: "Design"}, {Name: "Research"}}
			if shift()%2 == 1 {
				team = append(team, chart.Node{Name: "Brand"})
			}
			return []chart.Node{{Name: "CEO", Children: []chart.Node{
				{Name: "Product", Children: team},
				{Name: "Eng", Children: []chart.Node{{Name: "Web"}, {Name: "App"}}},
			}}}
		}, at, chart.TreeDiagramOptions{})
	})
}

func demoDendrogram(log func(string)) {
	chartBox(log, 520, func(shift func() int, at *ui.Signal[int]) ui.Element {
		joins := func() []chart.Join {
			lift := float64(shift() % 3)
			return []chart.Join{{A: 0, B: 1, Height: 2 + lift}, {A: 2, B: 3, Height: 1.5}, {A: 6, B: 4, Height: 3}, {A: 5, B: 7, Height: 6}}
		}
		return chart.Dendrogram("Species", []string{"Cat", "Lion", "Wolf", "Dog", "Fox"}, joins, at, chart.DendrogramOptions{})
	})
}

func demoParallel(log func(string)) {
	chartBox(log, 560, func(shift func() int, at *ui.Signal[int]) ui.Element {
		axes := []string{"Price", "Speed", "Range", "Seats"}
		return chart.Parallel("Cars", axes, func() []chart.Series {
			return []chart.Series{
				{Name: "Swift", Values: rotated([]float64{20, 210, 300, 4}, shift())},
				{Name: "Atlas", Values: rotated([]float64{45, 150, 520, 2}, shift())},
				{Name: "Pico", Values: rotated([]float64{14, 180, 400, 5}, shift())},
			}
		}, at, chart.ParallelOptions{})
	})
}

func demoVenn(log func(string)) {
	chartBox(log, 320, func(shift func() int, at *ui.Signal[int]) ui.Element {
		counts := func() []float64 { return []float64{40, 32, 25, 12, 9, 7, float64(3 + shift()%4)} }
		return chart.Venn("Readers", []string{"News", "Sport", "Tech"}, counts, at, chart.VennOptions{Size: 260})
	})
}

func demoChartRings(log func(string)) {
	chartBox(log, 320, func(shift func() int, at *ui.Signal[int]) ui.Element {
		return chart.Rings("Goals", []string{"Move", "Exercise", "Stand"}, turned([]float64{0.82, 0.55, 0.9}, shift), at, chart.RingsOptions{Size: 220})
	})
}

func demoStreaming(log func(string)) {
	n := ui.NewSignal(12)
	readings := func() []float64 {
		vs := make([]float64, n.Get())
		for i := range vs {
			vs[i] = float64(40 + (i*37)%25)
		}
		return vs
	}
	ui.Column().Style(s.Width(520), s.Gap(12)).Children(func() {
		chart.Streaming("CPU %", readings, chart.StreamingOptions{Window: 12})
		button.Outline("Add a reading", func() {
			n.Set(n.Peek() + 1)
			log(fmt.Sprintf("readings %d", n.Peek()))
		})
	})
}

func demoZoomChart(log func(string)) {
	from, to := ui.NewSignal(1), ui.NewSignal(4)
	series := chartTwo(func() int { return 0 })
	ui.Column().Style(s.Width(560)).Children(func() {
		chart.ZoomChart("Visits", chartMonths, series, from, to, chart.ZoomChartOptions{}).OnChange(func() {
			log(fmt.Sprintf("zoomed %s–%s", chartMonths[from.Peek()], chartMonths[to.Peek()]))
		})
	})
}

func demoCrosshair(log func(string)) {
	chartBox(log, 560, func(shift func() int, at *ui.Signal[int]) ui.Element {
		return chart.Crosshair("Visits", chartMonths, chartTwo(shift), at, chart.CrosshairOptions{})
	})
}

func demoToggleLegend(log func(string)) {
	at, was := ui.NewSignal(-1), -1
	hidden := ui.NewSignalFunc([]bool{false, false}, nil)
	series := chartTwo(func() int { return 0 })
	ui.Column().Style(s.Width(560)).Children(func() {
		chart.ToggleLegend("Visits", chartMonths, series, hidden, at, chart.ToggleLegendOptions{}).OnChange(func() {
			if at.Peek() != was {
				was = at.Peek()
				log(fmt.Sprintf("chose %d", was))
			} else {
				log(fmt.Sprintf("hidden %v", hidden.Peek()))
			}
		})
	})
}

func demoAnnotated(log func(string)) {
	chartBox(log, 560, func(shift func() int, at *ui.Signal[int]) ui.Element {
		notes := []chart.Note{{At: 2, Text: "Launch"}, {At: 4, Series: 1, Text: "Promo"}}
		return chart.Annotated("Visits", chartMonths, chartTwo(shift), notes, at, chart.AnnotatedOptions{})
	})
}

func demoThreshold(log func(string)) {
	chartBox(log, 560, func(shift func() int, at *ui.Signal[int]) ui.Element {
		return chart.Threshold("Latency ms", chartMonths, turned(chartWeb, shift), 25, at, chart.ThresholdOptions{})
	})
}

func demoPopulation(log func(string)) {
	chartBox(log, 520, func(shift func() int, at *ui.Signal[int]) ui.Element {
		ages := []string{"0–19", "20–39", "40–59", "60+"}
		men, women := chartRow("Men", []float64{21, 28, 26, 18}, shift), chartRow("Women", []float64{20, 27, 27, 22}, shift)
		return chart.Population("Age", ages, men, women, at, chart.PopulationOptions{})
	})
}

func demoMarimekko(log func(string)) {
	chartBox(log, 560, func(shift func() int, at *ui.Signal[int]) ui.Element {
		regions := []string{"North", "South", "East"}
		return chart.Marimekko("Market", regions, func() []chart.Series {
			return []chart.Series{
				{Name: "Ours", Values: rotated([]float64{30, 12, 20}, shift())},
				{Name: "Theirs", Values: rotated([]float64{50, 18, 15}, shift())},
			}
		}, at, chart.MarimekkoOptions{})
	})
}

func demoWeekdayBars(log func(string)) {
	chartBox(log, 560, func(shift func() int, at *ui.Signal[int]) ui.Element {
		return chart.WeekdayBars("Orders", func() []chart.Series {
			return []chart.Series{
				{Name: "Last week", Values: rotated([]float64{12, 15, 14, 18, 22, 9, 7}, shift())},
				{Name: "This week", Values: rotated([]float64{14, 17, 13, 21, 25, 11, 8}, shift())},
			}
		}, at, chart.WeekdayBarsOptions{})
	})
}

func demoChartCard(log func(string)) {
	day := ui.NewSignal(0)
	visits := turned(chartWeb, day.Get)
	value := func() string {
		vs := visits()
		return fmt.Sprintf("%.0fk", vs[len(vs)-1])
	}
	delta := func() float64 {
		vs := visits()
		return 100 * (vs[len(vs)-1] - vs[len(vs)-2]) / vs[len(vs)-2]
	}
	ui.Column().Style(s.Width(360), s.Gap(12)).Children(func() {
		chart.ChartCard("Visits", value, delta, chart.ChartCardOptions{}, func() {
			chart.Sparkline("Visits trend", visits, chart.SparklineOptions{Width: 300})
		})
		button.Outline("Next day", func() {
			day.Set(day.Peek() + 1)
			log(fmt.Sprintf("day %d", day.Peek()))
		})
	})
}
