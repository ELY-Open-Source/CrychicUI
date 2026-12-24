package chart

import (
	"fmt"
	"sort"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// BumpOptions tune a Bump.
type BumpOptions struct {
	// Height of the chart; zero gives the default.
	Height float32
	// Tip words a point: series, rank, label.
	Tip string
}

// Bump draws ranks over labels; at picks series.
func Bump[L ui.ListValue[string], S ui.ListValue[Series]](label string, labels L, series S, at *ui.Signal[int], o BumpOptions) ui.Element {
	def(&o.Tip, "%s: #%d in %s")
	names, rows := list[string](labels), list[Series](series)
	return marked{comp: "Bump", h: o.Height, dim: 0.35, legend: true, tight: true,
		under: func(p *ui.Painter, r ui.Rect, b board, now scene) {
			threads(p, r, b, now, mc.CurveMonotone, 3, 0.25)
		},
	}.show(label, at, func() board {
		labels := names()
		vals, names := table("Bump", label, labels, rows())
		n := len(vals)
		place := func(rank int) float32 {
			if n == 1 {
				return 0.5
			}
			return 1 - float32(float64(rank-1)/float64(n-1))*0.9 - 0.05
		}
		ranks := make([][]int, n)
		for k := range ranks {
			ranks[k] = make([]int, len(labels))
		}
		for i := range labels {
			order := make([]int, n)
			for k := range order {
				order[k] = k
			}
			sort.SliceStable(order, func(a, b int) bool { return vals[order[a]][i] > vals[order[b]][i] })
			for r, k := range order {
				ranks[k][i] = r + 1
			}
		}
		b := board{n: n, names: names}
		for r := 1; r <= n; r++ {
			b.left = append(b.left, mc.Tick{At: place(r), Label: fmt.Sprintf("#%d", r)})
		}
		x := mc.NewBand(labels...)
		b.bottom = x.Ticks()
		for k := range ranks {
			for i, r := range ranks[k] {
				b.dot(fmt.Sprint(k, ".", i), fmt.Sprintf(o.Tip, names[k], r, labels[i]), k, k, x.At(i), place(r), 3)
			}
		}
		return b
	})
}

// threads draws a line through each series' dots.
func threads(p *ui.Painter, r ui.Rect, b board, now scene, curve mc.Curve, width, dim float32) {
	m := len(now.rows) / len(b.names)
	for k := range b.names {
		var xs, ys []float32
		for _, v := range now.rows[k*m : (k+1)*m] {
			xs, ys = append(xs, float32(v[0])), append(ys, float32(v[1]))
		}
		var ink s.Color = now.faded(tone(now.t, k), k, dim)
		p.StrokePath(mc.Line(r, xs, ys, curve).Trim(0, now.g), width, ink)
	}
}
