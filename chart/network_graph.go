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

// Edge links two nodes by index.
type Edge struct{ From, To int }

// NetworkGraphOptions tune a NetworkGraph.
type NetworkGraphOptions struct {
	// Height of the chart; zero gives the default.
	Height float32
}

// graph is a NetworkGraph's nodes and edges.
type graph struct {
	axes
	nodes []string
	edges []Edge
}

var graphName = s.Of(s.Margin(12, 0, 0, 0))

// NetworkGraph rings nodes joined by edges; nodes drag.
func NetworkGraph[N ui.ListValue[string], E ui.ListValue[Edge]](label string, nodes N, edges E, at *ui.Signal[int], o NetworkGraphOptions) ui.Element {
	names, links := list[string](nodes), list[Edge](edges)
	data := laid("NetworkGraph", label, at, func(d graph) int { return len(d.nodes) }, func() graph {
		d := graph{nodes: names(), edges: links()}
		named("NetworkGraph", label, d.nodes)
		n := len(d.nodes)
		for _, e := range d.edges {
			if e.From < 0 || e.From >= n || e.To < 0 || e.To >= n || e.From == e.To {
				panic(fmt.Sprintf("chart: NetworkGraph %q edges need two known nodes", label))
			}
		}
		return d
	})
	n := func() int { return len(data.Get().nodes) }
	pos := ui.NewSignalFunc(circled(ui.Untrack(n)), nil)
	// Another count of nodes starts a new ring.
	ui.Watch(n, func(n, _ int) {
		if n != len(pos.Peek()) {
			pos.Set(circled(n))
		}
	})
	g := grow()
	root := column()
	return root.Children(func() {
		plot(label, o.Height, sides(data), func(area ui.Element) {
			area.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				ps := pos.Peek()
				for _, e := range data.Peek().edges {
					ink := s.Palette.Border
					if at.Peek() == e.From || at.Peek() == e.To {
						ink = s.Palette.Accent
					}
					a, b := ps[e.From], ps[e.To]
					var line ui.Path
					line.MoveTo(mc.X(r, a.X), mc.Y(r, a.Y)).LineTo(mc.X(r, b.X), mc.Y(r, b.Y))
					p.StrokePath(line.Trim(0, g.Peek()), 1.5, ink)
				}
			}))
			ui.Effect(func() {
				data.Get()
				pos.Get()
				at.Get()
				g.Get()
				area.Repaint()
			})
			eachName(func() []string { return data.Get().nodes }, func(name string, i func() int) {
				graphNode(part{root, at, "NetworkGraph"}, area, pos, g, name, i)
			})
		})
	})
}

// circled sets n points on a ring.
func circled(n int) []ui.Point {
	out := make([]ui.Point, n)
	for i := range out {
		out[i].X, out[i].Y = mc.Polar(0.5, 0.5, 0.38*unit(n > 1), 2*math.Pi*float64(i)/float64(n))
	}
	return out
}

// graphNode is a dot that picks and drags.
func graphNode(on part, area ui.Element, pos *ui.Signal[[]ui.Point], g *ui.Animated, name string, i func() int) {
	small := kit.Rem(0.75)
	place := func() (x, y float32) {
		p := nth(pos.Get(), i())
		return p.X, p.Y
	}
	move := func(dx, dy float32) {
		next := append([]ui.Point(nil), pos.Peek()...)
		p := &next[i()]
		p.X, p.Y = max(0.04, min(0.96, p.X+dx)), max(0.04, min(0.96, p.Y+dy))
		pos.Set(next)
	}
	dropped := func() {
		sound.Play(sound.Drop)
		kit.Log("NetworkGraph", "moved", "index", i())
		on.root.SetChanged()
	}
	node := on.dot(i, kit.Space(4), g, place, func(t *ui.Theme) s.Color { return tone(t, max(i(), 0)) }, 0.4, func() string { return name })
	var last ui.Point
	held, moved := false, false
	node.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			held, moved, last = ev.Button == 0, false, ev.Window
		case ui.PointerMove:
			b := area.LayoutBounds()
			dx, dy := ev.Window.X-last.X, ev.Window.Y-last.Y
			if held && (dx != 0 || dy != 0) && b.W > 0 && b.H > 0 {
				move(dx/b.W, -dy/b.H)
				moved, last = true, ev.Window
			}
		case ui.PointerRelease, ui.PointerCancel:
			if held && moved {
				dropped()
			}
			held = false
		}
	})
	node.OnKey(func(k ui.KeyEvent) bool {
		// A key press ends what a drag left behind.
		moved = false
		step, ok := map[ui.Key]ui.Point{ui.KeyLeft: {X: -0.03}, ui.KeyRight: {X: 0.03}, ui.KeyUp: {Y: 0.03}, ui.KeyDown: {Y: -0.03}}[k.Key]
		if !ok || k.Mods != 0 {
			return false
		}
		move(step.X, step.Y)
		dropped()
		return true
	})
	node.OnClick(func() {
		if !moved {
			pick(on.root, on.at, i(), on.comp)
		}
	})
	anchor(place, s.Center, s.Start, func() {
		kit.Muted(name).BaseStyle(graphName).Style(s.NoWrap(true), s.FontSize(small), ui.LiveOpacity(g))
	})
}
