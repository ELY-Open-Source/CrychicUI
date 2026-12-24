package chart

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// ComboOptions tune a Combo.
type ComboOptions struct {
	// Height of the chart; zero gives the default.
	Height float32
	// Format prints bars, Line the line; "%g" default.
	Format, Line string
}

// Combo draws bars left, a line right.
func Combo[L ui.ListValue[string]](label string, labels L, bars, line func() Series, at *ui.Signal[int], o ComboOptions) ui.Element {
	def(&o.Format, "%g")
	def(&o.Line, "%g")
	names := list[string](labels)
	return marked{comp: "Combo", h: o.Height, lines: grid, dim: 0.35, legend: true, over: overline}.show(label, at, func() board {
		labels, bars, line := names(), one(bars), one(line)
		values("Combo", label, labels, bars.Values)
		values("Combo", label, labels, line.Values)
		b := board{n: len(labels), names: []string{bars.Name, line.Name}}
		named("Combo", label, b.names)
		x := mc.NewBand(labels...).Padding(0.3, 0.15)
		yb, yl := mc.NewLinear(extent(bars.Values...)).Nice(4), mc.NewLinear(extent(line.Values...)).Nice(4)
		b.left, b.right, b.bottom = yb.Ticks(4), yl.Ticks(4), x.Ticks()
		for i, v := range bars.Values {
			tip := fmt.Sprintf("%s: %s "+o.Format+", %s "+o.Line, labels[i], bars.Name, v, line.Name, line.Values[i])
			b.bar(fmt.Sprint("bar.", i), tip, i, 0, x.Band(i), yb.Span(0, v), yb.At(0))
			b.dot(fmt.Sprint("dot.", i), tip, i, 1, x.At(i), yl.At(line.Values[i]), 3)
		}
		return b
	})
}

// overline draws Combo's line through its dots.
func overline(area ui.Element, st stage[board]) {
	area.DrawOver(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		b, now := st.peek(p.Theme())
		var xs, ys []float32
		for k, sp := range b.spots {
			if sp.round {
				xs, ys = append(xs, float32(now.rows[k][0])), append(ys, float32(now.rows[k][1]))
			}
		}
		p.StrokePath(mc.Line(r, xs, ys, mc.CurveMonotone).Trim(0, now.g), 2, tone(now.t, 1))
	}))
	ui.Effect(func() {
		st.get(nil)
		area.Repaint()
	})
}
