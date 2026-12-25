package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// a11yTables show rows under columns; true where column heads show.
var a11yTables = map[string]bool{
	"data/DataTable": true, "data/SelectTable": true, "data/ExpandTable": true, "data/EditTable": true,
	"data/TreeTable": true, "data/CompareTable": true, "data/DiffTable": true, "data/PinnedTable": true,
	"data/HeatTable": true, "data/Matrix": true, "data/Pivot": true, "data/Paginated": true,
	"data/CSVPreview": true, "content/PropTable": true, "marketing/VersusTable": true,
	"marketing/PlanCompare": true, "devtools/QueryResult": true, "data/EmptyTable": true, "data/Spreadsheet": true,
	// Name-value rows and sums have no column heads.
	"data/KVTable": false, "data/TotalsRow": false, "desktop/TaskManager": false,
}

func a11yRoleCounts(p *a11yPage) map[ui.AccessRole]int {
	n := map[ui.AccessRole]int{}
	for _, a := range p.tt.AccessAll() {
		n[a.Role]++
	}
	return n
}

func a11yCheckTable(n map[ui.AccessRole]int, listed, rows, heads bool, report func(string, ...any)) {
	told := n[ui.RoleTable]+n[ui.RoleGrid] > 0
	switch {
	case !told && listed:
		report("no element of role table or grid")
	case !told:
		report("reports rows or cells outside any table or grid")
	}
	if rows && (n[ui.RoleRow] == 0 || n[ui.RoleCell] == 0) || !listed && told && n[ui.RoleRow] > 0 && n[ui.RoleCell] == 0 {
		report("rows %d, cells %d; it needs both", n[ui.RoleRow], n[ui.RoleCell])
	}
	if heads && n[ui.RoleColumnHeader]+n[ui.RoleRowHeader] == 0 {
		report("no column header or row header")
	}
}

// Tables report table, header, row and cell.
func TestA11yTables(t *testing.T) {
	for name := range a11yTables {
		a11yListed(t, name)
	}
	pick := func(e Entry) bool {
		if _, ok := a11yTables[e.Category+"/"+e.Name]; ok {
			return true
		}
		p := a11yOpen(t, e)
		defer p.tt.Close()
		n := a11yRoleCounts(p)
		return n[ui.RoleRow]+n[ui.RoleCell]+n[ui.RoleColumnHeader]+n[ui.RoleRowHeader] > 0
	}
	a11yEach(t, pick, func(t *testing.T, e Entry) {
		heads, listed := a11yTables[e.Category+"/"+e.Name]
		// An empty table has its heads and no rows.
		a11yCheckTable(a11yRoleCounts(a11yOpen(t, e)), listed, listed && e.Name != "EmptyTable", heads, a11yReport(t, e))
	})
}
