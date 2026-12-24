package data

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Mark is a row and a column of a Matrix.
type Mark struct{ Row, Col string }

// MatrixOptions tune a Matrix.
type MatrixOptions struct {
	// Mark names a check; it takes the row and column.
	Mark string
}

// Matrix marks row and column pairs with checks.
func Matrix(label string, rows, cols []string, marks *ui.Set[Mark], o MatrixOptions) ui.Element {
	if label == "" || len(rows) == 0 || len(cols) == 0 || marks == nil {
		panic(who("Matrix", label) + " needs rows, columns and marks")
	}
	unique("Matrix", label, rows, same)
	unique("Matrix", label, cols, same)
	def(&o.Mark, "%s, %s")
	root := table(label)
	return root.Children(func() {
		headed(cols)
		for r, name := range rows {
			ui.Box().BaseStyle(across, s.Padding(8, 12)).Style(filled, tinting).Role(ui.RoleRow).Children(func() {
				ui.Text(name).Style(s.Width(kit.Space(28)), kept, single)
				for i, col := range cols {
					at := Mark{name, col}
					ui.Row().BaseStyle(across, s.Justify(s.Center)).Style(rest).Role(ui.RoleCell).Children(func() {
						checkbox(fmt.Sprintf(o.Mark, name, col), func() bool { return marks.Has(at) }, nil, func() {
							marks.Toggle(at)
							root.SetChanged()
							kit.Log("Matrix", "marked", "row", r, "column", i, "on", marks.PeekHas(at))
						})
					})
				}
			})
		}
	})
}
