package chart

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// HeatmapOptions tune a Heatmap.
type HeatmapOptions = LineOptions

// Heatmap shades cells by value; at counts row-major.
func Heatmap[R, C ui.ListValue[string], V ui.ListValue[[]float64]](label string, rows R, cols C, vs V, at *ui.Signal[int], o HeatmapOptions) ui.Element {
	def(&o.Format, "%g")
	rowNames, colNames, nums := list[string](rows), list[string](cols), list[[]float64](vs)
	return marked{comp: "Heatmap", h: o.Height,
		shape: func(v []float64, _ float32) (x, y mc.Span) { return flat(v, 1) },
		ink: func(t *ui.Theme, _ spot, v []float64, g float32) s.Color {
			return t.Accent.Alpha(float32(v[5]) * g)
		},
	}.show(label, at, func() board {
		rows, cols, vs := rowNames(), colNames(), nums()
		named("Heatmap", label, rows)
		named("Heatmap", label, cols)
		if len(vs) != len(rows) {
			panic(fmt.Sprintf("chart: Heatmap %q needs a value row per row", label))
		}
		var all []float64
		for _, r := range vs {
			if len(r) != len(cols) {
				panic(fmt.Sprintf("chart: Heatmap %q rows need a value per column", label))
			}
			all = append(all, r...)
		}
		finite("Heatmap", label, all...)
		lo, hi := mc.Extent(all...)
		b := board{n: len(all)}
		x, y := mc.NewBand(cols...).Padding(0.06, 0), upward(rows).Padding(0.06, 0)
		b.left, b.bottom = y.Ticks(), x.Ticks()
		for i, v := range all {
			r, col, k := i/len(cols), i%len(cols), 0.5
			if hi > lo {
				k = (v - lo) / (hi - lo)
			}
			tip := fmt.Sprintf("%s, %s: "+o.Format, rows[r], cols[col], v)
			b.bar(fmt.Sprint(i), tip, i, 0, x.Band(col), y.Band(len(rows)-1-r), 0, 0.08+0.85*k)
		}
		return b
	})
}
