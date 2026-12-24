package chart

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// BarsOptions tune a bar chart.
type BarsOptions = LineOptions

// Bars draws a vertical bar per label.
func Bars[L ui.ListValue[string], V ui.ListValue[float64]](label string, labels L, vs V, at *ui.Signal[int], o BarsOptions) ui.Element {
	def(&o.Format, "%g")
	names, nums := list[string](labels), list[float64](vs)
	return marked{comp: "Bars", h: o.Height, lines: grid}.show(label, at, func() board {
		labels, vs := names(), nums()
		values("Bars", label, labels, vs)
		b := board{n: len(labels)}
		x := mc.NewBand(labels...).Padding(0.3, 0.15)
		y := mc.NewLinear(extent(vs...)).Nice(4)
		b.left, b.bottom = y.Ticks(4), x.Ticks()
		for i, v := range vs {
			b.bar(fmt.Sprint(i), labels[i]+": "+fmt.Sprintf(o.Format, v), i, 0, x.Band(i), y.Span(0, v), y.At(0))
		}
		return b
	})
}

// upward is a band of labels, the first on top.
func upward(labels []string) mc.Band {
	up := slices.Clone(labels)
	slices.Reverse(up)
	return mc.NewBand(up...)
}
