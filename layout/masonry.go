package layout

import (
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Masonry puts each item in the shortest of n columns.
func Masonry[T any, K comparable, V ui.ListValue[T]](columns func() int, items V, key func(T) K, item func(T)) ui.Element {
	need("Masonry", "columns", columns)
	need("Masonry", "items", items)
	need("Masonry", "item", item)
	gap, read := kit.Space(3), kit.List[T](items)
	root := ui.Box().Style(s.Width(s.Fill))
	m := &shortest[K]{boxes: map[K]ui.Element{}}
	ui.Effect(func() {
		n := columns()
		if n < 1 {
			panic("layout: Masonry needs a column")
		}
		m.sums, m.gap = make([]float32, n), gap()
		root.Relayout()
	})
	return root.Placer(m).Children(func() {
		each("Masonry", func() []T {
			all := read()
			m.order = m.order[:0]
			for _, it := range all {
				m.order = append(m.order, key(it))
			}
			root.Relayout()
			return all
		}, key, func(it T) {
			k := key(it)
			b := ui.Box().Style(ui.Animate(&ui.Transition{Animation: brisk, Position: true})).Children(func() { item(it) })
			m.boxes[k] = b
			ui.OnCleanup(func() {
				if m.boxes[k] == b {
					delete(m.boxes, k)
				}
			})
		})
	})
}

// shortest places boxes, each in the shortest column.
type shortest[K comparable] struct {
	gap, height float32
	sums        []float32
	order       []K
	boxes       map[K]ui.Element
}

func (m *shortest[K]) ContentSize() (w, h float32) { return 0, m.height }

func (m *shortest[K]) Place(w, _ float32) {
	n := float32(len(m.sums))
	each := max(0, (w-m.gap*(n-1))/n)
	clear(m.sums)
	for _, k := range m.order {
		_, h := m.boxes[k].MeasureWithin(each, 1e30)
		j := slices.Index(m.sums, slices.Min(m.sums))
		m.boxes[k].Place(float32(j)*(each+m.gap), m.sums[j], each, h)
		m.sums[j] += h + m.gap
	}
	m.height = max(0, slices.Max(m.sums)-m.gap)
}
