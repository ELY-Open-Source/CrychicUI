package chart

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// GroupedBarsOptions tune a GroupedBars.
type GroupedBarsOptions = LineOptions

// GroupedBars sets each series' bars side by side per label.
func GroupedBars[L ui.ListValue[string], S ui.ListValue[Series]](label string, labels L, series S, at *ui.Signal[int], o GroupedBarsOptions) ui.Element {
	return grouped("GroupedBars", label, list[string](labels), list[Series](series), at, o)
}

// grouped sets each series' bars side by side per label.
func grouped(comp, label string, names func() []string, series func() []Series, at *ui.Signal[int], o LineOptions) ui.Element {
	def(&o.Format, "%g")
	return marked{comp: comp, h: o.Height, lines: grid, legend: true}.show(label, at, func() board {
		labels := names()
		vals, names := table(comp, label, labels, series())
		var all []float64
		for _, vs := range vals {
			all = append(all, vs...)
		}
		b := board{n: len(labels), names: names}
		x := mc.NewBand(labels...).Padding(0.25, 0.1)
		y := mc.NewLinear(extent(all...)).Nice(4)
		b.left, b.bottom = y.Ticks(4), x.Ticks()
		for i := range labels {
			band := x.Band(i)
			w := (band.Hi - band.Lo) / float32(len(vals))
			for k, vs := range vals {
				span := mc.Span{Lo: band.Lo + w*float32(k), Hi: band.Lo + w*float32(k+1)}
				tip := fmt.Sprintf("%s, %s: "+o.Format, labels[i], names[k], vs[i])
				b.bar(fmt.Sprint(i, "/", k), tip, i, k, span, y.Span(0, vs[i]), y.At(0))
			}
		}
		return b
	})
}
