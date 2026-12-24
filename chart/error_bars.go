package chart

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// ErrorBarsOptions tune an ErrorBars.
type ErrorBarsOptions struct {
	// Height of the chart; zero gives the default.
	Height float32
	// Format prints a value; "%g" when empty.
	Format string
	// Tip words a point: label, value, error.
	Tip string
}

// ErrorBars draws points with whiskers of plus or minus errs.
func ErrorBars[L ui.ListValue[string], V, E ui.ListValue[float64]](label string, labels L, vs V, errs E, at *ui.Signal[int], o ErrorBarsOptions) ui.Element {
	def(&o.Format, "%g")
	def(&o.Tip, "%s: %s ± %s")
	names, nums, offs := list[string](labels), list[float64](vs), list[float64](errs)
	return marked{comp: "ErrorBars", h: o.Height, dim: 0.35,
		// A row: x, y, size, both ends, half width.
		under: func(p *ui.Painter, r ui.Rect, b board, now scene) {
			grid(p, r, b.axes)
			for _, v := range now.rows {
				mid, w := mc.X(r, float32(v[0])), float32(v[5])*r.W
				top, bot := mc.Y(r, lerp(v[1], v[3], now.g)), mc.Y(r, lerp(v[1], v[4], now.g))
				p.Line(mid, top, mid, bot, 1, s.Palette.TextMuted)
				p.Line(mid-w, top, mid+w, top, 1, s.Palette.TextMuted)
				p.Line(mid-w, bot, mid+w, bot, 1, s.Palette.TextMuted)
			}
		},
	}.show(label, at, func() board {
		labels, vs, errs := names(), nums(), offs()
		values("ErrorBars", label, labels, vs)
		if len(errs) != len(labels) {
			panic(fmt.Sprintf("chart: ErrorBars %q needs an error per label", label))
		}
		finite("ErrorBars", label, errs...)
		ends := make([]float64, 0, 2*len(vs))
		for i, e := range errs {
			if e < 0 {
				panic(fmt.Sprintf("chart: ErrorBars %q errors must not be negative", label))
			}
			ends = append(ends, vs[i]-e, vs[i]+e)
		}
		lo, hi := mc.Extent(ends...)
		if hi == lo {
			hi = lo + 1
		}
		b := board{n: len(labels)}
		x, y := mc.NewBand(labels...).Padding(0.3, 0.15), mc.NewLinear(lo, hi).Nice(4)
		b.left, b.bottom = y.Ticks(4), x.Ticks()
		for i, v := range vs {
			tip := fmt.Sprintf(o.Tip, labels[i], fmt.Sprintf(o.Format, v), fmt.Sprintf(o.Format, errs[i]))
			b.dot(fmt.Sprint(i), tip, i, 0, x.At(i), y.At(v), 3, float64(y.At(v+errs[i])), float64(y.At(v-errs[i])), float64(x.Width()/4))
		}
		return b
	})
}
