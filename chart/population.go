package chart

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// PopulationOptions tune a Population.
type PopulationOptions = LineOptions

// Population sets two bars back to back per group.
func Population[G ui.ListValue[string]](label string, groups G, left, right func() Series, at *ui.Signal[int], o PopulationOptions) ui.Element {
	def(&o.Format, "%g")
	f := func(v float64) string { return fmt.Sprintf(o.Format, v) }
	read := list[string](groups)
	return marked{comp: "Population", h: o.Height, under: postsOnly, shape: flat, legend: true}.show(label, at, func() board {
		groups := read()
		vals, names := table("Population", label, groups, []Series{one(left), one(right)})
		top := 0.0
		for _, vs := range vals {
			for _, v := range vs {
				if v < 0 {
					panic(fmt.Sprintf("chart: Population %q values must not be negative", label))
				}
				top = max(top, v)
			}
		}
		b := board{n: len(groups), names: names}
		x, y := mc.NewLinear(-max(top, 1), max(top, 1)).Nice(4), upward(groups).Padding(0.15, 0.05)
		b.left, b.bottom = y.Ticks(), x.Ticks(4)
		for i := range b.bottom {
			b.bottom[i].Label = f(math.Abs(b.bottom[i].Value))
		}
		for i, gr := range groups {
			tip := fmt.Sprintf("%s: %s %s, %s %s", gr, names[0], f(vals[0][i]), names[1], f(vals[1][i]))
			band := y.Band(len(groups) - 1 - i)
			b.bar(fmt.Sprint("l.", i), tip, i, 0, x.Span(-vals[0][i], 0), band, x.At(0))
			b.bar(fmt.Sprint("r.", i), tip, i, 1, x.Span(0, vals[1][i]), band, x.At(0))
		}
		return b
	})
}
