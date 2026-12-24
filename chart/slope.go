package chart

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// SlopeOptions tune a Slope.
type SlopeOptions = LineOptions

var slopeName = s.Of(s.Margin(0, 0, 0, 10))

// Slope joins each name's values across two columns.
func Slope[N ui.ListValue[string]](label string, names N, from, to func() Series, at *ui.Signal[int], o SlopeOptions) ui.Element {
	def(&o.Format, "%g")
	f := func(v float64) string { return fmt.Sprintf(o.Format, v) }
	read := list[string](names)
	return marked{comp: "Slope", h: o.Height, dim: 0.35, still: true,
		under: func(p *ui.Painter, r ui.Rect, b board, now scene) {
			grid(p, r, b.axes)
			posts(p, r, b.axes)
			for i, tag := range b.tags {
				ink := now.t.TextMuted
				if tag > 0 {
					ink = tone(now.t, tag)
				}
				a, z := now.rows[2*i], now.rows[2*i+1]
				var line ui.Path
				line.MoveTo(mc.X(r, float32(a[0])), mc.Y(r, float32(a[1]))).LineTo(mc.X(r, float32(z[0])), mc.Y(r, float32(z[1])))
				p.StrokePath(line.Trim(0, now.g), 2, now.faded(ink, i, 0.3))
			}
		},
		over: func(_ ui.Element, st stage[board]) {
			small := kit.Rem(0.75)
			each(func() int { return st.data.Get().n }, func(i int) {
				anchor(func() (float32, float32) {
					v := st.shown.row(2*i+1, 2)
					return float32(v[0]), float32(v[1])
				}, s.Start, s.Center, func() {
					kit.Muted(func() string { return nth(st.data.Get().notes, i) }).BaseStyle(slopeName).
						Style(s.NoWrap(true), s.FontSize(small), ui.LiveOpacity(st.g))
				})
			})
		},
	}.show(label, at, func() board {
		names := read()
		vals, cols := table("Slope", label, names, []Series{one(from), one(to)})
		lo, hi := mc.Extent(append(slices.Clone(vals[0]), vals[1]...)...)
		if hi == lo {
			hi = lo + 1
		}
		b := board{n: len(names), notes: names}
		y, xs := mc.NewLinear(lo, hi).Nice(4), [2]float32{0.15, 0.85}
		b.left, b.bottom = y.Ticks(4), []mc.Tick{{At: xs[0], Label: cols[0]}, {At: xs[1], Label: cols[1]}}
		for i, n := range names {
			tag := 0
			switch {
			case vals[1][i] > vals[0][i]:
				tag = rise
			case vals[1][i] < vals[0][i]:
				tag = fall
			}
			b.tags = append(b.tags, tag)
			tip := fmt.Sprintf("%s: %s %s, %s %s", n, cols[0], f(vals[0][i]), cols[1], f(vals[1][i]))
			for k := range 2 {
				b.dot(fmt.Sprint(k, ".", i), tip, i, 0, xs[k], y.At(vals[k][i]), 3)
			}
		}
		return b
	})
}
