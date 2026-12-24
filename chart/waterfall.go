package chart

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// WaterfallOptions tune a Waterfall.
type WaterfallOptions struct {
	Height float32
	// Format prints a value; Total names the last bar.
	Format, Total string
}

// Tones of a rise and a fall.
const rise, fall = 1, 3

// Waterfall steps up and down to a total.
func Waterfall[L ui.ListValue[string], V ui.ListValue[float64]](label string, labels L, deltas V, at *ui.Signal[int], o WaterfallOptions) ui.Element {
	def(&o.Total, "Total")
	def(&o.Format, "%+g")
	names, nums := list[string](labels), list[float64](deltas)
	return marked{comp: "Waterfall", h: o.Height, lines: grid}.show(label, at, func() board {
		labels, deltas := names(), nums()
		values("Waterfall", label, labels, deltas)
		all := append(append([]string(nil), labels...), o.Total)
		named("Waterfall", label, all)
		ends := []float64{0}
		run := 0.0
		for _, d := range deltas {
			run += d
			ends = append(ends, run)
		}
		b := board{n: len(all)}
		x := mc.NewBand(all...).Padding(0.3, 0.15)
		y := mc.NewLinear(extent(ends...)).Nice(4)
		b.left, b.bottom = y.Ticks(4), x.Ticks()
		for i, d := range deltas {
			tint := rise
			if d < 0 {
				tint = fall
			}
			b.bar(fmt.Sprint(i), labels[i]+": "+fmt.Sprintf(o.Format, d), i, tint, x.Band(i), y.Span(ends[i], ends[i+1]), y.At(ends[i]))
		}
		n := len(deltas)
		b.bar("total", fmt.Sprintf("%s: "+o.Format, o.Total, run), n, 0, x.Band(n), y.Span(0, run), y.At(0))
		return b
	})
}
