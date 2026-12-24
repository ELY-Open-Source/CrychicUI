package data

import (
	"math"
	"slices"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestSelectTable(t *testing.T) {
	chosen := ui.NewSet[string]()
	changes, changed := count()
	tt := uitest.Open(t, func() {
		SelectTable("People", nameAge, people, personID, chosen, person.cell, SelectTableOptions{}).OnChange(changed)
	}, 500, 300)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Select row 2")
	if !chosen.PeekHas("2") || chosen.PeekLen() != 1 {
		t.Fatalf("row 2: %d chosen", chosen.PeekLen())
	}
	uitest.Click(t, tt, "Select all")
	if chosen.PeekLen() != 3 {
		t.Fatalf("all from mixed: %d chosen", chosen.PeekLen())
	}
	uitest.Click(t, tt, "Select all")
	if chosen.PeekLen() != 0 || *changes != 3 {
		t.Errorf("none: %d chosen, changed %d", chosen.PeekLen(), *changes)
	}
	uitest.Cues(t, before, sound.Toggle, sound.Toggle, sound.Toggle)
	chosen.Add("1")
	tt.Frame()
	if !tt.Checked("Select row 1") || *changes != 3 {
		t.Errorf("app's choice: shown %v, changed %d", tt.Checked("Select row 1"), *changes)
	}
}

func TestExpandTable(t *testing.T) {
	open := ui.NewSet[string]()
	changes, changed := count()
	tt := uitest.Open(t, func() {
		ExpandTable("People", nameAge[:1], people, personID, open, person.cell, func(p person) { ui.Text("Age " + p.age) },
			ExpandTableOptions{}).OnChange(changed)
	}, 500, 400)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Details for row 2")
	if !open.PeekHas("2") || !tt.HasText("Age 45") {
		t.Fatalf("open: %v, %q", open.PeekHas("2"), tt.Texts())
	}
	early := uitest.Find(t, tt, "Linus").Y
	uitest.Settles(t, tt, "opened")
	if full := uitest.Find(t, tt, "Linus").Y; early >= full {
		t.Errorf("detail did not spring open: next row at %v then %v", early, full)
	}
	uitest.Click(t, tt, "Details for row 2")
	uitest.Settles(t, tt, "closed")
	if open.PeekHas("2") || tt.HasText("Age 45") || *changes != 2 {
		t.Errorf("still open: %q, changed %d", tt.Texts(), *changes)
	}
	uitest.Cues(t, before, sound.Toggle, sound.Toggle)
	open.Add("1")
	tt.Frame()
	if !tt.HasText("Age 36") || *changes != 2 {
		t.Errorf("app's open: %q, changed %d", tt.Texts(), *changes)
	}
}

func lines(rows ...Line) *ui.Signal[[]Line] { return ui.NewSignalFunc(rows, nil) }

func TestEditTable(t *testing.T) {
	rows, at := lines(Line{"ada", []string{"Ada", "36"}}), ui.NewSignal(Cell{})
	changes, changed := count()
	tt := uitest.Open(t, func() { EditTable("People", nameAge, rows, at, EditTableOptions{}).OnChange(changed) }, 500, 300)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Edit Name, row 1")
	if at.Peek() != (Cell{"ada", 0}) || *changes != 1 {
		t.Fatalf("edit: at %v, changed %d", at.Peek(), *changes)
	}
	tt.Command("selectAll")
	tt.Type("Grace")
	tt.Key(0, ui.KeyEnter)
	if rows.Peek()[0].Cells[0] != "Grace" || at.Peek() != (Cell{}) || !tt.HasText("Grace") {
		t.Fatalf("save: %v, at %v", rows.Peek(), at.Peek())
	}
	uitest.Cues(t, before, sound.Success)
	uitest.Click(t, tt, "Edit Age, row 1")
	tt.Type("9")
	tt.Key(0, ui.KeyEscape)
	if rows.Peek()[0].Cells[1] != "36" || at.Peek() != (Cell{}) || *changes != 4 {
		t.Errorf("cancel: %v, at %v, changed %d", rows.Peek(), at.Peek(), *changes)
	}
	rejects(t, `data: EditTable "x" rows need a cell per column`, func() {
		EditTable("x", nameAge, lines(Line{"a", []string{"a"}}), ui.NewSignal(Cell{}), EditTableOptions{})
	})
	const bad = `data: EditTable "x" needs a cell in the table or -1, -1`
	rejects(t, bad, func() { EditTable("x", nameAge, rows, ui.NewSignal(Cell{"ada", 2}), EditTableOptions{}) })
	spot := ui.NewSignal(Cell{})
	later(t, bad, func() { EditTable("x", nameAge, rows, spot, EditTableOptions{}) }, func() { spot.Set(Cell{"bob", 0}) })
}

func TestEditTableStartsFromCell(t *testing.T) {
	rows, at := lines(Line{"ada", []string{"Ada", "36"}}), ui.NewSignal(Cell{"ada", 0})
	tt := uitest.Open(t, func() { EditTable("People", nameAge, rows, at, EditTableOptions{}) }, 500, 300)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if rows.Peek()[0].Cells[0] != "Ada" || at.Peek() != (Cell{}) {
		t.Errorf("saved %v, at %v", rows.Peek(), at.Peek())
	}
}

func TestEditTableSwitchKeepsFocus(t *testing.T) {
	rows, at := lines(Line{"ada", []string{"Ada", "36"}}), ui.NewSignal(Cell{})
	tt := uitest.Open(t, func() { EditTable("People", nameAge, rows, at, EditTableOptions{}) }, 500, 300)
	uitest.Click(t, tt, "Edit Name, row 1")
	uitest.Click(t, tt, "Edit Age, row 1")
	tt.Command("selectAll")
	tt.Type("40")
	tt.Key(0, ui.KeyEnter)
	if got := rows.Peek()[0].Cells; !slices.Equal(got, []string{"Ada", "40"}) || at.Peek() != (Cell{}) {
		t.Errorf("rows %q, at %v", got, at.Peek())
	}
}

func TestTreeTable(t *testing.T) {
	rows := []TreeRow{{"src", []string{"src", "2"}, []TreeRow{{"main", []string{"main.go", "1"}, nil}}}, {"mod", []string{"go.mod", "1"}, nil}}
	open := ui.NewSet[string]()
	changes, changed := count()
	cols := []Column{{Title: "Name"}, {Title: "Files", Width: 60}}
	tt := uitest.Open(t, func() { TreeTable("Files", cols, rows, open, TreeTableOptions{}).OnChange(changed) }, 500, 300)
	if tt.HasText("main.go") {
		t.Fatal("child shown while closed")
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Expand src")
	if !open.PeekHas("src") || !tt.HasText("main.go") || *changes != 1 {
		t.Fatalf("open: %q, changed %d", tt.Texts(), *changes)
	}
	uitest.Cues(t, before, sound.Toggle)
	open.Clear()
	tt.Frame()
	if tt.HasText("main.go") || *changes != 1 {
		t.Errorf("app's close: %q, changed %d", tt.Texts(), *changes)
	}
	rejects(t, `data: TreeTable "x" rows need a cell per column and unique first cells without /`, func() {
		TreeTable("x", nameAge[:1], []TreeRow{{"1", []string{"a"}, nil}, {"2", []string{"a"}, nil}}, open, TreeTableOptions{})
	})
	rejects(t, `data: TreeTable "x" duplicate key 1 (keys must be unique)`, func() {
		TreeTable("x", nameAge[:1], []TreeRow{{"1", []string{"a"}, nil}, {"1", []string{"b"}, nil}}, open, TreeTableOptions{})
	})
}

func TestPivot(t *testing.T) {
	records := ui.NewSignalFunc([]Record{{"North", "Q1", 1}, {"North", "Q1", 2}, {"North", "Q2", 3}, {"South", "Q1", 4}}, nil)
	tt := uitest.Open(t, func() { Pivot("Sales", records, PivotOptions{}) }, 600, 300)
	uitest.Settles(t, tt, "pivot")
	for _, want := range []string{"6", "4", "7", "10"} {
		if !tt.HasExactText(want) {
			t.Errorf("no %s in %q", want, tt.Texts())
		}
	}
	records.Set(append(slices.Clone(records.Peek()), Record{"West", "Q1", 90}))
	tt.Frame()
	if !tt.HasText("West") || !tt.HasExactText("100") {
		t.Errorf("after a new row %q", tt.Texts())
	}
	rejects(t, `data: Pivot "x" records need a row, a column and a finite value`, func() {
		Pivot("x", []Record{{"a", "b", math.NaN()}}, PivotOptions{})
	})
}

func TestCompareTable(t *testing.T) {
	tt := uitest.Open(t, func() {
		CompareTable("Plans", []string{"Free", "Pro"}, []Feature{{"sync", "Sync", []bool{false, true}}}, CompareTableOptions{})
	}, 600, 300)
	all := ui.Rect{W: 600, H: 300}
	if g := ink(tt, all, s.Palette.Success); g != 0 {
		t.Errorf("check drawn before it draws in: %d px", g)
	}
	uitest.Find(t, tt, "Included")
	uitest.Find(t, tt, "Not included")
	uitest.Settles(t, tt, "checks")
	if g := ink(tt, all, s.Palette.Success); g < 10 {
		t.Errorf("check not drawn: %d px", g)
	}
	rejects(t, `data: CompareTable "x" features need names and a value per plan`, func() {
		CompareTable("x", []string{"a"}, []Feature{{"1", "b", nil}}, CompareTableOptions{})
	})
}

func TestDiffTable(t *testing.T) {
	cols := []Column{{Title: "Key"}, {Title: "Value"}}
	rows := []DiffRow{{ID: "1", Change: ChangeAdded, Cells: []string{"port", "80"}}, {ID: "2", Change: ChangeRemoved, Cells: []string{"debug", "on"}},
		{ID: "3", Change: ChangeEdited, Cells: []string{"host", "b.dev"}, Before: []string{"host", "a.dev"}}}
	tt := uitest.Open(t, func() { DiffTable("Config", cols, rows, DiffTableOptions{}) }, 600, 300)
	for _, want := range []string{"Added", "Removed", "Changed", "a.dev", "b.dev"} {
		if _, ok := tt.Find(want); !ok {
			t.Errorf("no %s in %q", want, tt.Texts())
		}
	}
	rejects(t, `data: DiffTable "x" rows need a known change and a cell per column, before only when edited`, func() {
		DiffTable("x", cols, []DiffRow{{ID: "1", Change: ChangeEdited, Cells: []string{"a", "b"}}}, DiffTableOptions{})
	})
}

func TestSpreadsheet(t *testing.T) {
	cells, at := lines(Line{"r1", []string{"1", "2"}}, Line{"r2", []string{"3", "4"}}), ui.NewSignal(Cell{"r1", 0})
	changes, changed := count()
	tt := uitest.Open(t, func() { Spreadsheet("Sheet", cells, at).OnChange(changed) }, 600, 300)
	before := uitest.Baseline()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyDown)
	if at.Peek() != (Cell{"r2", 1}) {
		t.Fatalf("arrows: at %v", at.Peek())
	}
	tt.Key(0, ui.KeyEnter)
	tt.Command("selectAll")
	tt.Type("9")
	tt.Key(0, ui.KeyEnter)
	if cells.Peek()[1].Cells[1] != "9" {
		t.Fatalf("edit: %v", cells.Peek())
	}
	tt.Key(0, ui.KeyLeft)
	if at.Peek() != (Cell{"r2", 0}) {
		t.Errorf("focus did not return to the sheet: at %v", at.Peek())
	}
	uitest.Cues(t, before, sound.Tick, sound.Tick, sound.Tick, sound.Tick)
	if *changes != 5 {
		t.Errorf("changed %d, want 5", *changes)
	}
	uitest.Rests(t, tt, "sheet")
	at.Set(Cell{"r1", 1})
	tt.Frame()
	uitest.Settles(t, tt, "app's choice")
	if *changes != 5 {
		t.Errorf("app's choice reported: %d", *changes)
	}
	rejects(t, `data: Spreadsheet "x" needs cells and a chosen cell in them`, func() { Spreadsheet("x", cells, ui.NewSignal(Cell{"r3", 0})) })
}

func TestSpreadsheetClicks(t *testing.T) {
	cells, at := lines(Line{"r1", []string{"one", "two"}}), ui.NewSignal(Cell{"r1", 0})
	tt := uitest.Open(t, func() { Spreadsheet("Sheet", cells, at) }, 600, 300)
	uitest.Click(t, tt, "two")
	if at.Peek() != (Cell{"r1", 1}) {
		t.Fatalf("click: at %v", at.Peek())
	}
	uitest.Click(t, tt, "two")
	tt.Type("!")
	tt.Key(0, ui.KeyEscape)
	if cells.Peek()[0].Cells[1] != "two" || !tt.HasExactText("two") {
		t.Errorf("Escape: %v, %q", cells.Peek(), tt.Texts())
	}
	tt.Key(0, ui.KeyLeft)
	if at.Peek() != (Cell{"r1", 0}) {
		t.Errorf("focus did not return to the sheet: at %v", at.Peek())
	}
}
