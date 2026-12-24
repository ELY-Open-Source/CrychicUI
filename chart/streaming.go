package chart

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// StreamingOptions tune a Streaming.
type StreamingOptions struct {
	// Window is how many values show; zero gives 30.
	Window int
	// Height of the chart; zero gives the default.
	Height float32
	// Format prints a value; "%g" when empty.
	Format string
}

// streamData is the values in sight and their scale.
type streamData struct {
	axes
	seen []float64
	y    mc.Linear
}

var (
	streamBase = s.Of(s.Gap(4))
	readout    = s.Of(s.Direction(s.Horizontal), s.Align(s.End), s.Gap(8))
)

// Streaming scrolls its line left as values arrive.
func Streaming[V ui.ListValue[float64]](label string, vs V, o StreamingOptions) ui.Element {
	def(&o.Format, "%g")
	read, window := list[float64](vs), o.Window
	if window == 0 {
		window = 30
	}
	all := ui.NewMemoFunc(func() []float64 {
		vs := read()
		if label == "" || len(vs) == 0 {
			panic("chart: Streaming needs a label and values")
		}
		finite("Streaming", label, vs...)
		if o.Window < 0 || o.Window == 1 {
			panic(fmt.Sprintf("chart: Streaming %q window must be 2 or more", label))
		}
		return vs
	}, nil)
	n := len(all.Peek())
	// late counts the last arrivals; shift scrolls them in.
	late, shift := ui.NewSignal(0), ui.NewAnimated(0, ui.Animation{Duration: 300 * time.Millisecond, Ease: ui.EaseOut})
	ui.Watch(func() int { return len(all.Get()) }, func(now, _ int) {
		if now == n {
			return
		}
		k := max(0, min(now-n, window))
		n = now
		late.Set(k)
		shift.Jump(float32(k))
		shift.Set(0)
		kit.Log("Streaming", "arrived", "count", k)
	})
	data := ui.NewMemoFunc(func() streamData {
		vs := all.Get()
		d := streamData{seen: vs[max(0, len(vs)-window-late.Get()):]}
		lo, hi := mc.Extent(d.seen...)
		if hi == lo {
			hi = lo + 1
		}
		d.y = mc.NewLinear(lo, hi).Nice(4)
		d.left = d.y.Ticks(4)
		return d
	}, nil)
	st := newStage(data, nil, func(d streamData) sheet { return sheet{rows: [][]float64{{d.y.Lo, d.y.Hi}}} })
	return ui.Column().BaseStyle(streamBase).Style(wide).Children(func() {
		ui.Box().BaseStyle(readout).Children(func() {
			kit.Muted(label).Style(s.FontSize(kit.Rem(0.8)))
			kit.Numeric(func() string { return fmt.Sprintf(o.Format, all.Get()[len(all.Get())-1]) }).Style(s.FontWeight(s.Bold))
		})
		plot(label, o.Height, sides(data), func(area ui.Element) {
			st.draw(area, func(p *ui.Painter, r ui.Rect, d streamData, now scene) {
				grid(p, r, d.axes)
				bot, top := now.rows[0][0], now.rows[0][1]
				xs, ys := make([]float32, len(d.seen)), make([]float32, len(d.seen))
				for j, v := range d.seen {
					xs[j] = (float32(j-(len(d.seen)-1)+window-1) + shift.Peek()) / float32(window-1)
					ys[j] = float32((v - bot) / max(top-bot, 1e-6))
				}
				p.StrokePath(mc.Line(r, xs, ys, mc.CurveMonotone).Trim(0, now.g), 2, s.Palette.Accent)
				last := len(xs) - 1
				p.FillPath(new(ui.Path).Circle(mc.X(r, xs[last]), mc.Y(r, ys[last]), now.t.Space(1.25)), s.Palette.Accent)
			})
			ui.Effect(func() {
				shift.Get()
				area.Repaint()
			})
		})
	})
}
