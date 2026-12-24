// Package fx holds backdrops, particles, borders and text fills.
package fx

import (
	"math"
	"reflect"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

var (
	sceneBase = s.MinHeight(160)
	sceneLook = s.Of(s.Width(s.Fill), s.Overflow(s.Clip))
)

// scene is a clipped backdrop that content sits on.
func scene(content func()) ui.Element {
	if content == nil {
		panic("fx: a backdrop needs content")
	}
	return ui.Box().BaseStyle(sceneBase).Style(sceneLook, s.Radius(kit.Radius(1)))
}

// backdrop loops fn behind content, inside the rounded box.
func backdrop(content func(), period time.Duration, fn func(p *ui.Painter, r ui.Rect, k float32)) ui.Element {
	return scene(content).Draw(inside(loops(period, fn))).Children(content)
}

// veil loops fn over content, inside the rounded box.
func veil(content func(), period time.Duration, fn func(p *ui.Painter, r ui.Rect, k float32)) ui.Element {
	return scene(content).Children(content).DrawOver(inside(loops(period, fn)))
}

// inside clips fn to its box at the theme radius.
func inside(fn func(p *ui.Painter, r ui.Rect)) func(p *ui.Painter, r ui.Rect) {
	return func(p *ui.Painter, r ui.Rect) { kit.Inside(p.Theme().Radius, fn)(p, r) }
}

// loops hands fn a phase, 0 to 1 each period.
func loops(period time.Duration, fn func(p *ui.Painter, r ui.Rect, k float32)) func(p *ui.Painter, r ui.Rect) {
	var start time.Time
	return func(p *ui.Painter, r ui.Rect) {
		if p.ReduceMotion() {
			fn(p, r, 0)
			return
		}
		if start.IsZero() {
			start = p.Now()
		}
		p.AnimationFrame()
		fn(p, r, float32(p.Now().Sub(start)%period)/float32(period))
	}
}

// rnd is a fixed pseudo-random fraction for i and salt.
func rnd(i int, salt uint32) float32 {
	s := uint32(i)*747796405 + 2891336453 + salt*2654435761
	w := ((s >> ((s >> 28) + 4)) ^ s) * 277803737
	return float32((w>>22)^w) / float32(math.MaxUint32+1.0)
}

// fract is the part of v after its floor.
func fract(v float32) float32 { return v - float32(math.Floor(float64(v))) }

// palette is the theme's four signal colors.
func palette(t *ui.Theme) []s.Color { return []s.Color{t.Accent, t.Success, t.Warning, t.Danger} }

// mix blends two theme colors, k of the way.
func mix(t *ui.Theme, a, b s.Color, k float32) s.Color { return t.Resolve(a).Mix(t.Resolve(b), k) }

// at is a gradient stop of col at place.
func at(col s.Color, place float32) ui.GradientStop { return ui.GradientStop{Color: col, At: place} }

// wheel spreads cols over a turn, ending on the first.
func wheel(cols []s.Color) []ui.GradientStop {
	stops := make([]ui.GradientStop, 0, len(cols)+1)
	for i, col := range append(cols, cols[0]) {
		stops = append(stops, at(col, float32(i)/float32(len(cols))))
	}
	return stops
}

// segment strokes a straight line at any angle.
func segment(p *ui.Painter, x0, y0, x1, y1, width float32, col s.Color) {
	var l ui.Path
	p.StrokePath(l.MoveTo(x0, y0).LineTo(x1, y1), width, col)
}

// rim is the middle of a border inside r.
func rim(p *ui.Painter, r ui.Rect, in float32) (line *ui.Path, width float32) {
	// Whole pixels keep it as sharp as MyGo's borders.
	snap := func(v float32) float32 { return float32(math.Round(float64(v*p.Scale()))) / p.Scale() }
	t := p.Theme()
	width = max(snap(t.Space(0.5)), 1/p.Scale())
	h := width / 2
	x0, y0, x1, y1 := snap(r.X+in)+h, snap(r.Y+in)+h, snap(r.X+r.W-in)-h, snap(r.Y+r.H-in)-h
	c := max(min(t.Radius, r.W/2, r.H/2)-h, 0)
	// A cubic this far along is a quarter circle.
	k := c * (1 - 0.5523)
	line = new(ui.Path).MoveTo(x0+c, y0).LineTo(x1-c, y0).CubeTo(x1-k, y0, x1, y0+k, x1, y0+c).
		LineTo(x1, y1-c).CubeTo(x1, y1-k, x1-k, y1, x1-c, y1).
		LineTo(x0+c, y1).CubeTo(x0+k, y1, x0, y1-k, x0, y1-c).
		LineTo(x0, y0+c).CubeTo(x0, y0+k, x0+k, y0, x0+c, y0).Close()
	return line, width
}

// glow paints a soft disc fading out from its center.
func glow(p *ui.Painter, x, y, radius float32, col s.Color, alpha float32) {
	const rings = 12
	for i := range rings {
		var disc ui.Path
		p.FillPath(disc.Circle(x, y, radius*(1-float32(i)/rings)), col.Alpha(alpha/rings))
	}
}

// follow draws a glow that eases toward the pointer.
func follow(root ui.Element, reach, alpha float32) ui.Element {
	x, y, a := ui.NewAnimated(0, ui.Smooth), ui.NewAnimated(0, ui.Smooth), ui.NewAnimated(0, ui.Smooth)
	over := false
	root.OnHover(func(in bool) {
		if !in {
			over = false
			a.Set(0)
		}
	}).OnPointerMove(func(px, py float32) {
		if !over {
			over = true
			x.Jump(px)
			y.Jump(py)
			a.Set(1)
			return
		}
		x.Set(px)
		y.Set(py)
	})
	ui.Effect(func() {
		x.Get()
		y.Get()
		a.Get()
		root.Repaint()
	})
	return root.Draw(inside(func(p *ui.Painter, r ui.Rect) {
		if t := p.Theme(); a.Peek() > 0 {
			glow(p, r.X+x.Peek(), r.Y+y.Peek(), t.Space(reach), t.Accent, alpha*a.Peek())
		}
	}))
}

// show is one burst: who logs what, and how long.
type show struct {
	name, event string
	life        time.Duration
}

// burst draws fn over content each time run changes.
func burst(run func() uint64, content func(), o show, fn func(p *ui.Painter, r ui.Rect, k float32)) ui.Element {
	c, root := ui.Current(), scene(content)
	var start time.Time
	built := false
	ui.Watch(run, func(n, _ uint64) {
		// The first call tells where run starts.
		if !built {
			built = true
			return
		}
		start = c.Now()
		sound.Play(sound.Pop)
		kit.Log(o.name, o.event, "run", n)
		root.Repaint()
	})
	return root.Children(content).DrawOver(inside(func(p *ui.Painter, r ui.Rect) {
		if p.ReduceMotion() || p.Now().Sub(start) >= o.life {
			start = time.Time{}
		}
		if start.IsZero() {
			return
		}
		p.AnimationFrame()
		if k := float32(p.Now().Sub(start)) / float32(o.life); k > 0 {
			fn(p, r, k)
		}
	}))
}

// tap is a click's place in its box, and when.
type tap struct {
	x, y float32
	at   time.Time
}

// touch is what each click plays, logs, lasts and calls.
type touch struct {
	name    string
	cue     sound.Cue
	life    time.Duration
	onClick func()
}

// taps draws fn over content for each recent click.
func taps(content func(), o touch, fn func(p *ui.Painter, x, y, k float32)) ui.Element {
	c, root := ui.Current(), scene(content)
	var last ui.Point
	var list []tap
	// OnPointer would keep a finger from scrolling a tall scene.
	root.ObserveInput(func(e ui.InputEvent) {
		if e.Kind == ui.InputPointerDown || e.Kind == ui.InputPointerUp {
			last = ui.Point{X: e.X, Y: e.Y}
		}
	})
	kit.OnClick(root, o.cue, func() {
		list = append(list, tap{x: last.X, y: last.Y, at: c.Now()})
		kit.Log(o.name, "tap", "count", len(list))
		root.Repaint()
		if o.onClick != nil {
			o.onClick()
		}
	})
	return root.Children(content).DrawOver(inside(func(p *ui.Painter, r ui.Rect) {
		list = young(p, list, o.life, func(t tap) time.Time { return t.at })
		for _, t := range list {
			fn(p, r.X+t.x, r.Y+t.y, float32(p.Now().Sub(t.at))/float32(o.life))
		}
	}))
}

// young drops what outlived life; the rest repaints.
func young[T any](p *ui.Painter, list []T, life time.Duration, born func(T) time.Time) []T {
	kept := list[:0]
	for _, it := range list {
		if !p.ReduceMotion() && p.Now().Sub(born(it)) < life {
			kept = append(kept, it)
		}
	}
	if len(kept) > 0 {
		p.AnimationFrame()
	}
	return kept
}

// paint fills A to B; Flow waves stops by Shift.
var paint = shader.MustCompile(`package main

var A vec4
var B vec4
var Shift float
var Flow float

func Fragment(dst vec4, pos vec2) vec4 {
	x := pos.x / rectSize().x
	f := mix(x, 0.5+0.5*sin(6.2832*(x-Shift)), Flow)
	c := mix(A, B, f)
	return vec4(c.rgb*c.a, c.a)
}
`)

// headline is the bold style the text fills draw.
func headline(t *ui.Theme) s.Attr {
	return s.Of(s.FontSize(t.Rem(1.5)), s.FontWeight(s.Bold))
}

// reader reads any text value, tracked.
func reader[V ui.StringValue](text V) func() string {
	switch x := any(text).(type) {
	case func() string:
		return x
	case ui.Reader[string]:
		return x.Get
	}
	fixed := reflect.ValueOf(text).String()
	return func() string { return fixed }
}

// filled is a labeled box sized to text; fn paints.
func filled[V ui.StringValue](text V, fn func(p *ui.Painter, r ui.Rect, words func(col s.Color))) ui.Element {
	if kit.IsNil(text) || ui.Untrack(reader(text)) == "" {
		panic("fx: text effects need text")
	}
	c, shown := ui.Current(), ui.NewMemo(reader(text))
	size := ui.NewMemo(func() ui.Size {
		l := c.ShapeText(shown.Get(), headline(c.Theme()), 0)
		return ui.Size{Width: l.Width, Height: l.Height}
	})
	root := ui.Box().Role(ui.RoleText).Label(shown).Style(s.NoShrink(true),
		s.Width(func() float32 { return size.Get().Width }), s.Height(func() float32 { return size.Get().Height }))
	ui.Effect(func() {
		shown.Get()
		root.Repaint()
	})
	return root.Draw(func(p *ui.Painter, r ui.Rect) {
		l := p.ShapeText(shown.Peek(), headline(p.Theme()), 0)
		fn(p, r, func(col s.Color) { p.Text(l, r.X, r.Y, col) })
	})
}

// shining is filled with a phase from 0 to 1.
func shining[V ui.StringValue](text V, period time.Duration, fn func(p *ui.Painter, r ui.Rect, k float32, words func(col s.Color))) ui.Element {
	var words func(col s.Color)
	loop := loops(period, func(p *ui.Painter, r ui.Rect, k float32) { fn(p, r, k, words) })
	return filled(text, func(p *ui.Painter, r ui.Rect, w func(col s.Color)) {
		words = w
		loop(p, r)
	})
}
