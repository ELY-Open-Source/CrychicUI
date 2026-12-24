package chart

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// TreemapOptions tune a Treemap.
type TreemapOptions = LineOptions

// cell is one Treemap node, flattened in order.
type cell struct {
	name       string
	value      float64
	depth, top int
	kids       []int
}

// cellMap is a Treemap's cells and its top ones.
type cellMap struct {
	axes
	cells []cell
	tops  []int
	// vs holds the values, one row a cell.
	vs sheet
}

var cellBase = s.Of(s.Padding(4))

// Treemap nests rectangles by value; at indexes nodes.
func Treemap[R ui.ListValue[Node]](label string, roots R, at *ui.Signal[int], o TreemapOptions) ui.Element {
	def(&o.Format, "%g")
	read := list[Node](roots)
	data := laid("Treemap", label, at, func(d cellMap) int { return len(d.cells) }, func() cellMap { return layCells(label, read()) })
	st := newStage(data, at, func(d cellMap) sheet { return d.vs })
	c, small := ui.Current(), kit.Rem(0.8)
	root := column()
	return root.Children(func() {
		plot(label, o.Height, sides(data), func(area ui.Element) {
			size := area.Size()
			// Head room holds a parent's name.
			boxes := ui.NewMemoFunc(func() [][2]mc.Span {
				d, now := st.get(c.Theme())
				frac := func(px, whole float32) float32 {
					if whole <= 0 {
						return 0
					}
					return px / whole
				}
				pad, head, box := now.t.Space(1), now.t.Rem(0.8)*1.4+now.t.Space(2), size.Get()
				return d.nest(now, frac(pad, box.Width), frac(pad, box.Height), frac(head, box.Height))
			}, nil)
			each(func() int { return len(data.Get().cells) }, func(i int) {
				cl := func() cell { return nth(data.Get().cells, i) }
				b := part{root, at, "Treemap"}.mark(fixed(i), func() (x, y mc.Span) {
					at := nth(boxes.Get(), i)
					return at[0], at[1]
				}, func(t *ui.Theme) s.Color {
					if len(cl().kids) > 0 {
						return tone(t, cl().top).Mix(t.Background, 0.75)
					}
					return tone(t, cl().top).Mix(t.Background, 0.15*float32(cl().depth))
				}, func() string { return fmt.Sprintf("%s: "+o.Format, cl().name, cl().value) })
				b.BaseStyle(cellBase).Style(s.Overflow(s.Clip)).Children(func() {
					ui.Text(func() string { return cl().name }).Style(s.FontSize(small), s.FontWeight(s.Bold), s.NoWrap(true), s.TextColor(func() s.Color {
						if len(cl().kids) > 0 {
							return s.Palette.Text
						}
						return s.Palette.AccentText
					}))
				})
			})
		})
	})
}

// layCells checks the nodes and flattens them.
func layCells(label string, roots []Node) cellMap {
	if label == "" || len(roots) == 0 {
		panic("chart: Treemap needs a label and nodes")
	}
	var d cellMap
	var add func(ns []Node, depth, top int) []int
	add = func(ns []Node, depth, top int) []int {
		var ids []int
		for i, n := range ns {
			if depth == 0 {
				top = i
			}
			finite("Treemap", label, n.Value)
			if n.Name == "" {
				panic(fmt.Sprintf("chart: Treemap %q nodes need names", label))
			}
			id := len(d.cells)
			d.cells = append(d.cells, cell{name: n.Name, depth: depth, top: top})
			kids := add(n.Children, depth+1, top)
			v := n.Value
			if len(kids) > 0 {
				v = 0
				for _, k := range kids {
					v += d.cells[k].value
				}
			}
			if v <= 0 {
				panic(fmt.Sprintf("chart: Treemap %q leaves need values above zero", label))
			}
			d.cells[id].value, d.cells[id].kids = v, kids
			ids = append(ids, id)
		}
		return ids
	}
	d.tops = add(roots, 0, 0)
	for _, cl := range d.cells {
		d.vs.rows = append(d.vs.rows, []float64{cl.value})
	}
	return d
}

// nest tiles the cells as shown now, children inside parents.
func (d cellMap) nest(now scene, padX, padY, head float32) [][2]mc.Span {
	boxes := make([][2]mc.Span, len(d.cells))
	var lay func(ids []int, x, y mc.Span)
	lay = func(ids []int, x, y mc.Span) {
		part := make([]float64, len(ids))
		for j, id := range ids {
			part[j] = now.rows[id][0]
		}
		for j, tl := range squarify(part) {
			id := ids[j]
			bx := mc.Span{Lo: x.Lo + tl[0].Lo*(x.Hi-x.Lo), Hi: x.Lo + tl[0].Hi*(x.Hi-x.Lo)}
			by := mc.Span{Lo: y.Lo + tl[1].Lo*(y.Hi-y.Lo), Hi: y.Lo + tl[1].Hi*(y.Hi-y.Lo)}
			boxes[id] = [2]mc.Span{{Lo: bx.Lo * now.g, Hi: bx.Hi * now.g}, by}
			if kids := d.cells[id].kids; len(kids) > 0 {
				ix, iy := mc.Span{Lo: bx.Lo + padX, Hi: bx.Hi - padX}, mc.Span{Lo: by.Lo + padY, Hi: by.Hi - head}
				ix.Hi, iy.Hi = max(ix.Hi, ix.Lo), max(iy.Hi, iy.Lo)
				lay(kids, ix, iy)
			}
		}
	}
	lay(d.tops, mc.Span{Hi: 1}, mc.Span{Hi: 1})
	return boxes
}
