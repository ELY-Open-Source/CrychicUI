package data

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DataTableOptions tune a DataTable; nil state turns a feature off.
type DataTableOptions[K comparable] struct {
	// Empty shows while there are no rows.
	Empty string
	// Height of the table; zero lets the parent decide.
	Height float32
	// Sort is set by header clicks.
	Sort *ui.Signal[ui.SortOrder]
	// Layout holds the columns' order and widths, to save.
	Layout *ui.Signal[ui.TableLayout]
	// Rows are the rows chosen.
	Rows *ui.Set[K]
	// Cells are the columns chosen; they need Rows.
	Cells *ui.Signal[ui.ColumnRange]
}

// DataTable sorts on header clicks; caller orders rows.
func DataTable[T any, K comparable, V ui.ListValue[T]](label string, items V, key func(T) K, cols []ui.TableColumn, cell func(item T, col int), o DataTableOptions[K]) ui.Element {
	name := who("DataTable", label)
	if label == "" || len(cols) == 0 {
		panic(name + " needs columns")
	}
	for _, col := range cols {
		checkColumn("DataTable", label, col.Title, col.Width)
	}
	if cell == nil {
		panic(name + " needs a row count and cells")
	}
	if o.Cells != nil && o.Rows == nil {
		panic(fmt.Sprintf("data: DataTable %q Cells requires Rows", label))
	}
	checkHeight(o.Height)
	f := follow(name, name+" needs a row count and cells", items, key, nil)
	def(&o.Empty, "No rows")
	root := frame(label)
	if o.Height > 0 {
		root.Style(s.Height(o.Height))
	}
	return root.Children(func() {
		t := ui.Table(f.all, key, cols, cell).Label(label)
		t.Style(filled, s.Grow(1), s.MinHeight(0))
		if o.Sort != nil {
			own, sync := edits(o.Sort, func(a, b ui.SortOrder) bool { return a == b }, func(now ui.SortOrder) {
				sound.Play(sound.Tick)
				at := slices.IndexFunc(cols, func(c ui.TableColumn) bool { return c.ID == now.Column || c.ID == "" && c.Title == now.Column })
				kit.Log("DataTable", "sorted", "column", at, "descending", now.Descending)
			})
			t.Sort(own).OnChange(sync)
		}
		if o.Layout != nil {
			own, sync := edits(o.Layout, ui.TableLayout.Equal, func(ui.TableLayout) { kit.Log("DataTable", "arranged") })
			t.Columns(own).OnChange(sync)
		}
		if o.Rows != nil {
			t.SelectMany(o.Rows)
		}
		if o.Cells != nil {
			t.CellSelect(o.Cells)
		}
		// One click may change rows, then cells: report it once.
		edited := ui.NewSignal(0)
		t.OnChange(func() { edited.Set(edited.Peek() + 1) })
		ui.Watch(edited.Get, func(int, int) { root.SetChanged() })
		ui.Show(func() bool { return len(f.all()) == 0 }, func() {
			kit.Muted(o.Empty).Style(s.Padding(kit.Space(3)))
		})
	})
}

// edits copies state privately; sync writes user changes back.
func edits[T any](state *ui.Signal[T], equal func(a, b T) bool, told func(T)) (own *ui.Signal[T], sync func()) {
	own = ui.NewSignalFunc(state.Peek(), nil)
	// Nil, as a map changed in place equals itself.
	ui.WatchFunc(state.Get, func(v, _ T) { own.Set(v) }, nil)
	return own, func() {
		if v := own.Peek(); !equal(v, state.Peek()) {
			state.Set(v)
			told(v)
		}
	}
}
