package dashboard

import (
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// drawIn goes from 0 to 1 once.
func drawIn(d time.Duration) *ui.Animated {
	return ui.Keyframes([]ui.Keyframe{{}, {At: d, Value: 1, Ease: ui.EaseOut}})
}

// repaint paints e again as what get reads changes.
func repaint[T any](e ui.Element, get func() T) {
	ui.Effect(func() {
		get()
		e.Repaint()
	})
}

// plot is a drawn picture named name, units spaces high.
func plot(name func() string, units float32) ui.Element {
	return ui.Box().BaseStyle(s.Height(4 * units)).Style(filled).Role(ui.RoleImage).Label(name)
}

// disc fills a circle d wide around x, y.
func disc(p *ui.Painter, x, y, d float32, ink s.Color) {
	p.Fill(ui.Rect{X: x - d/2, Y: y - d/2, W: d, H: d}, ink, 999)
}

// glide springs numbers by place to each new target.
type glide struct {
	t        *ui.Animated
	from, to []float32
	turn     *ui.Signal[int]
}

// newGlide follows target; numbers in new places start there.
func newGlide(target func() []float32) *glide {
	first := ui.Untrack(target)
	g := &glide{t: ui.NewAnimated(1, ui.Smooth), from: first, to: first, turn: ui.NewSignal(0)}
	ui.WatchFunc(target, func(next, _ []float32) {
		if slices.Equal(next, g.to) {
			return
		}
		from := slices.Clone(next)
		copy(from, g.peek())
		g.from, g.to = from, next
		g.t.Jump(0)
		g.t.Animate(1, ui.Smooth)
		g.turn.Set(g.turn.Peek() + 1)
	}, nil)
	return g
}

// moved tells an Effect that the numbers changed.
func (g *glide) moved() float32 {
	g.turn.Get()
	return g.t.Get()
}

// peek is every number now, for Draw.
func (g *glide) peek() []float32 {
	out, t := make([]float32, len(g.to)), g.t.Peek()
	for i, v := range g.to {
		out[i] = g.from[i] + (v-g.from[i])*t
	}
	return out
}

// progress is a bar filled to amount in tint.
func progress(name func() string, amount func() float64, tint *ui.AnimatedColor) {
	level := ui.NewMemo(func() float64 {
		v := amount()
		if !(v >= 0 && v <= 1) {
			panic("dashboard: progress must be in [0,1]")
		}
		return v
	})
	bar := ui.Box().BaseStyle(s.Height(6)).Style(filled, pill, s.Background(s.Palette.SurfaceHover)).
		Role(ui.RoleMeter).Label(name).Range(0, 1, level)
	w := ui.AnimateTo(func() float32 { return float32(level.Get()) }, ui.Smooth)
	bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) { fillTo(p, r, w.Peek(), tint.Peek()) }))
	repaint(bar, w.Get)
	repaint(bar, tint.Get)
}

// fillTo fills r from the left, never thinner than round.
func fillTo(p *ui.Painter, r ui.Rect, w float32, ink s.Color) {
	if w > 0 {
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: max(r.H, r.W*w), H: r.H}, ink, 999)
	}
}

// heights are a series' points from 0 to 1.
func heights(who string, points []Point) []float32 {
	if len(points) < 2 {
		panic(fmt.Sprintf("dashboard: %s needs two points", who))
	}
	lo, hi := points[0].Value, points[0].Value
	for _, point := range points {
		if !finite(point.Value) {
			panic(fmt.Sprintf("dashboard: %s value at %q must be finite", who, point.Label))
		}
		lo, hi = min(lo, point.Value), max(hi, point.Value)
	}
	span := hi - lo
	if !finite(span) {
		panic(fmt.Sprintf("dashboard: %s range overflows", who))
	}
	ys := make([]float32, len(points))
	for i, point := range points {
		ys[i] = 0.5
		if span > 0 {
			ys[i] = float32((point.Value - lo) / span)
		}
	}
	return ys
}

// trace is a line through ys and its area.
func trace(r ui.Rect, pad float32, ys []float32) (line, area ui.Path, at func(i int) (x, y float32)) {
	last := len(ys) - 1
	at = func(i int) (float32, float32) {
		return r.X + pad + (r.W-2*pad)*float32(i)/float32(last), r.Y + pad + (r.H-2*pad)*(1-ys[i])
	}
	x0, _ := at(0)
	xn, _ := at(last)
	area.MoveTo(x0, r.Y+r.H)
	for i := range ys {
		x, y := at(i)
		if i == 0 {
			line.MoveTo(x, y)
		} else {
			line.LineTo(x, y)
		}
		area.LineTo(x, y)
	}
	area.LineTo(xn, r.Y+r.H).Close()
	return line, area, at
}

// series draws an animated line over a soft area.
func series(who, name func() string, points func() []Point, tint *ui.AnimatedColor, units float32) {
	box := plot(name, units)
	draw := drawIn(800 * time.Millisecond)
	ys := newGlide(func() []float32 { return heights(who(), points()) })
	box.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		u, k, col, now := r.H/units, draw.Peek(), tint.Peek(), ys.peek()
		line, area, at := trace(r, u, now)
		p.FillPath(&area, col.Alpha(0.12*k))
		p.StrokePath(line.Trim(0, k), u/2, col)
		if k >= 1 {
			x, y := at(len(now) - 1)
			disc(p, x, y, 2*u, col)
		}
	}))
	repaint(box, draw.Get)
	repaint(box, ys.moved)
	repaint(box, tint.Get)
}

// splitBar shows shares side by side in category colors.
func splitBar(name string, shares func() []float32) {
	bar := plot(always(name), 2.5)
	now := newGlide(shares)
	bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, s.Palette.SurfaceHover, 999)
		x := r.X
		for i, share := range now.peek() {
			if w := r.W * share; w > 0 {
				p.Fill(ui.Rect{X: x, Y: r.Y, W: max(0, w-r.H/5), H: r.H}, palette(p.Theme(), i), 999)
				x += w
			}
		}
	}))
	repaint(bar, now.moved)
}

// history draws bars of hs, each in its ink.
func history(name string, units float32, hs func() []float32, rise *ui.Animated, ink func(i, n int) s.Color, over func(p *ui.Painter, r ui.Rect)) {
	chart := plot(always(name), units)
	now := newGlide(hs)
	chart.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		all, least := now.peek(), r.H/units/2
		slot := r.W / float32(len(all))
		for i, h := range all {
			bh := max(least, r.H*h*rise.Peek())
			p.Fill(ui.Rect{X: r.X + slot*float32(i) + slot*0.15, Y: r.Y + r.H - bh, W: slot * 0.7, H: bh}, ink(i, len(all)), least)
		}
		over(p, r)
	}))
	// The inks and the overlay follow the inputs of hs.
	repaint(chart, hs)
	repaint(chart, now.moved)
	repaint(chart, rise.Get)
}

// picked is what the pointer is over, if anything.
type picked[K comparable] struct {
	key K
	on  bool
}

// pick keeps over at key while e is hovered.
func pick[K comparable](e ui.Element, over *ui.Signal[picked[K]], key K) {
	leave := func() {
		if over.Peek().key == key {
			over.Set(picked[K]{})
		}
	}
	ui.OnCleanup(leave) // a removed element hears no OnHover(false)
	e.OnHover(func(in bool) {
		if in {
			over.Set(picked[K]{key, true})
		} else {
			leave()
		}
	})
}

// bar is a hovered column, share of units spaces high.
func bar[K comparable](over *ui.Signal[picked[K]], key K, units float32, share func() float64, ink func(on bool) s.Color, rise *ui.Animated) {
	col := ui.Box().Style(flexible, s.Basis(0), s.Height(s.Fill))
	pick(col, over, key)
	h := ui.AnimateTo(func() float32 { return float32(share()) }, ui.Smooth)
	tint := ui.AnimateColorTo(func() s.Color { return ink(over.Get() == picked[K]{key, true}) }, ui.Snappy)
	col.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		u := r.H / units
		bh := max(u/2, r.H*h.Peek()*rise.Peek())
		p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - bh, W: r.W, H: bh}, tint.Peek(), 0.75*u)
	}))
	repaint(col, h.Get)
	repaint(col, tint.Get)
	repaint(col, rise.Get)
}
