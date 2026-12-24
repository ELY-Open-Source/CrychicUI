package chart

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// Group is a named sample of values.
type Group struct {
	Name   string
	Values []float64
}

// BoxPlotOptions tune a BoxPlot.
type BoxPlotOptions struct {
	// Height of the chart; zero gives the default.
	Height float32
	// Format prints a value; "%g" when empty.
	Format string
	// Tip words a group: name, median, lower, upper quartile.
	Tip string
}

// BoxPlot draws quartile boxes and whiskers per group.
func BoxPlot[G ui.ListValue[Group]](label string, groups G, at *ui.Signal[int], o BoxPlotOptions) ui.Element {
	def(&o.Format, "%g")
	def(&o.Tip, "%s: median %s, %s–%s")
	f := func(v float64) string { return fmt.Sprintf(o.Format, v) }
	read := list[Group](groups)
	return marked{comp: "BoxPlot", h: o.Height,
		// A row is x, the inner quartiles, median and ends.
		under: func(p *ui.Painter, r ui.Rect, b board, now scene) {
			grid(p, r, b.axes)
			for _, v := range now.rows {
				mid, w := mc.X(r, float32(v[0]+v[1])/2), float32(v[1]-v[0])*r.W/4
				for _, end := range v[5:] {
					y := mc.Y(r, lerp(v[4], end, now.g))
					p.Line(mid, mc.Y(r, float32(v[4])), mid, y, 1, s.Palette.TextMuted)
					p.Line(mid-w, y, mid+w, y, 1, s.Palette.TextMuted)
				}
			}
		},
		dress: func(b ui.Element, row func() []float64) {
			b.DrawOver(func(p *ui.Painter, r ui.Rect) {
				v := ui.Untrack(row)
				m := r.Y + r.H*float32((v[3]-v[4])/max(v[3]-v[2], 1e-9))
				p.Line(r.X, m, r.X+r.W, m, 2, s.Palette.Background)
			})
			ui.Effect(func() {
				row()
				b.Repaint()
			})
		},
	}.show(label, at, func() board {
		groups := read()
		names, all := sample("BoxPlot", label, groups)
		b := board{n: len(groups)}
		x, y := mc.NewBand(names...).Padding(0.45, 0.2), mc.NewLinear(mc.Extent(all...)).Nice(4)
		b.left, b.bottom = y.Ticks(4), x.Ticks()
		for i, g := range groups {
			q := quartiles(g.Values)
			b.bar(fmt.Sprint(i), fmt.Sprintf(o.Tip, names[i], f(q[2]), f(q[1]), f(q[3])), i, i, x.Band(i),
				y.Span(q[1], q[3]), y.At(q[2]), float64(y.At(q[0])), float64(y.At(q[4])))
		}
		return b
	})
}

// sample checks groups and returns names and every value.
func sample(comp, label string, groups []Group) (names []string, all []float64) {
	for _, g := range groups {
		if len(g.Values) == 0 {
			panic(fmt.Sprintf("chart: %s %q groups need values", comp, label))
		}
		finite(comp, label, g.Values...)
		names, all = append(names, g.Name), append(all, g.Values...)
	}
	named(comp, label, names)
	return names, all
}
