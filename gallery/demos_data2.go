package gallery

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/data"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func demoCheckTree(log func(string)) {
	checked := ui.NewSet[string]()
	nodes := []data.Node{{ID: "notify", Label: "Notifications", Children: []data.Node{{ID: "email", Label: "Email"}, {ID: "push", Label: "Push"}, {ID: "sms", Label: "SMS"}}},
		{ID: "privacy", Label: "Privacy", Children: []data.Node{{ID: "profile", Label: "Show profile"}, {ID: "usage", Label: "Share usage"}}}}
	dataWide(360, 0, func() {
		data.CheckTree("Settings", nodes, checked).OnChange(func() { log(fmt.Sprint(checked.PeekLen(), " checked")) })
	})
}

func demoDirTree(log func(string)) {
	open, chosen := ui.NewSet[string](), ui.NewSignal("")
	dirs := []data.Dir{{ID: "Documents", Name: "Documents", Count: 128, Children: []data.Dir{{ID: "Documents/Invoices", Name: "Invoices", Count: 42}, {ID: "Documents/Letters", Name: "Letters", Count: 9}}},
		{ID: "Pictures", Name: "Pictures", Count: 2048, Children: []data.Dir{{ID: "Pictures/2025", Name: "2025", Count: 860}}}, {ID: "Music", Name: "Music", Count: 311}}
	dataWide(360, 0, func() {
		data.DirTree("Folders", dirs, open, chosen, data.DirTreeOptions{}).OnChange(func() {
			log(fmt.Sprintf("chose %q, %d open", chosen.Peek(), open.PeekLen()))
		})
	})
}

var demoJSON = func() any {
	var v any
	if err := json.Unmarshal([]byte(`{"user":{"name":"Ada","age":36,"admin":true},"tags":["math","engines"],"manager":null}`), &v); err != nil {
		panic(err)
	}
	return v
}()

func demoJSONTree(log func(string)) {
	open := ui.NewSet("$")
	dataWide(380, 0, func() {
		data.JSONTree("Response", func() any { return demoJSON }, open, data.JSONTreeOptions{}).OnChange(func() {
			log(fmt.Sprint(open.PeekLen(), " open"))
		})
	})
}

func demoKVTable(log func(string)) {
	pairs := []data.Pair{{Key: "Host", Value: "api.crychic.dev"}, {Key: "Region", Value: "eu-west-1"}, {Key: "Token", Value: "pk_live_42"}}
	dataWide(460, 0, func() {
		data.KVTable("Connection", pairs, data.KVTableOptions{}).OnChange(func() { log("copied") })
	})
}

func demoPropertyGrid(log func(string)) {
	name, visible, opacity := ui.NewSignal("Header"), ui.NewSignal(true), ui.NewSignal(80.0)
	dataWide(460, 0, func() {
		data.PropertyGrid("Layer", []data.Property{{Name: "Name", Value: name}, {Name: "Visible", Value: visible},
			{Name: "Opacity", Value: opacity, Min: 0, Max: 100, Step: 5}}).OnChange(func() {
			log(fmt.Sprintf("visible %v, opacity %.0f, name %d characters", visible.Peek(), opacity.Peek(), len(name.Peek())))
		})
	})
}

func demoPivot(func(string)) {
	records := []data.Record{{Row: "North", Col: "Q1", Value: 120}, {Row: "North", Col: "Q2", Value: 140}, {Row: "South", Col: "Q1", Value: 90},
		{Row: "South", Col: "Q2", Value: 110}, {Row: "West", Col: "Q1", Value: 75}, {Row: "West", Col: "Q2", Value: 95}}
	dataWide(460, 0, func() { data.Pivot("Region", records, data.PivotOptions{}) })
}

func demoCompareTable(func(string)) {
	features := []data.Feature{{ID: "projects", Name: "Projects", Has: []bool{true, true, true}}, {ID: "boards", Name: "Shared boards", Has: []bool{false, true, true}},
		{ID: "sso", Name: "SSO", Has: []bool{false, false, true}}, {ID: "audit", Name: "Audit log", Has: []bool{false, false, true}}}
	dataWide(500, 0, func() {
		data.CompareTable("Feature", []string{"Free", "Team", "Business"}, features, data.CompareTableOptions{})
	})
}

func demoDiffTable(func(string)) {
	cols := []data.Column{{Title: "Setting"}, {Title: "Value"}}
	rows := []data.DiffRow{{ID: "region", Cells: []string{"region", "eu-west-1"}}, {ID: "replicas", Change: data.ChangeEdited, Cells: []string{"replicas", "5"}, Before: []string{"replicas", "3"}},
		{ID: "cache", Change: data.ChangeAdded, Cells: []string{"cache", "on"}}, {ID: "debug", Change: data.ChangeRemoved, Cells: []string{"debug", "true"}}}
	dataWide(460, 0, func() { data.DiffTable("Deploy", cols, rows, data.DiffTableOptions{}) })
}

func demoSpreadsheet(log func(string)) {
	cells := ui.NewSignalFunc([]data.Line{{ID: "head", Cells: []string{"Item", "Qty", "Price"}}, {ID: "pens", Cells: []string{"Pens", "12", "1.50"}},
		{ID: "paper", Cells: []string{"Paper", "3", "4.20"}}, {ID: "ink", Cells: []string{"Ink", "2", "9.90"}}}, nil)
	at := ui.NewSignal(data.Cell{Row: "pens", Col: 1})
	data.Spreadsheet("Order", cells, at).OnChange(func() { log(fmt.Sprint("cell ", lineAt(cells.Peek(), at.Peek()))) })
}

func demoColumnPicker(log func(string)) {
	order := ui.NewSignalFunc([]string{"Name", "Role", "Age", "Team", "Started"}, slices.Equal[[]string])
	hidden := ui.NewSet[string]()
	data.ColumnPicker("Columns", order, hidden).OnChange(func() {
		log(fmt.Sprintf("%d hidden, first %s", hidden.PeekLen(), order.Peek()[0]))
	})
}

func demoFilterBuilder(log func(string)) {
	rules := ui.NewSignalFunc([]data.Rule{{ID: "role", Field: "Role", Op: "is", Value: "Engineer"}}, nil)
	dataWide(560, 0, func() {
		data.FilterBuilder("Filters", dataFields, dataOps, rules, data.FilterBuilderOptions{}).OnChange(func() {
			log(fmt.Sprint(len(rules.Peek()), " rules"))
		})
	})
}

func demoQueryBuilder(log func(string)) {
	q := ui.NewSignalFunc(data.Query{Rules: []data.Rule{{ID: "age", Field: "Age", Op: "is not", Value: "30"}},
		Groups: []data.Query{{ID: "admirals", Any: true, Rules: []data.Rule{{ID: "role", Field: "Role", Op: "is", Value: "Admiral"}}}}}, nil)
	dataWide(540, 0, func() {
		data.QueryBuilder("Query", dataFields, dataOps, q, data.QueryBuilderOptions{}).OnChange(func() {
			now := q.Peek()
			log(fmt.Sprintf("any %v, %d rules, %d groups", now.Any, len(now.Rules), len(now.Groups)))
		})
	})
}

func demoFacets(log func(string)) {
	chosen := ui.NewSet[string]()
	facets := []data.Facet{{ID: "brand", Title: "Brand", Options: []data.FacetOption{{ID: "acme", Label: "Acme", Count: 24}, {ID: "globex", Label: "Globex", Count: 9}}},
		{ID: "size", Title: "Size", Options: []data.FacetOption{{ID: "s", Label: "S", Count: 12}, {ID: "m", Label: "M", Count: 31}, {ID: "l", Label: "L", Count: 7}}}}
	dataWide(260, 0, func() {
		data.Facets("Filters", facets, chosen).OnChange(func() { log(fmt.Sprint(chosen.PeekLen(), " chosen")) })
	})
}

func demoResults(log func(string)) {
	chosen := ui.NewSignal("")
	results := []data.Result{{ID: "Go tour", Title: "Go tour", Snippet: "A tour of the Go language, step by step."},
		{ID: "Effective Go", Title: "Effective Go", Snippet: "Tips for writing clear, idiomatic Go code."}, {ID: "Learn Rust", Title: "Learn Rust", Snippet: "Ownership and borrowing."}}
	dataWide(460, 0, func() {
		data.Results("Search", "go", results, chosen, data.ResultsOptions{}).OnChange(func() { log("opened " + chosen.Peek()) })
	})
}

func demoTableFooter(log func(string)) {
	page, size := ui.NewSignal(0), ui.NewSignal(10)
	dataWide(520, 0, func() {
		data.TableFooter(func() int { return 128 }, page, size, data.TableFooterOptions{}).OnChange(func() {
			log(fmt.Sprintf("page %d, %d per page", page.Peek()+1, size.Peek()))
		})
	})
}

func demoBulkBar(log func(string)) {
	chosen := ui.NewSet[string]()
	actions := []data.Action{{ID: "Archive", Label: "Archive", Icon: "archive"}, {ID: "Delete", Label: "Delete", Icon: "trash-2"}}
	dataWide(520, 12, func() {
		data.SelectTable("People", dataCols, dataPeople[:3], personName, chosen, personCell, data.SelectTableOptions{}).OnChange(func() {
			log(fmt.Sprintf("selected %d", chosen.PeekLen()))
		})
		data.BulkBar(chosen.Len, actions, func(id string) { log(fmt.Sprintf("%s %d", id, chosen.PeekLen())) }, data.BulkBarOptions{OnClear: func() {
			chosen.Clear()
			log("cleared")
		}})
	})
}

func demoRowActions(log func(string)) {
	open, chosen := ui.NewSignal(false), -1
	actions := []data.Action{{ID: "rename", Label: "Rename", Icon: "pencil"}, {ID: "copy", Label: "Duplicate", Icon: "copy"}, {ID: "delete", Label: "Delete", Icon: "trash-2"}}
	ui.Row().Style(s.Width(420), s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Text("Quarterly report.pdf").Style(s.Grow(1))
		data.RowActions("More actions", actions, func(id string) {
			chosen = slices.IndexFunc(actions, func(a data.Action) bool { return a.ID == id })
		}, open).OnChange(func() { log(fmt.Sprintf("open %v, chose %d", open.Peek(), chosen)) })
	})
}
