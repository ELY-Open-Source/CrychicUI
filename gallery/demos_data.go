package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/data"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var dataEntries = []Entry{
	{656, "DataTable", "data", "Header clicks sort; the arrow turns.", demoDataTable},
	{657, "SelectTable", "data", "Row checks and a header check.", demoSelectTable},
	{658, "ExpandTable", "data", "Rows open a springing detail.", demoExpandTable},
	{659, "EditTable", "data", "Cells edited in place.", demoEditTable},
	{660, "TreeTable", "data", "An outline of nested rows.", demoTreeTable},
	{661, "VirtualList", "data", "Ten thousand rows, built in view.", demoVirtualList},
	{662, "GroupedList", "data", "Group titles pinned while scrolling.", demoGroupedList},
	{663, "ReorderList", "data", "Rows dragged to reorder.", demoReorderList},
	{664, "SwipeList", "data", "Swipe to archive or delete.", demoSwipeList},
	{665, "CardList", "data", "Cards that lift on hover.", demoCardList},
	{666, "GridList", "data", "A grid of tiles to choose.", demoGridList},
	{667, "CheckTree", "data", "Checks that cascade and go mixed.", demoCheckTree},
	{668, "DirTree", "data", "Folders with counts.", demoDirTree},
	{669, "JSONTree", "data", "JSON colored by type.", demoJSONTree},
	{670, "KVTable", "data", "Keys and values to copy.", demoKVTable},
	{671, "PropertyGrid", "data", "Typed property editors.", demoPropertyGrid},
	{672, "Pivot", "data", "Sums by row and column.", demoPivot},
	{673, "CompareTable", "data", "Features across plans.", demoCompareTable},
	{674, "DiffTable", "data", "Rows tinted by change.", demoDiffTable},
	{675, "Spreadsheet", "data", "A grid of editable cells.", demoSpreadsheet},
	{676, "ColumnPicker", "data", "Show, hide and order columns.", demoColumnPicker},
	{677, "FilterBuilder", "data", "Rules of field, operator, value.", demoFilterBuilder},
	{678, "QueryBuilder", "data", "Nested AND and OR groups.", demoQueryBuilder},
	{679, "Facets", "data", "Facet checks with counts.", demoFacets},
	{680, "Results", "data", "Results with matches marked.", demoResults},
	{681, "TableFooter", "data", "Rows per page and range.", demoTableFooter},
	{682, "BulkBar", "data", "Actions for the selection.", demoBulkBar},
	{683, "RowActions", "data", "A row's … menu.", demoRowActions},
}

func init() { register(dataEntries...) }

var (
	dataPeople = [][]string{{"Ada Lovelace", "Analyst", "36"}, {"Alan Turing", "Engineer", "41"}, {"Grace Hopper", "Admiral", "45"},
		{"Linus Torvalds", "Maintainer", "28"}, {"Margaret Hamilton", "Director", "33"}}
	dataCols   = []data.Column{{Title: "Name"}, {Title: "Role"}, {Title: "Age", Width: 60, End: true}}
	dataFields = []string{"Name", "Role", "Age"}
	dataOps    = []string{"is", "contains", "is not"}
)

// dataWide is a demo's column, w wide with gap between.
func dataWide(w, gap float32, content func()) {
	ui.Column().Style(s.Width(w), s.Gap(gap)).Children(content)
}

func personName(p []string) string { return p[0] }

// personCell shows a cell of dataPeople.
func personCell(p []string, col int) { ui.Text(p[col]).Style(s.SingleLine(true)) }

// personAt is the row of name in dataPeople.
func personAt(name string) int {
	return slices.IndexFunc(dataPeople, func(p []string) bool { return p[0] == name })
}

func demoDataTable(log func(string)) {
	sort := ui.NewSignal(ui.SortOrder{})
	cols := []ui.TableColumn{{Title: "Name", Sortable: true}, {Title: "Role", Sortable: true}, {Title: "Age", Width: 60, Align: s.End, Sortable: true}}
	rows := func() [][]string {
		out, by := slices.Clone(dataPeople), sort.Get()
		if col := slices.Index(dataFields, by.Column); col >= 0 {
			slices.SortStableFunc(out, func(a, b []string) int {
				if by.Descending {
					a, b = b, a
				}
				return strings.Compare(a[col], b[col])
			})
		}
		return out
	}
	dataWide(520, 0, func() {
		data.DataTable("People", rows, personName, cols, personCell, data.DataTableOptions[string]{Sort: sort}).OnChange(func() {
			log(fmt.Sprintf("sorted by %s, descending %v", sort.Peek().Column, sort.Peek().Descending))
		})
	})
}

func demoSelectTable(log func(string)) {
	chosen := ui.NewSet[string]()
	dataWide(520, 0, func() {
		data.SelectTable("People", dataCols, dataPeople, personName, chosen, personCell, data.SelectTableOptions{}).OnChange(func() {
			log(fmt.Sprint(chosen.PeekLen(), " chosen"))
		})
	})
}

func demoExpandTable(log func(string)) {
	open := ui.NewSet[string]()
	dataWide(520, 0, func() {
		data.ExpandTable("People", dataCols, dataPeople, personName, open, personCell, func(p []string) {
			kit.Muted(fmt.Sprintf("%s joined as %s.", p[0], strings.ToLower(p[1])))
		}, data.ExpandTableOptions{}).OnChange(func() { log(fmt.Sprint(open.PeekLen(), " open")) })
	})
}

// lineAt is a cell's place in rows, or -1, -1.
func lineAt(rows []data.Line, at data.Cell) [2]int {
	r := slices.IndexFunc(rows, func(l data.Line) bool { return l.ID == at.Row })
	if r < 0 {
		return [2]int{-1, -1}
	}
	return [2]int{r, at.Col}
}

func demoEditTable(log func(string)) {
	var lines []data.Line
	for _, p := range dataPeople[:3] {
		lines = append(lines, data.Line{ID: p[0], Cells: slices.Clone(p)})
	}
	rows, at := ui.NewSignalFunc(lines, nil), ui.NewSignal(data.Cell{})
	dataWide(520, 0, func() {
		data.EditTable("People", dataCols, rows, at, data.EditTableOptions{}).OnChange(func() {
			log(fmt.Sprint("editing ", lineAt(rows.Peek(), at.Peek())))
		})
	})
}

func demoTreeTable(log func(string)) {
	open := ui.NewSet[string]()
	rows := []data.TreeRow{
		{ID: "src", Cells: []string{"src", "3"}, Children: []data.TreeRow{{ID: "main", Cells: []string{"main.go", "1"}}, {ID: "ui", Cells: []string{"ui", "2"},
			Children: []data.TreeRow{{ID: "view", Cells: []string{"view.go", "1"}}, {ID: "theme", Cells: []string{"theme.go", "1"}}}}}},
		{ID: "mod", Cells: []string{"go.mod", "1"}},
	}
	dataWide(520, 0, func() {
		data.TreeTable("Files", []data.Column{{Title: "Name"}, {Title: "Files", Width: 60, End: true}}, rows, open, data.TreeTableOptions{}).OnChange(func() {
			log(fmt.Sprint(open.PeekLen(), " open"))
		})
	})
}

func demoVirtualList(log func(string)) {
	chosen, rows := ui.NewSignal(-1), make([]int, 10000)
	for i := range rows {
		rows[i] = i
	}
	dataWide(360, 0, func() {
		data.VirtualList("Invoices", rows, func(i int) int { return i }, chosen, func(i int) {
			ui.Text(fmt.Sprintf("Invoice %05d", i+1)).Style(s.Grow(1))
			kit.Muted(fmt.Sprintf("$%d", (i*37)%900+100))
		}, data.VirtualListOptions{Height: 260}).OnChange(func() { log(fmt.Sprint("chose ", chosen.Peek())) })
	})
}

func demoGroupedList(log func(string)) {
	chosen := ui.NewSignal("")
	var groups []data.Group
	for _, names := range [][]string{{"Ada", "Alan", "Anita"}, {"Grace", "Guido"}, {"Linus", "Lisa", "Leslie"}, {"Margaret", "Mary"}} {
		g := data.Group{ID: names[0][:1], Title: names[0][:1]}
		for _, n := range names {
			g.Items = append(g.Items, data.Item{ID: n, Text: n})
		}
		groups = append(groups, g)
	}
	dataWide(360, 0, func() {
		data.GroupedList("Contacts", groups, chosen, data.GroupedListOptions{Height: 260}).OnChange(func() {
			for g, group := range groups {
				if i := slices.IndexFunc(group.Items, func(it data.Item) bool { return it.ID == chosen.Peek() }); i >= 0 {
					log(fmt.Sprint("chose ", [2]int{g, i}))
				}
			}
		})
	})
}

func demoReorderList(log func(string)) {
	items := ui.NewSignalFunc([]string{"Plan", "Design", "Build", "Test", "Ship"}, slices.Equal[[]string])
	dataWide(360, 0, func() {
		data.ReorderList("Steps", items, data.ReorderListOptions{Height: 240}).OnChange(func() { log(strings.Join(items.Peek(), ", ")) })
	})
}

func demoSwipeList(log func(string)) {
	items := ui.NewSignalFunc([]string{"Invoice from Acme", "Team lunch", "Weekly report", "Build failed"}, slices.Equal[[]string])
	archived := ui.NewSignalFunc([]string(nil), slices.Equal[[]string])
	dataWide(360, 8, func() {
		kit.Muted("Swipe right to archive, left to delete.")
		data.SwipeList("Inbox", items, archived).OnChange(func() {
			log(fmt.Sprintf("%d left, %d archived", len(items.Peek()), len(archived.Peek())))
		})
	})
}

func demoCardList(log func(string)) {
	chosen := ui.NewSignal("")
	cards := []data.Card{{ID: "Starter", Title: "Starter", Text: "One seat, basic reports.", Icon: "user"},
		{ID: "Team", Title: "Team", Text: "Five seats and shared boards.", Icon: "users"}, {ID: "Business", Title: "Business", Text: "SSO and audit logs.", Icon: "building-2"}}
	dataWide(380, 0, func() {
		data.CardList("Plans", cards, chosen).OnChange(func() { log("chose " + chosen.Peek()) })
	})
}

func demoGridList(log func(string)) {
	chosen := ui.NewSignal("")
	tiles := []data.Tile{{ID: "Photos", Label: "Photos", Icon: "image"}, {ID: "Music", Label: "Music", Icon: "music"}, {ID: "Docs", Label: "Docs", Icon: "file-text"},
		{ID: "Mail", Label: "Mail", Icon: "mail"}, {ID: "Maps", Label: "Maps", Icon: "map"}, {ID: "Notes", Label: "Notes", Icon: "notebook-pen"}}
	dataWide(440, 0, func() {
		data.GridList("Apps", tiles, chosen, data.GridListOptions{Height: 220}).OnChange(func() { log("chose " + chosen.Peek()) })
	})
}
