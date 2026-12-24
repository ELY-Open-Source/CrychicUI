package chart

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// HBarsOptions tune an HBars.
type HBarsOptions = LineOptions

// HBars draws horizontal bars, the first on top.
func HBars[L ui.ListValue[string], V ui.ListValue[float64]](label string, labels L, vs V, at *ui.Signal[int], o HBarsOptions) ui.Element {
	def(&o.Format, "%g")
	names, nums := list[string](labels), list[float64](vs)
	return marked{comp: "HBars", h: o.Height, under: postsOnly, shape: flat}.show(label, at, func() board {
		labels, vs := names(), nums()
		values("HBars", label, labels, vs)
		b := board{n: len(labels)}
		y := upward(labels).Padding(0.3, 0.15)
		x := mc.NewLinear(extent(vs...)).Nice(4)
		b.left, b.bottom = y.Ticks(), x.Ticks(4)
		for i, v := range vs {
			b.bar(fmt.Sprint(i), labels[i]+": "+fmt.Sprintf(o.Format, v), i, 0, x.Span(0, v), y.Band(len(vs)-1-i), x.At(0))
		}
		return b
	})
}

// postsOnly draws just the upright tick lines, clipped.
func postsOnly(p *ui.Painter, r ui.Rect, b board, _ scene) { posts(p, r, b.axes) }
