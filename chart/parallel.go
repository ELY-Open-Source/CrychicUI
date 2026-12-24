package chart

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// ParallelOptions tune a Parallel.
type ParallelOptions = LineOptions

// Parallel draws rows across their own scaled axes.
func Parallel[A ui.ListValue[string], R ui.ListValue[Series]](label string, axes A, rows R, at *ui.Signal[int], o ParallelOptions) ui.Element {
	def(&o.Format, "%g")
	f := func(v float64) string { return fmt.Sprintf(o.Format, v) }
	names, series := list[string](axes), list[Series](rows)
	return marked{comp: "Parallel", h: o.Height, dim: 0.35, legend: true,
		under: func(p *ui.Painter, r ui.Rect, b board, now scene) {
			posts(p, r, b.axes)
			threads(p, r, b, now, mc.CurveLinear, 2, 0.2)
		},
		// Each axis tells its top value.
		over: func(_ ui.Element, st stage[board]) {
			small := kit.Rem(0.65)
			each(func() int { return len(st.data.Get().notes) }, func(a int) {
				anchor(func() (float32, float32) { return nth(st.data.Get().bottom, a).At, 1 }, s.Center, s.Start, func() {
					kit.Muted(func() string { return nth(st.data.Get().notes, a) }).Style(s.NoWrap(true), s.FontSize(small))
				})
			})
		},
	}.show(label, at, func() board {
		axes := names()
		vals, names := table("Parallel", label, axes, series())
		scales := make([]mc.Linear, len(axes))
		b := board{n: len(vals), names: names}
		for a := range axes {
			col := make([]float64, len(vals))
			for k := range vals {
				col[k] = vals[k][a]
			}
			lo, hi := mc.Extent(col...)
			if hi == lo {
				lo, hi = lo-1, hi+1
			}
			scales[a] = mc.NewLinear(lo, hi)
			b.notes = append(b.notes, f(hi))
		}
		x := mc.NewBand(axes...)
		b.bottom = x.Ticks()
		for k, vs := range vals {
			for a, v := range vs {
				// Inset keeps ends clear of the axis labels.
				y := 0.08 + 0.84*scales[a].At(v)
				b.dot(fmt.Sprint(k, ".", a), fmt.Sprintf("%s, %s: %s", names[k], axes[a], f(v)), k, k, x.At(a), y, 2.5)
			}
		}
		return b
	})
}
