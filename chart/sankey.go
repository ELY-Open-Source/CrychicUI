package chart

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// Flow is a value moving between two nodes.
type Flow struct {
	From, To int
	Value    float64
}

// SankeyOptions tune a Sankey.
type SankeyOptions = LineOptions

// beside is a node's name, left of last nodes.
type beside struct {
	name string
	end  bool
}

// Sankey links nodes by flows as wide as their value.
func Sankey[N ui.ListValue[string], F ui.ListValue[Flow]](label string, nodes N, flows F, at *ui.Signal[int], o SankeyOptions) ui.Element {
	def(&o.Format, "%g")
	names, links := list[string](nodes), list[Flow](flows)
	return marked{comp: "Sankey", h: o.Height, under: ribbons, over: nodeNames}.show(label, at, func() board {
		nodes, flows := names(), links()
		in, out, layer, cols := layered(label, nodes, flows)
		n := len(nodes)
		const gap, nw = 0.05, 0.02
		total := make([]float64, cols)
		count := make([]int, cols)
		for i := range n {
			total[layer[i]] += max(in[i], out[i])
			count[layer[i]]++
		}
		k := 1.0
		tops := make([]float64, cols)
		for l := range cols {
			k = min(k, (1-gap*float64(count[l]-1))/max(total[l], 1e-9))
			tops[l] = 1
		}
		b := board{n: n, notes: nodes}
		for i, name := range nodes {
			l, size := layer[i], max(in[i], out[i])*k
			x0 := float32(float64(l) / float64(max(cols-1, 1)) * (1 - nw))
			y := mc.Span{Lo: float32(tops[l] - size), Hi: float32(tops[l])}
			tops[l] -= size + gap
			b.tags = append(b.tags, int(unit(l == cols-1)))
			b.bar(name, fmt.Sprintf("%s: "+o.Format, name, max(in[i], out[i])), i, i, mc.Span{Lo: x0, Hi: x0 + nw}, y, y.Mid())
		}
		for j, f := range flows {
			b.links = append(b.links, [2]int{f.From, f.To})
			// No node has an empty name.
			b.put(fmt.Sprint("\x00", j), f.Value*k)
		}
		return b
	})
}

// layered checks the flows and sorts nodes into columns.
func layered(label string, nodes []string, flows []Flow) (in, out []float64, layer []int, cols int) {
	named("Sankey", label, nodes)
	n := len(nodes)
	if len(flows) == 0 {
		panic(fmt.Sprintf("chart: Sankey %q needs flows", label))
	}
	in, out, layer = make([]float64, n), make([]float64, n), make([]int, n)
	next, deg := make([][]int, n), make([]int, n)
	for _, f := range flows {
		finite("Sankey", label, f.Value)
		if f.From < 0 || f.From >= n || f.To < 0 || f.To >= n || f.From == f.To || f.Value <= 0 {
			panic(fmt.Sprintf("chart: Sankey %q flows need two known nodes and a value above zero", label))
		}
		out[f.From] += f.Value
		in[f.To] += f.Value
		next[f.From] = append(next[f.From], f.To)
		deg[f.To]++
	}
	var queue []int
	for i := range n {
		if deg[i] == 0 {
			queue = append(queue, i)
		}
	}
	for range n {
		if len(queue) == 0 {
			panic(fmt.Sprintf("chart: Sankey %q flows must not loop", label))
		}
		i := queue[0]
		queue = queue[1:]
		cols = max(cols, layer[i]+1)
		for _, j := range next[i] {
			layer[j] = max(layer[j], layer[i]+1)
			if deg[j]--; deg[j] == 0 {
				queue = append(queue, j)
			}
		}
	}
	return in, out, layer, cols
}

// ribbons draws the flows between the nodes.
func ribbons(p *ui.Painter, r ui.Rect, b board, now scene) {
	from, to := make([]float64, b.n), make([]float64, b.n)
	for j, l := range b.links {
		w, a0, z0 := now.rows[b.n+j][0], now.rows[l[0]], now.rows[l[1]]
		s0, t0 := a0[3]-from[l[0]], z0[3]-to[l[1]]
		from[l[0]] += w
		to[l[1]] += w
		x1, x2 := mc.X(r, float32(a0[1])), mc.X(r, float32(z0[0]))
		mid := (x1 + x2) / 2
		a, z := mc.Y(r, float32(s0)), mc.Y(r, float32(t0))
		a2, z2 := mc.Y(r, float32(s0-w)), mc.Y(r, float32(t0-w))
		var ribbon ui.Path
		ribbon.MoveTo(x1, a).CubeTo(mid, a, mid, z, x2, z).LineTo(x2, z2).CubeTo(mid, z2, mid, a2, x1, a2).Close()
		alpha := float32(0.28)
		if now.at == l[0] || now.at == l[1] {
			alpha = 0.55
		}
		p.FillPath(&ribbon, tone(now.t, l[0]).Alpha(alpha*now.g))
	}
}

// nodeNames sets each node's name beside it.
func nodeNames(_ ui.Element, st stage[board]) {
	small := kit.Rem(0.75)
	ui.For(func() []beside {
		b := st.data.Get()
		out := make([]beside, b.n)
		for i, n := range b.notes {
			out[i] = beside{n, b.tags[i] == 1}
		}
		return out
	}, func(n beside) string { return n.name }, func(n beside) {
		h, side, off := s.Start, 1, 0.01
		if n.end {
			h, side, off = s.End, 0, -0.01
		}
		anchor(func() (float32, float32) {
			b := st.data.Get()
			for i, o := range b.notes {
				if o == n.name {
					return float32(b.places.rows[i][side] + off), float32(b.places.rows[i][4])
				}
			}
			return 0, 0
		}, h, s.Center, func() { kit.Muted(n.name).Style(s.NoWrap(true), s.FontSize(small)) })
	})
}
