package data

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ExpandTableOptions tune an ExpandTable.
type ExpandTableOptions struct {
	// Expand names an arrow; it takes the row.
	Expand string
	// Height scrolls the rows within it; zero shows them all.
	Height float32
}

// ExpandTable rows open a springing detail row.
func ExpandTable[T any, K comparable, V ui.ListValue[T]](label string, cols []Column, items V, key func(T) K, open *ui.Set[K], cell func(item T, col int), detail func(item T), o ExpandTableOptions) ui.Element {
	columns("ExpandTable", label, cols)
	name := who("ExpandTable", label)
	bad := name + " needs a row count, open rows, cells and details"
	if open == nil || cell == nil || detail == nil {
		panic(bad)
	}
	f := follow(name, bad, items, key, nil)
	def(&o.Expand, "Details for row %d")
	root := table(label)
	return root.Children(func() {
		head(slots(cols), gap(24))
		body(root, label, f, o.Height, func(it T) ui.Element {
			k := key(it)
			at, shown := f.place(k), func() bool { return open.Has(k) }
			return ui.Column().Style(filled).Children(func() {
				line(slots(cols), func() {
					arrow(func() string { return fmt.Sprintf(o.Expand, at()+1) }, shown, func() {
						open.Toggle(k)
						root.SetChanged()
						kit.Log("ExpandTable", "toggled", "index", f.index(k), "open", open.PeekHas(k))
					})
				}, func(col int) { cell(it, col) }).Style(tinting)
				ui.Show(shown, func() {
					ui.Column().BaseStyle(s.Padding(12, 12, 12, 48)).Style(filled, springing, s.Background(s.Palette.Surface)).
						Role(ui.RoleRow).Children(func() {
						ui.Column().Style(filled).Role(ui.RoleCell).Children(func() { detail(it) })
					})
				})
			})
		})
	})
}
