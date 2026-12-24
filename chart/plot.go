package chart

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

var (
	wide       = s.Of(s.Width(s.Fill))
	stack      = s.Of(s.Gap(8))
	recolor    = ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true})
	legendBase = s.Of(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(12))
	entryBase  = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.NoShrink(true))
	swatchBase = s.Of(s.Width(10), s.Height(10), s.NoShrink(true))
	ringBase   = s.Of(s.Width(12), s.Height(12), s.NoShrink(true))
	tipBase    = s.Of(s.Padding(2, 8), s.Margin(0, 0, 4, 0))
)

// scene is one frame of a chart.
type scene struct {
	g, w, h     float32
	at, hot     int
	rows, lifts [][]float64
	t           *ui.Theme
}

// stage is the state a chart draws from.
type stage[D any] struct {
	data         *ui.Memo[D]
	lay          func(d D) sheet
	shown, lifts *glide
	g            *ui.Animated
	at           *ui.Signal[int]
}

// newStage springs lay's rows; a nil at picks nothing.
func newStage[D any](data *ui.Memo[D], at *ui.Signal[int], lay func(d D) sheet) stage[D] {
	if at == nil {
		at = ui.NewSignal(-1)
	}
	return stage[D]{data: data, lay: lay, at: at, g: grow(),
		shown: newGlide(func() sheet { return lay(data.Get()) }, ui.Snappy)}
}

// get reads the stage as it is now, followed.
func (st stage[D]) get(t *ui.Theme) (D, scene) {
	now := scene{g: st.g.Get(), at: st.at.Get(), hot: -1, rows: st.shown.get(), t: t}
	if st.lifts != nil {
		now.lifts = st.lifts.get()
	}
	d := st.data.Get()
	now.rows = st.lay(d).fit(now.rows)
	return d, now
}

// peek is get for Draw.
func (st stage[D]) peek(t *ui.Theme) (D, scene) {
	now := scene{g: st.g.Peek(), at: st.at.Peek(), hot: -1, rows: st.shown.peek(), t: t}
	if st.lifts != nil {
		now.lifts = st.lifts.peek()
	}
	d := st.data.Peek()
	now.rows = st.lay(d).fit(now.rows)
	return d, now
}

// draw paints e, clipped, whenever the stage changes.
func (st stage[D]) draw(e ui.Element, fn func(p *ui.Painter, r ui.Rect, d D, now scene)) {
	e.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		d, now := st.peek(p.Theme())
		fn(p, r, d, now)
	}))
	ui.Effect(func() {
		st.get(nil)
		e.Repaint()
	})
}

// lined draws only tick lines, unclipped.
func lined(area ui.Element, draw func(*ui.Painter, ui.Rect, axes), read func() axes) {
	area.Draw(func(p *ui.Painter, r ui.Rect) { draw(p, r, ui.Untrack(read)) })
	ui.Effect(func() {
		read()
		area.Repaint()
	})
}

// column is a chart's root.
func column() ui.Element { return ui.Column().BaseStyle(stack).Style(wide) }

// plot is a labeled plot with muted axis labels.
func plot(label string, h float32, ticks func(side mc.Side) []mc.Tick, build func(area ui.Element)) ui.Element {
	small, gap := kit.Rem(0.7), kit.Space(1.5)
	apart := map[mc.Side]s.Attr{mc.Left: s.MarginRight(gap), mc.Right: s.MarginLeft(gap), mc.Bottom: s.MarginTop(gap)}
	return mc.Plot(mc.Axes{Ticks: ticks, Label: func(side mc.Side, tick mc.Tick) {
		ui.Text(tick.Label).Style(s.NoWrap(true), s.FontSize(small), s.TextColor(s.Palette.TextMuted), apart[side])
	}}, build).Label(label).Style(wide, height(h))
}

// ticked is data that knows its axis ticks.
type ticked interface{ ticks(side mc.Side) []mc.Tick }

// axes are the ticks of a chart's data.
type axes struct{ left, right, bottom []mc.Tick }

func (a axes) ticks(side mc.Side) []mc.Tick {
	return map[mc.Side][]mc.Tick{mc.Left: a.left, mc.Right: a.right, mc.Bottom: a.bottom}[side]
}

// sides follows the ticks of data.
func sides[D ticked](data *ui.Memo[D]) func(mc.Side) []mc.Tick {
	return func(side mc.Side) []mc.Tick { return data.Get().ticks(side) }
}

// grid draws a hairline at each left tick.
func grid(p *ui.Painter, r ui.Rect, a axes) {
	for _, tick := range a.left {
		y := mc.Y(r, tick.At)
		p.Line(r.X, y, r.X+r.W, y, 1, s.Palette.Border)
	}
}

// posts draws an upright hairline at each bottom tick.
func posts(p *ui.Painter, r ui.Rect, a axes) {
	for _, tick := range a.bottom {
		x := mc.X(r, tick.At)
		p.Line(x, r.Y, x, r.Y+r.H, 1, s.Palette.Border)
	}
}

// anchor holds what build makes at a followed point.
func anchor(place func() (x, y float32), h, v s.Alignment, build func()) {
	ui.Box().Style(s.Direction(s.Horizontal), s.Position(s.Absolute), s.Width(0), s.Height(0), s.Align(v),
		s.Dynamic(func() s.Attr {
			x, y := place()
			return s.Of(s.Left(s.Percent(100*x)), s.Top(s.Percent(100*(1-y))))
		})).Children(func() {
		ui.Column().Style(s.Width(0), s.Align(h), s.NoShrink(true)).Children(build)
	})
}

// ring marks a chosen point and springs between points.
func ring(i func() int, spots func() sheet, ink func() s.Color) {
	at := newGlide(spots, ui.Snappy)
	anchor(func() (float32, float32) {
		v := at.row(i(), 2)
		return float32(v[0]), float32(v[1])
	}, s.Center, s.Center, func() {
		ui.Box().BaseStyle(ringBase).Style(s.Radius(999), s.Background(s.Palette.Background), s.BorderWidth(2), s.BorderColor(ink))
	})
}

// each makes a row per index below n.
func each(n func() int, row func(i int)) {
	ui.For(func() []int {
		out := make([]int, n())
		for i := range out {
			out[i] = i
		}
		return out
	}, func(i int) int { return i }, row)
}

// eachName makes a row per name; i follows its index.
func eachName(names func() []string, row func(name string, i func() int)) {
	ui.For(names, func(n string) string { return n }, func(n string) {
		row(n, ui.NewMemo(func() int {
			for i, o := range names() {
				if o == n {
					return i
				}
			}
			return -1
		}).Get)
	})
}

// within is the hovered point, -1 past the last.
func within(hover *ui.Signal[int], n func() int) func() int {
	return func() int {
		if i := hover.Get(); i < n() {
			return i
		}
		return -1
	}
}

// follow tips the hovered point; a click picks it.
func follow(root, area ui.Element, at, hover *ui.Signal[int], label string, xs func() []float32, describe func(i int) string, component string) {
	mc.Select(area, mc.Selection{Index: hover, Xs: xs, Label: label, Describe: describe}).Role(ui.RoleButton)
	// Fewer points drop a highlight past the last.
	ui.Watch(func() bool { return hover.Get() >= len(xs()) }, func(gone, _ bool) {
		if gone {
			hover.Set(-1)
		}
	})
	hot := within(hover, func() int { return len(xs()) })
	area.OnClick(func() {
		if i := hot(); i >= 0 {
			pick(root, at, i, component)
		}
	})
	small := kit.Rem(0.75)
	x := func() float32 { return nth(xs(), hot()) }
	ui.Show(func() bool { return hot() >= 0 }, func() {
		ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Width(1), s.MarginLeft(-0.5),
			s.Background(s.Palette.TextMuted.Alpha(0.5)), s.Left(func() s.Length { return s.Percent(100 * x()) }))
		anchor(func() (float32, float32) { return x(), 1 }, s.Center, s.End, func() {
			tip := ui.Text(func() string {
				if i := hot(); i >= 0 {
					return describe(i)
				}
				return ""
			}).BaseStyle(tipBase).Style(s.NoWrap(true), s.FontSize(small), s.Radius(kit.Radius(1)),
				s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
			kit.Arrive(tip, kit.From{Y: 4, Fade: 1}, 0)
		})
	})
}

// legend lists series names by their colors.
func legend(names func() []string) {
	small := kit.Rem(0.8)
	ui.Box().BaseStyle(legendBase).Children(func() {
		each(func() int { return len(names()) }, func(i int) {
			ui.Box().BaseStyle(entryBase).Children(func() {
				ui.Box().BaseStyle(swatchBase).Style(s.Radius(999), s.Background(toned(i)))
				kit.Muted(func() string { return nth(names(), i) }).Style(s.NoWrap(true), s.FontSize(small))
			})
		})
	})
}

// traced is a drawn chart whose hovered point tips.
func traced[D ticked](label, comp string, h float32, st stage[D], xs func(d D) []float32, describe func(d D, i int) string,
	draw func(p *ui.Painter, r ui.Rect, d D, now scene), marks func()) ui.Element {
	root := column()
	return root.Children(func() {
		plot(label, h, sides(st.data), func(area ui.Element) {
			st.draw(area, draw)
			if marks != nil {
				marks()
			}
			follow(root, area, st.at, ui.NewSignal(-1), label, func() []float32 { return xs(st.data.Get()) },
				func(i int) string { return describe(st.data.Get(), i) }, comp)
		})
	})
}
