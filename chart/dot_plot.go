package chart

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// DotPlotOptions tune a DotPlot.
type DotPlotOptions = LineOptions

// DotPlot sets a dot per category, first on top.
func DotPlot[L ui.ListValue[string], V ui.ListValue[float64]](label string, labels L, vs V, at *ui.Signal[int], o DotPlotOptions) ui.Element {
	def(&o.Format, "%g")
	names, nums := list[string](labels), list[float64](vs)
	return marked{comp: "DotPlot", h: o.Height, dim: 0.35, still: true,
		place: func(v []float64, g float32) (x, y float32) { return lerp(0, v[0], g), float32(v[1]) },
		under: func(p *ui.Painter, r ui.Rect, b board, _ scene) {
			posts(p, r, b.axes)
			for _, tick := range b.left {
				y := mc.Y(r, tick.At)
				p.Line(r.X, y, r.X+r.W, y, 1, s.Palette.Border.Alpha(0.6))
			}
		},
	}.show(label, at, func() board {
		labels, vs := names(), nums()
		values("DotPlot", label, labels, vs)
		lo, hi := mc.Extent(vs...)
		if hi == lo {
			hi = lo + 1
		}
		b := board{n: len(labels)}
		x, y := mc.NewLinear(lo, hi).Nice(4), upward(labels)
		b.left, b.bottom = y.Ticks(), x.Ticks(4)
		for i, v := range vs {
			b.dot(fmt.Sprint(i), labels[i]+": "+fmt.Sprintf(o.Format, v), i, 0, x.At(v), y.At(len(vs)-1-i), 3.5)
		}
		return b
	})
}
