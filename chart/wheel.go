package chart

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// wheel is a drawing whose parts hover and pick.
type wheel[D any] struct {
	label, comp string
	st          stage[D]
	n           func(d D) int
	// w is the width; high the height, w when nil.
	w, high func() float32
	// hit is the part at x, y, or -1.
	hit      func(d D, now scene, x, y float32) int
	describe func(d D, i int) string
	draw     func(p *ui.Painter, r ui.Rect, d D, now scene)
	center   func()
}

// place is where a pointer is, if it is in.
type place struct {
	in   bool
	x, y float32
}

// aim is what a wheel's highlight depends on.
type aim struct {
	in, focused, gone bool
	i                 int
}

var (
	wheelStack = s.Of(s.Gap(12), s.Align(s.Center))
	middle     = s.Of(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center))
)

// build lays the wheel out; its picks tell root.
func (w wheel[D]) build(root ui.Element) {
	if w.high == nil {
		w.high = w.w
	}
	c, st := ui.Current(), w.st
	box := ui.Box().Style(middle, s.Width(w.w), s.Height(w.high)).Focusable().Role(ui.RoleGroup).Label(w.label)
	hot, ptr := ui.NewSignal(-1), ui.NewSignal(place{})
	count := func() int { return w.n(st.data.Get()) }
	pointed := func() int {
		p := ptr.Get()
		if !p.in {
			return -1
		}
		d, now := st.get(c.Theme())
		now.w, now.h = w.w(), w.high()
		return w.hit(d, now, p.x-now.w/2, p.y-now.h/2)
	}
	ui.Watch(func() aim {
		return aim{in: ptr.Get().in, focused: box.Focused(), gone: hot.Get() >= count(), i: pointed()}
	}, func(v, prev aim) {
		switch {
		case v.gone, !v.in && !v.focused:
			hot.Set(-1)
		// A resting pointer leaves keyboard steps alone.
		case v.in && v.i != prev.i:
			hot.Set(v.i)
		}
	})
	told := func() string {
		if i := hot.Get(); i >= 0 && i < count() {
			return w.describe(st.data.Get(), i)
		}
		return ""
	}
	box.Description(told)
	tip := newTip(box, func() bool { return pointed() >= 0 }, told)
	inside := func(x, y float32) place {
		if x < 0 || y < 0 || x > w.w() || y > w.high() {
			return place{}
		}
		return place{true, x, y}
	}
	box.OnHover(func(in bool) {
		if !in {
			ptr.Set(place{})
		}
	}).OnPointerMove(func(x, y float32) {
		ptr.Set(inside(x, y))
		tip.keyed.Set(false)
	}).OnPointer(func(ev ui.PointerEvent) {
		ptr.Set(inside(ev.X, ev.Y))
		if ev.Kind == ui.PointerPress {
			tip.hide()
		}
	})
	box.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 {
			return false
		}
		n := count()
		switch k.Key {
		case ui.KeyRight, ui.KeyDown:
			hot.Set((hot.Peek() + 1) % n)
		case ui.KeyLeft, ui.KeyUp:
			hot.Set((hot.Peek() - 1 + n) % n)
		case ui.KeyEscape:
			hot.Set(-1)
		// Keys pick the highlight; a pointer picks what it hits.
		case ui.KeyEnter, ui.KeySpace:
			if i := hot.Peek(); i >= 0 {
				pick(root, st.at, i, w.comp)
			}
		default:
			return false
		}
		tip.keyed.Set(true)
		return true
	})
	box.OnClick(func() {
		if i := pointed(); i >= 0 {
			hot.Set(i)
			pick(root, st.at, i, w.comp)
		}
	})
	box.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		d, now := st.peek(p.Theme())
		now.w, now.h, now.hot = r.W, r.H, hot.Peek()
		w.draw(p, r, d, now)
	}))
	ui.Effect(func() {
		st.get(nil)
		hot.Get()
		box.Repaint()
	})
	if w.center != nil {
		box.Children(w.center)
	}
}

// amounts are named values, their sum and the highest.
type amounts struct {
	names    []string
	vs       []float64
	sum, top float64
}

func (d amounts) count() int { return len(d.vs) }

func (d amounts) sheet() sheet { return sheet{rows: [][]float64{d.vs}} }

// tally checks a value of zero or more per name.
func tally(comp, label string, names []string, vs []float64) amounts {
	values(comp, label, names, vs)
	d := amounts{names: names, vs: vs}
	for _, v := range vs {
		if v < 0 {
			panic(fmt.Sprintf("chart: %s %q values must not be negative", comp, label))
		}
		d.sum, d.top = d.sum+v, max(d.top, v)
	}
	return d
}

// chart is a wheel over a legend of names.
func (w wheel[D]) chart(names func(d D) []string) ui.Element {
	root := ui.Column().BaseStyle(wheelStack)
	return root.Children(func() {
		w.build(root)
		legend(func() []string { return names(w.st.data.Get()) })
	})
}

// pies draws shares as slices around a hole.
func pies(label string, names func() []string, vs func() []float64, at *ui.Signal[int], size, hole float32, format, comp string, center func()) ui.Element {
	def(&format, "%g")
	data := laid(comp, label, at, amounts.count, func() amounts {
		d := amounts{names: names(), vs: vs()}
		named(comp, label, d.names)
		if len(d.vs) != len(d.names) {
			panic(fmt.Sprintf("chart: %s %q needs a value per name", comp, label))
		}
		finite(comp, label, d.vs...)
		for _, v := range d.vs {
			if v < 0 {
				panic(fmt.Sprintf("chart: %s %q values must not be negative", comp, label))
			}
			d.sum += v
		}
		if d.sum == 0 {
			panic(fmt.Sprintf("chart: %s %q needs a value above zero", comp, label))
		}
		return d
	})
	w := side(comp, label, size, 56)
	st := newStage(data, at, amounts.sheet)
	st.lifts = newGlide(func() sheet {
		up := make([]float64, len(data.Get().vs))
		for i := range up {
			up[i] = float64(unit(i == at.Get()))
		}
		return sheet{rows: [][]float64{up}}
	}, ui.Bouncy)
	// spots are the slices as drawn, with their lift.
	type spot struct {
		mc.Slice
		dx, dy float32
	}
	spots := func(now scene) (out []spot, inner, outer float32) {
		for i, sl := range mc.Pie(now.rows[0], 0.02) {
			sl.Start, sl.End = sl.Start*float64(now.g), sl.End*float64(now.g)
			dx, dy := mc.Polar(0, 0, now.t.Space(1.5)*float32(nth(now.lifts[0], i)), sl.Mid())
			out = append(out, spot{sl, dx, dy})
		}
		outer = now.w/2 - now.t.Space(2)
		return out, outer * hole, outer
	}
	return wheel[amounts]{label: label, comp: comp, st: st, w: w, center: center,
		n: amounts.count,
		hit: func(_ amounts, now scene, x, y float32) int {
			all, inner, outer := spots(now)
			// Later slices draw on top, so they hit first.
			for i := len(all) - 1; i >= 0; i-- {
				if _, ok := mc.SliceAt([]mc.Slice{all[i].Slice}, x-all[i].dx, y-all[i].dy, inner, outer); ok {
					return i
				}
			}
			return -1
		},
		describe: func(d amounts, i int) string {
			return fmt.Sprintf("%s: "+format+" (%.0f%%)", d.names[i], d.vs[i], 100*d.vs[i]/d.sum)
		},
		draw: func(p *ui.Painter, r ui.Rect, _ amounts, now scene) {
			all, inner, outer := spots(now)
			for i, sp := range all {
				p.FillPath(mc.Sector(r.X+r.W/2+sp.dx, r.Y+r.H/2+sp.dy, inner, outer, sp.Slice), now.lit(tone(now.t, i), i))
			}
		},
	}.chart(func(d amounts) []string { return d.names })
}

// lit is ink, stronger for the highlighted part.
func (now scene) lit(ink s.Color, i int) s.Color {
	if i == now.hot {
		return ink.Mix(now.t.Text, 0.15)
	}
	return ink
}

// faded is ink at alpha a unless i is chosen.
func (now scene) faded(ink s.Color, i int, a float32) s.Color {
	if now.at >= 0 && now.at != i {
		return ink.Alpha(a)
	}
	return ink
}

// turn is the angle of x, y clockwise from twelve.
func turn(x, y float32) float64 {
	a := math.Atan2(float64(x), float64(-y))
	if a < 0 {
		a += 2 * math.Pi
	}
	return a
}

// radius is the distance of x, y from the center.
func radius(x, y float32) float32 { return float32(math.Hypot(float64(x), float64(y))) }
