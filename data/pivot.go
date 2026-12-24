package data

import (
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/ui"
)

// Record is a value at a row and column.
type Record struct {
	Row, Col string
	Value    float64
}

// PivotOptions tune a Pivot.
type PivotOptions struct {
	// Total heads the sums; Format prints a value.
	Total, Format string
}

// pivotTable is records summed by row and column.
type pivotTable struct {
	rows, cols []string
	sums       map[[2]string]float64
}

// total sums row ("" all) over col ("" all).
func (p pivotTable) total(row, col string) float64 {
	sum := 0.0
	for _, r := range p.rows {
		for _, c := range p.cols {
			if (row == "" || r == row) && (col == "" || c == col) {
				sum += p.sums[[2]string{r, c}]
			}
		}
	}
	return sum
}

// Pivot sums records by row and column.
func Pivot[V ui.ListValue[Record]](label string, records V, o PivotOptions) ui.Element {
	name := who("Pivot", label)
	read := kit.List[Record](records)
	if label == "" || read == nil || len(ui.Untrack(read)) == 0 {
		panic(name + " needs records")
	}
	def(&o.Total, "Total")
	def(&o.Format, "%.0f")
	now := ui.NewMemoFunc(func() pivotTable {
		p := pivotTable{sums: map[[2]string]float64{}}
		for _, r := range read() {
			if r.Row == "" || r.Col == "" || !finite64(r.Value) {
				panic(name + " records need a row, a column and a finite value")
			}
			if !slices.Contains(p.rows, r.Row) {
				p.rows = append(p.rows, r.Row)
			}
			if !slices.Contains(p.cols, r.Col) {
				p.cols = append(p.cols, r.Col)
			}
			p.sums[[2]string{r.Row, r.Col}] += r.Value
		}
		return p
	}, nil)
	// Sums change in place; new rows or columns remake it.
	return table(label).Children(func() {
		ui.DynamicOn(func() string { return fmt.Sprintf("%q %q", now.Get().rows, now.Get().cols) }, func(string) {
			at := now.Peek()
			cols := []slot{{Column{Title: label}, 32}}
			for _, col := range at.cols {
				cols = append(cols, slot{Column: Column{Title: col, End: true}})
			}
			cols = append(cols, slot{Column: Column{Title: o.Total, End: true}})
			ui.Column().Style(filled).Children(func() {
				head(cols, nil)
				for r, row := range append(slices.Clone(at.rows), "") {
					line(cols, nil, func(col int) {
						cell := func() string {
							of := ""
							if col > 0 && col <= len(at.cols) {
								of = at.cols[col-1]
							}
							return fmt.Sprintf(o.Format, now.Get().total(row, of))
						}
						var text ui.Element
						switch {
						case col > 0:
							text = ui.Text(cell)
						case row == "":
							text = ui.Text(o.Total)
						default:
							text = ui.Text(row)
						}
						text.Style(single)
						if row == "" || col == len(cols)-1 {
							text.Style(bold)
						}
						kit.Arrive(text, kit.From{Fade: 1}, time.Duration(r+col)*25*time.Millisecond)
					}).Style(tinting)
				}
			})
		})
	})
}
