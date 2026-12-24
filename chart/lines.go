package chart

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// look is how a line chart draws its series.
type look struct {
	curve                       mc.Curve
	smooth, fill, stack, center bool
	h                           float32
	format, comp                string
	// off hides series by index; hidden ones fade out.
	off func() []bool
	// also are values the axis must hold.
	also func() []float64
	// over adds marks over the plot.
	over func(st stage[lineData], hover func() int)
	// says reads out what over writes.
	says func() string
}

// lineData is a line chart laid out.
type lineData struct {
	labels, names []string
	vals          [][]float64
	off           []bool
	xs            []float32
	axes
	// spread holds tops, bottoms, then opacities and also.
	spread sheet
}

// lines draws series over labels as lines or areas.
func lines(label string, labels func() []string, series func() []Series, at *ui.Signal[int], l look) ui.Element {
	def(&l.format, "%g")
	data := laid(l.comp, label, at, func(d lineData) int { return len(d.labels) },
		func() lineData { return l.lay(label, labels(), series()) })
	st := newStage(data, at, func(d lineData) sheet { return d.spread })
	hover := ui.NewSignal(-1)
	root := column()
	return root.Children(func() {
		plot(label, l.h, sides(data), func(area ui.Element) {
			st.draw(area, l.draw)
			// Every shown series has a ring on the chosen point.
			picked := func() []int {
				var out []int
				for k := range data.Get().names {
					if at.Get() >= 0 && !nth(data.Get().off, k) {
						out = append(out, k)
					}
				}
				return out
			}
			ui.For(picked, func(k int) int { return k }, func(k int) {
				ring(fixed(0), func() sheet {
					d, i := data.Get(), at.Get()
					return sheet{rows: [][]float64{{float64(nth(d.xs, i)), nth(nth(d.spread.rows, k), i)}}}
				}, toned(k))
			})
			xs := func() []float32 { return data.Get().xs }
			follow(root, area, at, hover, label, xs, l.describe(data), l.comp)
			if l.over != nil {
				l.over(st, within(hover, func() int { return len(xs()) }))
			}
			if l.says != nil {
				area.Description(l.says)
			}
		})
		if l.off == nil {
			names := func() []string { return data.Get().names }
			ui.Show(func() bool { return len(names()) > 1 }, func() { legend(names) })
		}
	})
}

// lay checks the data and places it.
func (l look) lay(label string, labels []string, series []Series) lineData {
	vals, names := table(l.comp, label, labels, series)
	for _, vs := range vals {
		for _, v := range vs {
			if l.stack && v < 0 {
				panic(fmt.Sprintf("chart: %s %q stacks values of zero or more", l.comp, label))
			}
		}
	}
	d := lineData{labels: labels, names: names, vals: vals}
	if l.off != nil {
		if d.off = l.off(); len(d.off) != len(series) {
			panic(fmt.Sprintf("chart: %s %q needs a shown flag per series", l.comp, label))
		}
	}
	var also []float64
	if l.also != nil {
		also = l.also()
	}
	finite(l.comp, label, also...)
	how := mc.StackStandard
	if l.center {
		how = mc.StackCenter
	}
	segs := mc.Stack(vals, how)
	lo, hi := 0.0, 0.0
	for _, v := range also {
		lo, hi = min(lo, v), max(hi, v)
	}
	for k, vs := range vals {
		for i, v := range vs {
			if l.stack {
				lo, hi = min(lo, segs[k][i].Lo), max(hi, segs[k][i].Hi)
			} else {
				lo, hi = min(lo, v), max(hi, v)
			}
		}
	}
	if hi == lo {
		hi = lo + 1
	}
	x, y := mc.NewBand(labels...), mc.NewLinear(lo, hi).Nice(4)
	d.left, d.bottom = y.Ticks(4), x.Ticks()
	for i := range labels {
		d.xs = append(d.xs, x.At(i))
	}
	add := func(key string, n int, v func(i int) float64) {
		row := make([]float64, n)
		for i := range row {
			row[i] = v(i)
		}
		d.spread.keys, d.spread.rows = append(d.spread.keys, key), append(d.spread.rows, row)
	}
	for k, vs := range vals {
		add(fmt.Sprint("top", k), len(labels), func(i int) float64 {
			if l.stack {
				return float64(y.At(segs[k][i].Hi))
			}
			return float64(y.At(vs[i]))
		})
	}
	for k := range vals {
		add(fmt.Sprint("low", k), len(labels), func(i int) float64 {
			if l.stack {
				return float64(y.At(segs[k][i].Lo))
			}
			return float64(y.At(0))
		})
	}
	add("shown", len(vals), func(i int) float64 { return float64(1 - unit(nth(d.off, i))) })
	add("also", len(also), func(i int) float64 { return float64(y.At(also[i])) })
	return d
}

// describe tips point i with every series.
func (l look) describe(data *ui.Memo[lineData]) func(i int) string {
	return func(i int) string {
		d := data.Get()
		var parts []string
		for k, n := range d.names {
			parts = append(parts, n+" "+fmt.Sprintf(l.format, nth(d.vals[k], i)))
		}
		return nth(d.labels, i) + ": " + strings.Join(parts, ", ")
	}
}

func (l look) draw(p *ui.Painter, r ui.Rect, d lineData, now scene) {
	grid(p, r, d.axes)
	n := len(d.names)
	for k := n - 1; k >= 0; k-- {
		tops, lows := narrow(now.rows[k]), narrow(now.rows[n+k])
		ink := tone(now.t, k).Alpha(float32(now.rows[2*n][k]))
		if l.fill {
			p.FillPath(mc.Area(r, d.xs, lows, tops, l.curve), ink.Alpha(0.2*now.g))
		}
		path := mc.Line(r, d.xs, tops, l.curve)
		if l.smooth {
			path = catmull(r, d.xs, tops)
		}
		p.StrokePath(path.Trim(0, now.g), 2, ink)
	}
}

// narrow is vs for the engine's shapes.
func narrow(vs []float64) []float32 {
	out := make([]float32, len(vs))
	for i, v := range vs {
		out[i] = float32(v)
	}
	return out
}

// catmull is a Catmull-Rom curve through the points.
func catmull(r ui.Rect, xs, ys []float32) *ui.Path {
	var path ui.Path
	at := func(i int) (float32, float32) {
		i = max(0, min(len(xs)-1, i))
		return mc.X(r, xs[i]), mc.Y(r, ys[i])
	}
	for i := range xs {
		x1, y1 := at(i)
		if i == 0 {
			path.MoveTo(x1, y1)
			continue
		}
		x0, y0 := at(i - 1)
		xp, yp := at(i - 2)
		x2, y2 := at(i + 1)
		path.CubeTo(x0+(x1-xp)/6, y0+(y1-yp)/6, x1-(x2-x0)/6, y1-(y2-y0)/6, x1, y1)
	}
	return &path
}
