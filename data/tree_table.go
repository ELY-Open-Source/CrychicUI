package data

import (
	"fmt"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TreeRow is cells with nested rows.
type TreeRow struct {
	ID       string
	Cells    []string
	Children []TreeRow
}

// TreeTableOptions tune a TreeTable.
type TreeTableOptions struct {
	// Expand takes the row's first cell.
	Expand string
	// Height scrolls the rows within it; zero shows them all.
	Height float32
}

// shownRow is a row in view, with its depth.
type shownRow struct {
	row   TreeRow
	depth int
}

// TreeTable is an outline table; open holds row IDs.
func TreeTable[V ui.ListValue[TreeRow]](label string, cols []Column, rows V, open *ui.Set[string], o TreeTableOptions) ui.Element {
	columns("TreeTable", label, cols)
	name := who("TreeTable", label)
	bad := name + " needs open rows"
	read := kit.List[TreeRow](rows)
	if read == nil || open == nil {
		panic(bad)
	}
	def(&o.Expand, "Expand %s")
	var check func(rs []TreeRow)
	check = func(rs []TreeRow) {
		seen := map[string]bool{}
		for _, r := range rs {
			first := ""
			if len(r.Cells) == len(cols) {
				first = r.Cells[0]
			}
			if first == "" || strings.Contains(first, "/") || seen[first] {
				panic(name + " rows need a cell per column and unique first cells without /")
			}
			seen[first] = true
			check(r.Children)
		}
	}
	checked := ui.NewMemoFunc(func() []TreeRow {
		now := read()
		check(now)
		allIDs(name, now, func(r TreeRow) string { return r.ID }, func(r TreeRow) []TreeRow { return r.Children })
		return now
	}, nil)
	shown := func() []shownRow {
		var out []shownRow
		var walk func(rs []TreeRow, depth int)
		walk = func(rs []TreeRow, depth int) {
			for _, r := range rs {
				out = append(out, shownRow{r, depth})
				if open.Has(r.ID) {
					walk(r.Children, depth+1)
				}
			}
		}
		walk(checked.Get(), 0)
		return out
	}
	f := follow(name, bad, shown, func(r shownRow) string { return r.row.ID }, nil)
	root := table(label)
	return root.Children(func() {
		head(slots(cols), nil)
		body(root, label, f, o.Height, func(r shownRow) ui.Element {
			id := r.row.ID
			return line(slots(cols), nil, func(col int) {
				if col > 0 {
					ui.Text(r.row.Cells[col]).Style(single)
					return
				}
				ui.Box().BaseStyle(s.Width(16 * float32(r.depth))).Style(kept)
				if len(r.row.Children) == 0 {
					ui.Box().BaseStyle(s.Width(24)).Style(kept)
				} else {
					arrow(fmt.Sprintf(o.Expand, r.row.Cells[0]), func() bool { return open.Has(id) }, func() {
						open.Toggle(id)
						root.SetChanged()
						kit.Log("TreeTable", "toggled", "depth", r.depth, "open", open.PeekHas(id))
					})
				}
				ui.Text(r.row.Cells[0]).Style(single)
			}).Style(tinting)
		})
	})
}
