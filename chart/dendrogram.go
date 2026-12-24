package chart

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// Join merges A and B into cluster n+k.
type Join struct {
	A, B   int
	Height float64
}

// DendrogramOptions tune a Dendrogram.
type DendrogramOptions struct {
	// Height of the chart; zero gives the default.
	Height float32
}

// Dendrogram draws cluster joins; at picks a leaf.
func Dendrogram[L ui.ListValue[string], J ui.ListValue[Join]](label string, leaves L, joins J, at *ui.Signal[int], o DendrogramOptions) ui.Element {
	readLeaves, readJoins := list[string](leaves), list[Join](joins)
	return marked{comp: "Dendrogram", h: o.Height, dim: 0.35,
		under: func(p *ui.Painter, r ui.Rect, b board, now scene) {
			grid(p, r, b.axes)
			for k, j := range b.links {
				at := func(id int) (x, y float32) {
					return mc.X(r, float32(now.rows[id][0])), mc.Y(r, float32(now.rows[id][1]))
				}
				xa, ya := at(j[0])
				xb, yb := at(j[1])
				_, yj := at(b.n + k)
				var elbow ui.Path
				elbow.MoveTo(xa, ya).LineTo(xa, yj).LineTo(xb, yj).LineTo(xb, yb)
				p.StrokePath(elbow.Trim(0, now.g), 1.5, tone(now.t, 0))
			}
		},
	}.show(label, at, func() board {
		leaves, joins := readLeaves(), readJoins()
		named("Dendrogram", label, leaves)
		n := len(leaves)
		if n < 2 || len(joins) != n-1 {
			panic(fmt.Sprintf("chart: Dendrogram %q needs two leaves and one join fewer", label))
		}
		heights := make([]float64, 2*n-1)
		used := make([]bool, 2*n-1)
		for k, j := range joins {
			finite("Dendrogram", label, j.Height)
			for _, id := range []int{j.A, j.B} {
				if id < 0 || id >= n+k || used[id] || j.Height < heights[id] {
					panic(fmt.Sprintf("chart: Dendrogram %q joins take each earlier cluster once, no lower", label))
				}
				used[id] = true
			}
			heights[n+k] = j.Height
		}
		xs := make([]float32, 2*n-1)
		slot := 0
		var walk func(id int)
		walk = func(id int) {
			if id < n {
				xs[id] = (float32(slot) + 0.5) / float32(n)
				slot++
				return
			}
			j := joins[id-n]
			walk(j.A)
			walk(j.B)
			xs[id] = (xs[j.A] + xs[j.B]) / 2
		}
		walk(2*n - 2)
		top := heights[2*n-2]
		if top == 0 {
			top = 1
		}
		b := board{n: n}
		y := mc.NewLinear(0, top).Nice(4)
		b.left = y.Ticks(4)
		for i, name := range leaves {
			b.bottom = append(b.bottom, mc.Tick{At: xs[i], Label: name})
			b.dot(fmt.Sprint(i), name, i, 0, xs[i], 0, 3)
		}
		for k, j := range joins {
			b.links = append(b.links, [2]int{j.A, j.B})
			b.put(fmt.Sprint(n+k), float64(xs[n+k]), float64(y.At(j.Height)))
		}
		return b
	})
}
