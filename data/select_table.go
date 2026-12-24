package data

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SelectTableOptions tune a SelectTable.
type SelectTableOptions struct {
	// All names the header check; Row takes the number.
	All, Row string
	// Height scrolls the rows within it; zero shows them all.
	Height float32
}

// SelectTable is a table with row checks.
func SelectTable[T any, K comparable, V ui.ListValue[T]](label string, cols []Column, items V, key func(T) K, chosen *ui.Set[K], cell func(item T, col int), o SelectTableOptions) ui.Element {
	columns("SelectTable", label, cols)
	name := who("SelectTable", label)
	bad := name + " needs a row count, a selection and cells"
	if chosen == nil || cell == nil {
		panic(bad)
	}
	f := follow(name, bad, items, key, nil)
	def(&o.All, "Select all")
	def(&o.Row, "Select row %d")
	root := frame(label)
	changed := func(event string, args ...any) {
		root.SetChanged()
		kit.Log("SelectTable", event, args...)
	}
	count := ui.NewMemo(func() int {
		n := 0
		for _, it := range f.all() {
			if chosen.Has(key(it)) {
				n++
			}
		}
		return n
	})
	all := func() bool { return count.Get() > 0 && count.Get() == len(f.all()) }
	return root.Children(func() {
		head(slots(cols), func() {
			checkbox(o.All, all, func() bool { return count.Get() > 0 && count.Get() < len(f.all()) }, func() {
				on := !ui.Untrack(all)
				rows := ui.Untrack(f.all)
				for _, it := range rows {
					chosen.Set(key(it), on)
				}
				changed("all", "on", on)
			})
		})
		body(root, label, f, o.Height, func(it T) ui.Element {
			k := key(it)
			at, on := f.place(k), func() bool { return chosen.Has(k) }
			return line(slots(cols), func() {
				checkbox(func() string { return fmt.Sprintf(o.Row, at()+1) }, on, nil, func() {
					chosen.Toggle(k)
					changed("row", "index", f.index(k), "on", chosen.PeekHas(k))
				})
			}, func(col int) { cell(it, col) }).Style(tinting, s.When(on, selected))
		})
	})
}
