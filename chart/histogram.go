package chart

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// HistogramOptions tune a Histogram.
type HistogramOptions struct {
	// Bins is the bar count; zero gives 10.
	Bins   int
	Height float32
	// Format prints a bin edge; "%g" when empty.
	Format string
}

// Histogram counts values into even bins.
func Histogram[V ui.ListValue[float64]](label string, vs V, at *ui.Signal[int], o HistogramOptions) ui.Element {
	def(&o.Format, "%g")
	nums := list[float64](vs)
	return marked{comp: "Histogram", h: o.Height, lines: grid}.show(label, at, func() board {
		vs, bins := nums(), o.Bins
		if label == "" || len(vs) == 0 || bins < 0 {
			panic(fmt.Sprintf("chart: Histogram %q needs values and bins", label))
		}
		finite("Histogram", label, vs...)
		if bins == 0 {
			bins = 10
		}
		lo, hi := mc.Extent(vs...)
		if hi == lo {
			hi = lo + 1
		}
		step := (hi - lo) / float64(bins)
		counts := make([]float64, bins)
		for _, v := range vs {
			counts[min(int((v-lo)/step), bins-1)]++
		}
		b := board{n: bins}
		x := mc.NewLinear(lo, hi)
		y := mc.NewLinear(extent(counts...)).Nice(4)
		b.left, b.bottom = y.Ticks(4), x.Ticks(5)
		for i, n := range counts {
			from, to := lo+step*float64(i), lo+step*float64(i+1)
			span := x.Span(from, to)
			span.Lo, span.Hi = span.Lo+0.002, span.Hi-0.002
			b.bar(fmt.Sprint(i), fmt.Sprintf(o.Format+"–"+o.Format+": %d", from, to, int(n)), i, 0, span, y.Span(0, n), y.At(0))
		}
		return b
	})
}
