package chart

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// TreeDiagramOptions tune a TreeDiagram.
type TreeDiagramOptions struct {
	// Height of the chart; zero gives the default.
	Height float32
}

// branch is one TreeDiagram node, flattened in order.
type branch struct {
	name               string
	depth, top, parent int
	x                  float32
}

// tree is a TreeDiagram laid out.
type tree struct {
	axes
	nodes []branch
	// spots holds each node's place.
	spots sheet
}

var nodeBase = s.Of(s.Width(88), s.Height(28), s.Padding(0, 6), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center))

// TreeDiagram links nodes as boxes; at indexes nodes.
func TreeDiagram[R ui.ListValue[Node]](label string, roots R, at *ui.Signal[int], o TreeDiagramOptions) ui.Element {
	read := list[Node](roots)
	data := laid("TreeDiagram", label, at, func(d tree) int { return len(d.nodes) }, func() tree { return layTree(label, read()) })
	st := newStage(data, at, func(d tree) sheet { return d.spots })
	root := column()
	return root.Children(func() {
		plot(label, o.Height, sides(data), func(area ui.Element) {
			st.draw(area, func(p *ui.Painter, r ui.Rect, d tree, now scene) {
				half := now.t.Space(7) / 2
				for i, b := range d.nodes {
					if b.parent < 0 {
						continue
					}
					from, to := now.rows[b.parent], now.rows[i]
					x0, y0 := mc.X(r, float32(from[0])), mc.Y(r, float32(from[1]))+half
					x1, y1 := mc.X(r, float32(to[0])), mc.Y(r, float32(to[1]))-half
					var link ui.Path
					link.MoveTo(x0, y0).CubeTo(x0, (y0+y1)/2, x1, (y0+y1)/2, x1, y1)
					p.StrokePath(link.Trim(0, now.g), 1.5, s.Palette.Border)
				}
			})
			each(func() int { return len(data.Get().nodes) }, func(i int) { treeNode(root, st, i) })
		})
	})
}

// treeNode is the box of node i.
func treeNode(root ui.Element, st stage[tree], i int) {
	c, small := ui.Current(), kit.Rem(0.75)
	node := func() branch { return nth(st.data.Get().nodes, i) }
	name := func() string { return node().name }
	place := func() (float32, float32) {
		v := st.shown.row(i, 2)
		return float32(v[0]), float32(v[1])
	}
	anchor(place, s.Center, s.Center, func() {
		b := ui.Box().BaseStyle(nodeBase).Style(recolor, s.Radius(kit.Radius(1)), s.Overflow(s.Clip), s.BorderWidth(1), s.Dynamic(func() s.Attr {
			t, a := c.Theme(), st.at.Get()
			ink := tone(t, node().top)
			fill, strong := ink.Mix(t.Background, 0.8), ink.Mix(t.Background, 0.55)
			switch {
			case a == i:
				fill = strong
			case a >= 0:
				fill = fill.Alpha(0.5)
			}
			return s.Of(s.Background(fill), s.BorderColor(ink), s.Hover(s.Background(strong)))
		}))
		kit.Arrive(b, kit.From{Y: 8, Fade: 1}, time.Duration(ui.Untrack(node).depth)*90*time.Millisecond)
		part{root, st.at, "TreeDiagram"}.picks(b, fixed(i), name).Children(func() {
			ui.Text(name).Style(s.NoWrap(true), s.FontSize(small))
		})
	})
}

// layTree checks the nodes and places them.
func layTree(label string, roots []Node) tree {
	if label == "" || len(roots) == 0 {
		panic("chart: TreeDiagram needs a label and nodes")
	}
	var d tree
	leaves, deepest := 0, 0
	var lay func(ns []Node, depth, top, parent int) []float32
	lay = func(ns []Node, depth, top, parent int) []float32 {
		var xs []float32
		for i, n := range ns {
			if n.Name == "" {
				panic(fmt.Sprintf("chart: TreeDiagram %q nodes need names", label))
			}
			if depth == 0 {
				top = i
			}
			id := len(d.nodes)
			d.nodes = append(d.nodes, branch{name: n.Name, depth: depth, top: top, parent: parent})
			deepest = max(deepest, depth)
			if kids := lay(n.Children, depth+1, top, id); len(kids) > 0 {
				d.nodes[id].x = (kids[0] + kids[len(kids)-1]) / 2
			} else {
				d.nodes[id].x = float32(leaves) + 0.5
				leaves++
			}
			xs = append(xs, d.nodes[id].x)
		}
		return xs
	}
	lay(roots, 0, 0, -1)
	for _, b := range d.nodes {
		d.spots.rows = append(d.spots.rows, []float64{float64(b.x) / float64(leaves), 1 - (float64(b.depth)+0.5)/float64(deepest+1)})
	}
	return d
}
