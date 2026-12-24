package chart

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// ZoomChartOptions tune a ZoomChart.
type ZoomChartOptions struct {
	// Height of the chart; zero gives the default.
	Height float32
	// Format prints a value; "%g" when empty.
	Format string
	// Brush names the range strip for assistive technology.
	Brush string
}

// zoomData is all the data and the range shown.
type zoomData struct {
	labels   []string
	series   []Series
	vals     [][]float64
	from, to int
	lo, hi   float64
}

// ZoomChart shows from to to; a brush picks them.
func ZoomChart[L ui.ListValue[string], S ui.ListValue[Series]](label string, labels L, series S, from, to *ui.Signal[int], o ZoomChartOptions) ui.Element {
	def(&o.Brush, "Zoom range")
	names, rows := list[string](labels), list[Series](series)
	data := ui.NewMemoFunc(func() zoomData {
		d := zoomData{labels: names(), series: rows()}
		d.vals, _ = table("ZoomChart", label, d.labels, d.series)
		n := len(d.labels)
		if n < 2 || from == nil || to == nil || from.Get() < 0 || from.Get() >= to.Get() || to.Get() >= n {
			panic(fmt.Sprintf("chart: ZoomChart %q needs from < to within %d labels", label, n))
		}
		d.from, d.to = from.Get(), to.Get()
		d.lo, d.hi = mc.Extent(d.vals[0]...)
		for _, vs := range d.vals[1:] {
			lo, hi := mc.Extent(vs...)
			d.lo, d.hi = min(d.lo, lo), max(d.hi, hi)
		}
		if d.hi == d.lo {
			d.hi = d.lo + 1
		}
		return d
	}, nil)
	data.Peek()
	at := ui.NewSignal(-1)
	// Another range drops the choice before the chart checks it.
	ui.Watch(func() [2]int { return [2]int{data.Get().from, data.Get().to} }, func(_, _ [2]int) { at.Set(-1) })
	root := column()
	return root.Children(func() {
		lines(label, func() []string { return data.Get().labels[data.Get().from : data.Get().to+1] }, func() []Series {
			d := data.Get()
			sub := make([]Series, len(d.series))
			for k, sr := range d.series {
				sub[k] = Series{Name: sr.Name, Values: sr.Values[d.from : d.to+1]}
			}
			return sub
		}, at, look{curve: mc.CurveMonotone, h: o.Height, format: o.Format, comp: "ZoomChart"})
		brush(o.Brush, data, func(a, b int) {
			if a == from.Peek() && b == to.Peek() {
				return
			}
			from.Set(a)
			to.Set(b)
			root.SetChanged()
			sound.Play(sound.Tick)
			kit.Log("ZoomChart", "zoomed", "from", a, "to", b)
		})
	})
}

// brush is the strip that shows and sets the range.
func brush(name string, data *ui.Memo[zoomData], set func(a, b int)) {
	c := ui.Current()
	box := ui.Box().Style(wide, s.Height(kit.Space(14)), s.Radius(kit.Radius(1)), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).
		Focusable().Role(ui.RoleSlider).Label(name).
		Value(func() string { d := data.Get(); return d.labels[d.from] + "–" + d.labels[d.to] })
	start := -1
	box.OnPointer(func(ev ui.PointerEvent) {
		w, n := box.LayoutBounds().W, len(data.Peek().labels)
		if ev.Kind == ui.PointerRelease || ev.Kind == ui.PointerCancel || ev.Button != 0 || w <= 0 {
			start = -1
			return
		}
		i := max(0, min(n-1, int(math.Round(float64(ev.X/w*float32(n-1))))))
		if ev.Kind == ui.PointerPress {
			start = i
		}
		if start < 0 {
			return
		}
		lo, hi := min(start, i), max(start, i)
		if lo == hi {
			hi = min(n-1, lo+1)
			lo = hi - 1
		}
		set(lo, hi)
	})
	box.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 {
			return false
		}
		a, b, n := data.Peek().from, data.Peek().to, len(data.Peek().labels)
		switch k.Key {
		case ui.KeyLeft:
			if a > 0 {
				set(a-1, b-1)
			}
		case ui.KeyRight:
			if b < n-1 {
				set(a+1, b+1)
			}
		case ui.KeyUp:
			if b-a > 1 {
				set(a, b-1)
			}
		case ui.KeyDown:
			if b < n-1 {
				set(a, b+1)
			} else if a > 0 {
				set(a-1, b)
			}
		default:
			return false
		}
		return true
	})
	ends := newGlide(func() sheet {
		d := data.Get()
		last := float64(len(d.labels) - 1)
		return sheet{rows: [][]float64{{float64(d.from) / last, float64(d.to) / last}}}
	}, ui.Snappy)
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		kit.Inside(p.Theme().Radius, func(p *ui.Painter, r ui.Rect) { drawBrush(p, r, data.Peek(), ends.peek()[0]) })(p, r)
	})
	ui.Effect(func() {
		data.Get()
		ends.get()
		c.Theme()
		box.Repaint()
	})
}

func drawBrush(p *ui.Painter, r ui.Rect, d zoomData, ends []float64) {
	n := len(d.labels)
	xs := make([]float32, n)
	for i := range xs {
		xs[i] = float32(i) / float32(n-1)
	}
	for k, vs := range d.vals {
		ys := make([]float32, n)
		for i, v := range vs {
			ys[i] = 0.1 + 0.8*float32((v-d.lo)/(d.hi-d.lo))
		}
		p.StrokePath(mc.Line(r, xs, ys, mc.CurveMonotone), 1, tone(p.Theme(), k).Alpha(0.6))
	}
	x0, x1 := mc.X(r, float32(ends[0])), mc.X(r, float32(ends[1]))
	p.Fill(ui.Rect{X: x0, Y: r.Y, W: x1 - x0, H: r.H}, s.Palette.Accent.Alpha(0.15), 0)
	for _, x := range []float32{x0, x1} {
		p.Line(x, r.Y, x, r.Y+r.H, 2, s.Palette.Accent)
	}
}
