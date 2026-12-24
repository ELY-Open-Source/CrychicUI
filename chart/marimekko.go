package chart

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// MarimekkoOptions tune a Marimekko.
type MarimekkoOptions = LineOptions

// Marimekko stacks shares in columns as wide as their totals.
func Marimekko[C ui.ListValue[string], S ui.ListValue[Series]](label string, cols C, series S, at *ui.Signal[int], o MarimekkoOptions) ui.Element {
	def(&o.Format, "%g")
	colNames, rows := list[string](cols), list[Series](series)
	return marked{comp: "Marimekko", h: o.Height, legend: true}.show(label, at, func() board {
		cols := colNames()
		vals, names := table("Marimekko", label, cols, rows())
		totals := make([]float64, len(cols))
		sum := 0.0
		for _, vs := range vals {
			for i, v := range vs {
				if v < 0 {
					panic(fmt.Sprintf("chart: Marimekko %q values must not be negative", label))
				}
				totals[i] += v
				sum += v
			}
		}
		for _, tot := range totals {
			if tot == 0 {
				panic(fmt.Sprintf("chart: Marimekko %q columns need a value above zero", label))
			}
		}
		b := board{n: len(cols), names: names}
		y := mc.NewLinear(0, 100)
		b.left = y.Ticks(4)
		for i := range b.left {
			b.left[i].Label += "%"
		}
		const gap = 0.006
		from := float32(0)
		for i, tot := range totals {
			w := float32(tot / sum)
			pad := min(gap, w/4)
			span := mc.Span{Lo: from + pad, Hi: from + w - pad}
			b.bottom = append(b.bottom, mc.Tick{At: from + w/2, Label: cols[i]})
			from += w
			base := 0.0
			for k, vs := range vals {
				share := 100 * vs[i] / tot
				tip := fmt.Sprintf("%s, %s: "+o.Format+" (%.0f%%)", cols[i], names[k], vs[i], share)
				b.bar(fmt.Sprint(i, ".", k), tip, i, k, span, y.Span(base, base+share), 0)
				base += share
			}
		}
		return b
	})
}
