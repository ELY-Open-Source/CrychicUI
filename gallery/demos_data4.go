package gallery

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/data"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func demoAuditTrail(func(string)) {
	dataWide(520, 0, func() {
		data.AuditTrail("Changes", []data.Audit{{ID: "3", Who: "Grace Hopper", What: "Renamed the report", When: "2 min ago"},
			{ID: "2", Who: "Alan Turing", What: "Shared it with the team", When: "1 hour ago"}, {ID: "1", Who: "Ada Lovelace", What: "Created the report", When: "Yesterday"}})
	})
}

func demoVersionList(log func(string)) {
	current := ui.NewSignal("v3")
	versions := []data.Version{{ID: "v1", Name: "v1", When: "May 1", Note: "First draft"}, {ID: "v2", Name: "v2", When: "May 3", Note: "Copy edits"}, {ID: "v3", Name: "v3", When: "May 6", Note: "Final"}}
	dataWide(480, 0, func() {
		data.VersionList("History", versions, current, data.VersionListOptions{}).OnChange(func() { log("restored " + current.Peek()) })
	})
}

func demoCSVPreview(log func(string)) {
	header := ui.NewSignal(false)
	dataWide(520, 0, func() {
		data.CSVPreview("Import", "name,role,age\nAda,Analyst,36\nAlan,Engineer,41", header, data.CSVPreviewOptions{}).OnChange(func() {
			log(fmt.Sprintf("header %v", header.Peek()))
		})
	})
}

func demoColumnMapper(log func(string)) {
	mapping := ui.NewSignalFunc([]string{"Name", "", ""}, slices.Equal[[]string])
	dataWide(520, 0, func() {
		data.ColumnMapper("Columns", []string{"full_name", "job", "years"}, dataFields, mapping, data.ColumnMapperOptions{}).OnChange(func() {
			log(fmt.Sprintf("mapping %q", mapping.Peek()))
		})
	})
}

func demoExportMenu(log func(string)) {
	open, chosen := ui.NewSignal(false), -1
	exports := []data.Export{{ID: "csv", Name: "Copy as CSV", Data: "name,age\nAda,36"}, {ID: "json", Name: "Copy as JSON", Data: `[{"name":"Ada","age":36}]`}}
	ui.Row().Style(s.Width(420)).Children(func() {
		data.ExportMenu("Export", exports, func(id string) {
			chosen = slices.IndexFunc(exports, func(e data.Export) bool { return e.ID == id })
		}, open).OnChange(func() { log(fmt.Sprintf("open %v, chose %d", open.Peek(), chosen)) })
	})
}

func demoTableToolbar(log func(string)) {
	query, d := ui.NewSignal(""), ui.NewSignal(data.DensityDefault)
	dataWide(760, 0, func() {
		bar, _, _ := data.TableToolbar("People", query, d, data.TableToolbarOptions{OnFilters: func() { log("filters") }, OnColumns: func() { log("columns") }})
		bar.OnChange(func() { log(fmt.Sprintf("query length %d, density %d", len([]rune(query.Peek())), d.Peek())) })
	})
}

func demoPinnedTable(func(string)) {
	cols := []data.Column{{Title: "Name", Width: 150}}
	for _, m := range []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug"} {
		cols = append(cols, data.Column{Title: m, Width: 80, End: true})
	}
	dataWide(520, 0, func() {
		data.PinnedTable("Sales", cols, []int{0, 1, 2, 3}, func(r int) int { return r }, func(r, col int) {
			text := dataPeople[r][0]
			if col > 0 {
				text = strconv.Itoa((r + 1) * col * 7)
			}
			ui.Text(text).Style(s.SingleLine(true))
		})
	})
}

func demoTotalsRow(log func(string)) {
	qty := ui.NewSignal(int64(12))
	cols := []data.Column{{Title: "Item"}, {Title: "Qty", Width: 80, End: true}, {Title: "Cost", Width: 80, End: true}}
	dataWide(480, 12, func() {
		data.TotalsRow("Totals", cols, func() []int64 { return []int64{qty.Get(), qty.Get() * 9} }, data.TotalsRowOptions{})
		button.Outline("Add one", func() {
			qty.Set(qty.Peek() + 1)
			log(fmt.Sprintf("qty %d", qty.Peek()))
		})
	})
}

func demoHeatTable(log func(string)) {
	shift := ui.NewSignal(0)
	values := func() [][]float64 {
		var out [][]float64
		for r := range 3 {
			var row []float64
			for col := range 4 {
				row = append(row, float64((r*4+col+shift.Get())%12))
			}
			out = append(out, row)
		}
		return out
	}
	dataWide(520, 12, func() {
		data.HeatTable("Load", []string{"Mon", "Tue", "Wed"}, []string{"6 AM", "Noon", "6 PM", "Midnight"}, values, data.HeatTableOptions{})
		button.Outline("Shift", func() {
			shift.Set(shift.Peek() + 1)
			log(fmt.Sprintf("shift %d", shift.Peek()))
		})
	})
}

func demoMatrix(log func(string)) {
	marks := ui.NewSet[data.Mark]()
	dataWide(480, 0, func() {
		data.Matrix("Access", []string{"Ada", "Alan", "Grace"}, []string{"Read", "Write", "Admin"}, marks, data.MatrixOptions{}).OnChange(func() {
			log(fmt.Sprintf("%d marks", marks.PeekLen()))
		})
	})
}

func demoDiffList(func(string)) {
	dataWide(480, 0, func() {
		data.DiffList("Changes", []data.DiffItem{{ID: "1", Change: data.ChangeAdded, Text: "logo.svg"}, {ID: "2", Change: data.ChangeEdited, Text: "index.html"},
			{ID: "3", Change: data.ChangeRemoved, Text: "old-logo.png"}, {ID: "4", Change: data.ChangeSame, Text: "styles.css"}}, data.DiffListOptions{})
	})
}

func demoInventory(func(string)) {
	dataWide(620, 0, func() {
		data.Inventory("Stock", []data.Stock{{SKU: "BL-100", Name: "Bolts", Count: 12, Max: 100}, {SKU: "NT-200", Name: "Nuts", Count: 35, Max: 100},
			{SKU: "WS-300", Name: "Washers", Count: 88, Max: 100}}, data.InventoryOptions{})
	})
}
