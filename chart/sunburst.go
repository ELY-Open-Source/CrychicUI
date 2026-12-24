package chart

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// Node is a named share; children sum up.
type Node struct {
	Name     string
	Value    float64
	Children []Node
}

// SunburstOptions tune a Sunburst.
type SunburstOptions = PieOptions

// arcPart is one node's ring and value.
type arcPart struct {
	name       string
	depth, top int
	value      float64
}

// burst is a tree laid out as rings.
type burst struct {
	parts   []arcPart
	deepest int
	total   float64
	// ends holds each part's start and end angle.
	ends sheet
}

// Sunburst rings nested shares; at indexes nodes in order.
func Sunburst[R ui.ListValue[Node]](label string, roots R, at *ui.Signal[int], o SunburstOptions) ui.Element {
	def(&o.Format, "%g")
	read := list[Node](roots)
	count := func(d burst) int { return len(d.parts) }
	data := laid("Sunburst", label, at, count, func() burst { return layBurst(label, read()) })
	ring := func(d burst, now scene, depth int) (lo, hi float32) {
		hole := now.w * 0.12
		width := (now.w/2 - now.t.Space(1) - hole) / float32(d.deepest+1)
		return hole + width*float32(depth), hole + width*float32(depth+1) - 1
	}
	root := ui.Column().BaseStyle(wheelStack)
	return root.Children(func() {
		wheel[burst]{label: label, comp: "Sunburst", n: count, w: side("Sunburst", label, o.Size, 56),
			st: newStage(data, at, func(d burst) sheet { return d.ends }),
			hit: func(d burst, now scene, x, y float32) int {
				r, a := radius(x, y), turn(x, y)
				for i, v := range now.rows {
					if lo, hi := ring(d, now, d.parts[i].depth); r >= lo && r <= hi && a >= v[0]*float64(now.g) && a < v[1]*float64(now.g) {
						return i
					}
				}
				return -1
			},
			describe: func(d burst, i int) string {
				pt := d.parts[i]
				return fmt.Sprintf("%s: "+o.Format+" (%.0f%%)", pt.name, pt.value, 100*pt.value/d.total)
			},
			draw: func(p *ui.Painter, r ui.Rect, d burst, now scene) {
				for i, v := range now.rows {
					pt := d.parts[i]
					lo, hi := ring(d, now, pt.depth)
					ink := tone(now.t, pt.top).Mix(now.t.Background, 0.25*float32(pt.depth))
					arc := mc.Slice{Start: v[0] * float64(now.g), End: v[1] * float64(now.g), Pad: 0.01}
					p.FillPath(mc.Sector(r.X+r.W/2, r.Y+r.H/2, lo, hi, arc), now.lit(now.faded(ink, i, 0.45), i))
				}
			},
		}.build(root)
	})
}

// layBurst checks the nodes and gives each its angles.
func layBurst(label string, roots []Node) burst {
	var d burst
	var weigh func(n Node) float64
	weigh = func(n Node) float64 {
		if n.Name == "" || math.IsNaN(n.Value) || math.IsInf(n.Value, 0) || n.Value < 0 {
			panic(fmt.Sprintf("chart: Sunburst %q nodes need names and finite values of zero or more", label))
		}
		if len(n.Children) == 0 {
			return n.Value
		}
		sum := 0.0
		for _, k := range n.Children {
			sum += weigh(k)
		}
		return sum
	}
	for _, n := range roots {
		d.total += weigh(n)
	}
	if label == "" || d.total == 0 {
		panic(fmt.Sprintf("chart: Sunburst %q needs nodes with value", label))
	}
	var lay func(ns []Node, depth, top int, from float64)
	lay = func(ns []Node, depth, top int, from float64) {
		for i, n := range ns {
			if depth == 0 {
				top = i
			}
			v := weigh(n)
			span := 2 * math.Pi * v / d.total
			d.parts = append(d.parts, arcPart{n.Name, depth, top, v})
			d.ends.rows = append(d.ends.rows, []float64{from, from + span})
			d.deepest = max(d.deepest, depth)
			lay(n.Children, depth+1, top, from)
			from += span
		}
	}
	lay(roots, 0, 0, 0)
	return d
}
