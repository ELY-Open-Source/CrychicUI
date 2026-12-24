package chart

import (
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// DumbbellOptions tune a Dumbbell.
type DumbbellOptions = LineOptions

// Dumbbell joins two dots per category, the first on top.
func Dumbbell[L ui.ListValue[string]](label string, labels L, from, to func() Series, at *ui.Signal[int], o DumbbellOptions) ui.Element {
	def(&o.Format, "%g")
	f := func(v float64) string { return fmt.Sprintf(o.Format, v) }
	read := list[string](labels)
	return marked{comp: "Dumbbell", h: o.Height, dim: 0.35, legend: true,
		under: func(p *ui.Painter, r ui.Rect, b board, now scene) {
			posts(p, r, b.axes)
			for pair := range slices.Chunk(now.rows, 2) {
				x0, x1, y := mc.X(r, float32(pair[0][0])), mc.X(r, float32(pair[1][0])), mc.Y(r, float32(pair[0][1]))
				left, right := min(x0, x1), max(x0, x1)
				p.Line(left, y, left+(right-left)*now.g, y, 3, s.Palette.Border)
			}
		},
	}.show(label, at, func() board {
		labels := read()
		vals, names := table("Dumbbell", label, labels, []Series{one(from), one(to)})
		lo, hi := mc.Extent(append(slices.Clone(vals[0]), vals[1]...)...)
		if hi == lo {
			hi = lo + 1
		}
		b := board{n: len(labels), names: names}
		x, y := mc.NewLinear(lo, hi).Nice(4), upward(labels)
		b.left, b.bottom = y.Ticks(), x.Ticks(4)
		for i := range labels {
			tip := fmt.Sprintf("%s: %s %s, %s %s", labels[i], names[0], f(vals[0][i]), names[1], f(vals[1][i]))
			for k := range 2 {
				b.dot(fmt.Sprint(k, ".", i), tip, i, k, x.At(vals[k][i]), y.At(len(labels)-1-i), 3.5)
			}
		}
		return b
	})
}
