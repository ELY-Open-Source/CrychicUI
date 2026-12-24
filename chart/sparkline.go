package chart

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// SparklineOptions tune a Sparkline or SparkBars.
type SparklineOptions struct {
	// Width and Height; zero gives the defaults.
	Width, Height float32
	// Format prints a hovered value; "%g" when empty.
	Format string
}

// Sparkline is a tiny line without axes.
func Sparkline[V ui.ListValue[float64]](label string, vs V, o SparklineOptions) ui.Element {
	return spark(label, list[float64](vs), o, "Sparkline", func(p *ui.Painter, r ui.Rect, ys []float32, now scene) {
		xs := make([]float32, len(ys))
		for i := range ys {
			xs[i] = float32(i) / float32(max(len(ys)-1, 1))
		}
		p.StrokePath(mc.Line(r, xs, ys, mc.CurveMonotone).Trim(0, now.g), 1.5, s.Palette.Accent)
		if now.hot >= 0 {
			p.FillPath(new(ui.Path).Circle(mc.X(r, xs[now.hot]), mc.Y(r, ys[now.hot]), 2.5), s.Palette.Accent)
		}
	})
}

// spark is a tiny drawing whose hovered value tips.
func spark(label string, read func() []float64, o SparklineOptions, comp string, draw func(p *ui.Painter, r ui.Rect, ys []float32, now scene)) ui.Element {
	def(&o.Format, "%g")
	data := ui.NewMemoFunc(func() []float64 {
		vs := read()
		if label == "" || len(vs) == 0 {
			panic(fmt.Sprintf("chart: %s %q needs values", comp, label))
		}
		finite(comp, label, vs...)
		return vs
	}, nil)
	data.Peek()
	box := ui.Box().Style(s.NoShrink(true), s.Width(side(comp, label, o.Width, 30)), s.Height(side(comp, label, o.Height, 8))).
		Role(ui.RoleImage).Label(label)
	// over is the pointer's place, -1 when away.
	over := ui.NewSignal[float32](-1)
	box.OnPointerMove(func(x, _ float32) {
		if w := box.LayoutBounds().W; w > 0 {
			over.Set(max(x/w, 0))
		}
	}).OnHover(func(in bool) {
		if !in {
			over.Set(-1)
		}
	})
	hot := ui.NewMemo(func() int {
		n := len(data.Get())
		if over.Get() < 0 {
			return -1
		}
		return min(int(over.Get()*float32(n)), n-1)
	})
	value := func() string {
		if i := hot.Get(); i >= 0 {
			return fmt.Sprintf(o.Format, data.Get()[i])
		}
		return ""
	}
	tip := newTip(box, func() bool { return hot.Get() >= 0 }, value)
	box.Description(value).OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerPress {
			tip.hide()
		}
	})
	st := newStage(data, nil, func(vs []float64) sheet { return sheet{rows: [][]float64{vs}} })
	st.draw(box, func(p *ui.Painter, r ui.Rect, vs []float64, now scene) {
		lo, hi := mc.Extent(vs...)
		if hi == lo {
			hi = lo + 1
		}
		ys := make([]float32, len(vs))
		for i, v := range now.rows[0] {
			ys[i] = float32((v - lo) / (hi - lo))
		}
		now.hot = hot.Peek()
		draw(p, r, ys, now)
	})
	ui.Effect(func() {
		hot.Get()
		box.Repaint()
	})
	return box
}
