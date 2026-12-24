package chart

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// LollipopOptions tune a Lollipop.
type LollipopOptions = LineOptions

// Lollipop draws a stem up to a dot per label.
func Lollipop[L ui.ListValue[string], V ui.ListValue[float64]](label string, labels L, vs V, at *ui.Signal[int], o LollipopOptions) ui.Element {
	def(&o.Format, "%g")
	names, nums := list[string](labels), list[float64](vs)
	// A row is x, value, size and base.
	tip := func(v []float64, g float32) (x, y float32) { return float32(v[0]), lerp(v[3], v[1], g) }
	return marked{comp: "Lollipop", h: o.Height, dim: 0.35, still: true, place: tip,
		under: func(p *ui.Painter, r ui.Rect, b board, now scene) {
			grid(p, r, b.axes)
			for _, v := range now.rows {
				x, y := tip(v, now.g)
				p.Line(mc.X(r, x), mc.Y(r, float32(v[3])), mc.X(r, x), mc.Y(r, y), 2, tone(now.t, 0).Alpha(0.5))
			}
		},
	}.show(label, at, func() board {
		labels, vs := names(), nums()
		values("Lollipop", label, labels, vs)
		b := board{n: len(labels)}
		x, y := mc.NewBand(labels...), mc.NewLinear(extent(vs...)).Nice(4)
		b.left, b.bottom = y.Ticks(4), x.Ticks()
		for i, v := range vs {
			b.dot(fmt.Sprint(i), labels[i]+": "+fmt.Sprintf(o.Format, v), i, 0, x.At(i), y.At(v), 3.5, float64(y.At(0)))
		}
		return b
	})
}
