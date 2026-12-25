package data

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// EditTableOptions tune an EditTable.
type EditTableOptions struct {
	// Edit takes the column and row number.
	Edit string
	// Height scrolls the rows within it; zero shows them all.
	Height float32
}

// EditTable edits cells in place; at is zero while idle.
func EditTable(label string, cols []Column, rows *ui.Signal[[]Line], at *ui.Signal[Cell], o EditTableOptions) ui.Element {
	columns("EditTable", label, cols)
	name := who("EditTable", label)
	bad := name + " needs a cell in the table or -1, -1"
	if rows == nil || at == nil {
		panic(bad)
	}
	f := owned(name, bad, rows, lineID, func(all []Line) {
		for _, r := range all {
			if len(r.Cells) != len(cols) {
				panic(name + " rows need a cell per column")
			}
		}
	})
	needs(bad, func() bool {
		now := at.Get()
		_, ok := f.places()[now.Row]
		return now == Cell{} || ok && valid(now.Col, len(cols))
	})
	def(&o.Edit, "Edit %s, row %d")
	root := table(label)
	idle := func() {
		at.Set(Cell{})
		root.SetChanged()
	}
	return root.Children(func() {
		head(slots(cols), nil)
		body(root, label, f, o.Height, func(l Line) ui.Element {
			place := f.place(l.ID)
			return line(slots(cols), nil, func(col int) {
				here := Cell{l.ID, col}
				ui.Show(func() bool { return at.Get() == here }, func() {
					draft := ui.NewSignal(l.Cells[col])
					in := ui.TextInput(draft)
					in.OnSubmit(func() {
						rows.Set(written(rows.Peek(), here, draft.Peek()))
						idle()
						sound.Play(sound.Success)
						kit.Log("EditTable", "saved", "row", f.index(l.ID), "column", col)
					})
					in.Label(cols[col].Title).Style(filled).AutoFocus().OnShortcut(0, ui.KeyEscape, func() {
						idle()
						kit.Log("EditTable", "cancelled")
					})
				}, func() {
					side := s.Start
					if cols[col].End {
						side = s.End
					}
					ui.ButtonBase().BaseStyle(across, s.Padding(4, 0)).Style(filled, tinting, s.Justify(side), rounded(0.5)).
						Label(func() string { return fmt.Sprintf(o.Edit, cols[col].Title, place()+1) }).
						OnClick(func() {
							at.Set(here)
							root.SetChanged()
							kit.Log("EditTable", "editing", "row", f.index(l.ID), "column", col)
						}).Children(func() { ui.Text(l.Cells[col]).Style(single) })
				})
			}).Style(tinting)
		})
	})
}
