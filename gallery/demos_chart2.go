package gallery

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/chart"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func demoGaugeChart(log func(string)) {
	v := ui.NewSignal(42)
	ui.Column().Style(s.Width(400), s.Gap(12)).Children(func() {
		chart.GaugeChart("CPU load", func() float64 { return float64(v.Get()) }, 0, 100, chart.GaugeChartOptions{Bands: []float64{60, 85}})
		button.Outline("Add load", func() {
			v.Set((v.Peek() + 17) % 100)
			log(fmt.Sprintf("load %d", v.Peek()))
		})
	})
}

func demoHistogram(log func(string)) {
	chartBox(log, 560, func(shift func() int, at *ui.Signal[int]) ui.Element {
		times := func() []float64 {
			var vs []float64
			for i := range 60 {
				vs = append(vs, float64((i*37+shift()*11)%50)+float64(i%7))
			}
			return vs
		}
		return chart.Histogram("Response times", times, at, chart.HistogramOptions{Bins: 8})
	})
}

func demoBoxPlot(log func(string)) {
	chartBox(log, 560, func(shift func() int, at *ui.Signal[int]) ui.Element {
		return chart.BoxPlot("Scores", chartGroups(shift), at, chart.BoxPlotOptions{})
	})
}

func demoViolin(log func(string)) {
	chartBox(log, 560, func(shift func() int, at *ui.Signal[int]) ui.Element {
		return chart.Violin("Scores", chartGroups(shift), at, chart.ViolinOptions{})
	})
}

// chartGroups are three samples that move with shift.
func chartGroups(shift func() int) func() []chart.Group {
	return func() []chart.Group {
		return []chart.Group{{Name: "A", Values: rotated(chartWeb, shift())}, {Name: "B", Values: chartApp},
			{Name: "C", Values: []float64{9, 12, 14, 15, 16, 22, float64(10 + shift()%5)}}}
	}
}

func demoCandles(log func(string)) {
	chartBox(log, 560, func(shift func() int, at *ui.Signal[int]) ui.Element {
		return chart.Candles("ACME", chartCandles(shift), at, chart.CandlesOptions{})
	})
}

func demoOHLC(log func(string)) {
	chartBox(log, 560, func(shift func() int, at *ui.Signal[int]) ui.Element {
		return chart.OHLC("ACME", chartCandles(shift), at, chart.OHLCOptions{})
	})
}

// chartCandles are six days of prices that move with shift.
func chartCandles(shift func() int) func() []chart.Candle {
	return func() []chart.Candle {
		var out []chart.Candle
		for i, m := range chartMonths {
			o, cl := rotated(chartWeb, shift())[i], chartWeb[(i+1)%6]
			out = append(out, chart.Candle{Label: m, Open: o, High: max(o, cl) + 3, Low: min(o, cl) - 2, Close: cl})
		}
		return out
	}
}

func demoHeatmap(log func(string)) {
	chartBox(log, 560, func(shift func() int, at *ui.Signal[int]) ui.Element {
		days := []string{"Mon", "Tue", "Wed"}
		visits := func() [][]float64 {
			var vs [][]float64
			for r := range days {
				vs = append(vs, rotated(chartWeb, shift()+r))
			}
			return vs
		}
		return chart.Heatmap("Visits by hour", days, chartMonths, visits, at, chart.HeatmapOptions{})
	})
}

func demoTreemap(log func(string)) {
	chartBox(log, 560, func(shift func() int, at *ui.Signal[int]) ui.Element {
		return chart.Treemap("Disk use", func() []chart.Node {
			return []chart.Node{
				{Name: "Photos", Children: []chart.Node{{Name: "2024", Value: 40 + float64(shift()%3)*10}, {Name: "2025", Value: 25}}},
				{Name: "Apps", Children: []chart.Node{{Name: "Games", Value: 20}, {Name: "Tools", Value: 8}}},
				{Name: "Music", Value: 15},
			}
		}, at, chart.TreemapOptions{})
	})
}

func demoSunburst(log func(string)) {
	chartBox(log, 400, func(shift func() int, at *ui.Signal[int]) ui.Element {
		return chart.Sunburst("Traffic", func() []chart.Node {
			return []chart.Node{
				{Name: "Search", Children: []chart.Node{{Name: "Google", Value: 30 + float64(shift()%3)*5}, {Name: "Bing", Value: 8}}},
				{Name: "Social", Children: []chart.Node{{Name: "X", Value: 12}, {Name: "Reddit", Value: 9}}},
				{Name: "Direct", Value: 20},
			}
		}, at, chart.SunburstOptions{})
	})
}

func demoFunnel(log func(string)) {
	chartBox(log, 480, func(shift func() int, at *ui.Signal[int]) ui.Element {
		visitors := func() []float64 { return []float64{1000, 420 + float64(shift()%3)*40, 180, 120} }
		return chart.Funnel("Checkout", []string{"Visit", "Cart", "Pay", "Done"}, visitors, at, chart.FunnelOptions{})
	})
}

func demoSankey(log func(string)) {
	chartBox(log, 560, func(shift func() int, at *ui.Signal[int]) ui.Element {
		flows := func() []chart.Flow {
			return []chart.Flow{{From: 0, To: 1, Value: 40}, {From: 0, To: 2, Value: 20 + float64(shift()%3)*5}, {From: 0, To: 3, Value: 25}, {From: 3, To: 4, Value: 10}}
		}
		return chart.Sankey("Budget", []string{"Salary", "Rent", "Food", "Savings", "Fun"}, flows, at, chart.SankeyOptions{})
	})
}

func demoRadar(log func(string)) {
	chartBox(log, 420, func(shift func() int, at *ui.Signal[int]) ui.Element {
		return chart.Radar("Skills", []string{"Speed", "Power", "Range", "Aim", "Guard"}, func() []chart.Series {
			return []chart.Series{{Name: "Ada", Values: rotated([]float64{8, 5, 7, 9, 4}, shift())}, {Name: "Alan", Values: []float64{5, 8, 6, 4, 7}}}
		}, at, chart.RadarOptions{})
	})
}

func demoWaterfall(log func(string)) {
	chartBox(log, 560, func(shift func() int, at *ui.Signal[int]) ui.Element {
		steps := func() []float64 { return []float64{40, 25 + float64(shift()%3)*5, -18, -7} }
		return chart.Waterfall("Cash", []string{"Start", "Sales", "Costs", "Tax"}, steps, at, chart.WaterfallOptions{})
	})
}

func demoBullet(log func(string)) {
	v := ui.NewSignal(230)
	ui.Column().Style(s.Width(520), s.Gap(12)).Children(func() {
		chart.Bullet("Revenue", func() float64 { return float64(v.Get()) }, 260, chart.BulletOptions{Bands: []float64{150, 225, 300}})
		button.Outline("Book a sale", func() {
			v.Set((v.Peek() + 20) % 300)
			log(fmt.Sprintf("revenue %d", v.Peek()))
		})
	})
}

func demoSparkline(log func(string)) {
	week := ui.NewSignal(0)
	ui.Row().Style(s.Gap(12)).Children(func() {
		chart.Sparkline("Visits this week", turned(chartWeb, week.Get), chart.SparklineOptions{})
		button.Outline("Next week", func() {
			week.Set(week.Peek() + 1)
			log(fmt.Sprintf("week %d", week.Peek()))
		})
	})
}

func demoSparkBars(log func(string)) {
	week := ui.NewSignal(0)
	ui.Row().Style(s.Gap(12)).Children(func() {
		chart.SparkBars("Orders this week", turned(chartApp, week.Get), chart.SparkBarsOptions{})
		button.Outline("Next week", func() {
			week.Set(week.Peek() + 1)
			log(fmt.Sprintf("week %d", week.Peek()))
		})
	})
}

func demoStepLine(log func(string)) {
	chartBox(log, 560, func(shift func() int, at *ui.Signal[int]) ui.Element {
		return chart.StepLine("Plan seats", chartMonths, chartTwo(shift), at, chart.StepLineOptions{})
	})
}
