package chart

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// StackedBarsOptions tune a StackedBars.
type StackedBarsOptions = LineOptions

// StackedBars piles each series' bar per label.
func StackedBars[L ui.ListValue[string], S ui.ListValue[Series]](label string, labels L, series S, at *ui.Signal[int], o StackedBarsOptions) ui.Element {
	def(&o.Format, "%g")
	names, rows := list[string](labels), list[Series](series)
	return marked{comp: "StackedBars", h: o.Height, lines: grid, legend: true}.show(label, at, func() board {
		labels := names()
		vals, names := table("StackedBars", label, labels, rows())
		segs := mc.Stack(vals, mc.StackStandard)
		var ends []float64
		for _, ss := range segs {
			for _, sg := range ss {
				ends = append(ends, sg.Lo, sg.Hi)
			}
		}
		b := board{n: len(labels), names: names}
		x := mc.NewBand(labels...).Padding(0.3, 0.15)
		y := mc.NewLinear(extent(ends...)).Nice(4)
		b.left, b.bottom = y.Ticks(4), x.Ticks()
		for i := range labels {
			for k, ss := range segs {
				tip := fmt.Sprintf("%s, %s: "+o.Format, labels[i], names[k], vals[k][i])
				b.bar(fmt.Sprint(i, "/", k), tip, i, k, x.Band(i), y.Span(ss[i].Lo, ss[i].Hi), y.At(0))
			}
		}
		return b
	})
}
