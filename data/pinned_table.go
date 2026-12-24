package data

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PinnedTable fixes the first column; the rest scroll sideways.
func PinnedTable[T any, K comparable, V ui.ListValue[T]](label string, cols []Column, items V, key func(T) K, cell func(item T, col int)) ui.Element {
	columns("PinnedTable", label, cols)
	name := who("PinnedTable", label)
	bad := name + " needs two columns, a row count and cells"
	if len(cols) < 2 || cell == nil {
		panic(bad)
	}
	for _, col := range cols {
		if col.Width == 0 {
			panic(name + " columns need widths")
		}
	}
	f := follow(name, bad, items, key, nil)
	high := s.Height(kit.Space(10))
	part := func(cs []Column, first int) {
		head(slots(cs), nil).Style(high)
		f.rows(func(it T) { line(slots(cs), nil, func(i int) { cell(it, first+i) }).Style(tinting, high) })
	}
	return ui.Box().Style(filled, edge, rounded(1), s.Overflow(s.Clip), s.Direction(s.Horizontal), s.Align(s.Start)).
		Role(ui.RoleGroup).Label(label).Children(func() {
		table(cols[0].Title).Style(s.Width(s.Auto), kept, s.BorderWidth(0, 1, 0, 0), s.Radius(0)).Children(func() { part(cols[:1], 0) })
		ui.ScrollView().Style(s.Overflow(s.ScrollX), s.Direction(s.Horizontal), rest).Focusable().FocusRingOffset(-2).Label(label).Children(func() {
			ui.Column().Style(kept).Role(ui.RoleTable).Label(label).Children(func() { part(cols[1:], 1) })
		})
	})
}
