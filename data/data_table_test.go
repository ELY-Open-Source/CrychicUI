package data

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var sortable = []ui.TableColumn{{Title: "Name", Sortable: true}, {Title: "Age", Width: 60, Align: s.End}}

func TestDataTable(t *testing.T) {
	order, rows := ui.NewSignal(ui.SortOrder{}), ui.NewSet("1")
	changes, changed := count()
	sorted := func() []person {
		out := slices.Clone(people)
		slices.SortFunc(out, func(a, b person) int {
			if order.Get().Descending {
				a, b = b, a
			}
			if order.Get().Column == "Name" {
				return strings.Compare(a.name, b.name)
			}
			return 0
		})
		return out
	}
	tt := uitest.Open(t, func() {
		DataTable("People", sorted, personID, sortable, person.cell, DataTableOptions[string]{Sort: order, Rows: rows}).OnChange(changed)
	}, 500, 300)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Name")
	if order.Peek() != (ui.SortOrder{Column: "Name"}) || *changes != 1 {
		t.Fatalf("first click: %+v, changed %d", order.Peek(), *changes)
	}
	uitest.Click(t, tt, "Name")
	if !order.Peek().Descending || *changes != 2 {
		t.Fatalf("second click: %+v, changed %d", order.Peek(), *changes)
	}
	uitest.Rests(t, tt, "sorted")
	if a, l := uitest.Find(t, tt, "Ada"), uitest.Find(t, tt, "Linus"); a.Y < l.Y {
		t.Errorf("descending: Ada above Linus")
	}
	if !rows.PeekHas("1") || rows.PeekLen() != 1 {
		t.Errorf("chosen rows %v after the reorder", rows.PeekKeys())
	}
	uitest.Cues(t, before, sound.Tick, sound.Tick)
	if _, ok := tt.AccessByRole(ui.RoleTable, "People"); !ok {
		t.Error("no table of that name")
	}
	if h, ok := tt.AccessByRole(ui.RoleColumnHeader, "Name"); !ok || h.Sort != ui.SortDescending {
		t.Errorf("Name header reports %v, want descending", h.Sort)
	}
	order.Set(ui.SortOrder{Column: "Name"})
	tt.Frame()
	if a, l := uitest.Find(t, tt, "Ada"), uitest.Find(t, tt, "Linus"); a.Y > l.Y || *changes != 2 {
		t.Errorf("app's sort: Ada %v, Linus %v, changed %d", a, l, *changes)
	}
	uitest.Cues(t, before, sound.Tick, sound.Tick)
}

func TestDataTableEmptyAndPanics(t *testing.T) {
	tt := uitest.Open(t, func() {
		DataTable("People", []person{}, personID, sortable, person.cell, DataTableOptions[string]{})
	}, 400, 200)
	if !tt.HasText("No rows") {
		t.Errorf("empty %q", tt.Texts())
	}
	rejects(t, `data: DataTable "x" needs columns`, func() {
		DataTable("x", people, personID, nil, person.cell, DataTableOptions[string]{})
	})
	rejects(t, `data: DataTable "x" needs a row count and cells`, func() {
		DataTable("x", people, personID, sortable, nil, DataTableOptions[string]{})
	})
	rejects(t, `data: DataTable "x" Cells requires Rows`, func() {
		DataTable("x", people, personID, sortable, person.cell, DataTableOptions[string]{Cells: ui.NewSignal(ui.ColumnRange{})})
	})
}

func TestDataTableLayout(t *testing.T) {
	cols := []ui.TableColumn{{Title: "Name", Width: 150, MinWidth: 100, MaxWidth: 200, Sortable: true}, {Title: "Age", Width: 80}}
	order := ui.NewSignal(ui.SortOrder{})
	layout := ui.NewSignalFunc(ui.TableLayout{Order: []string{"Age", "Name"}, Widths: map[string]float32{"Name": 160}}, ui.TableLayout.Equal)
	changes, changed := count()
	tt := uitest.Open(t, func() {
		DataTable("People", people, personID, cols, person.cell, DataTableOptions[string]{Sort: order, Layout: layout}).OnChange(changed)
	}, 500, 300)
	head := func() ui.Rect {
		t.Helper()
		h, ok := tt.AccessByRole(ui.RoleColumnHeader, "Name")
		if !ok {
			t.Fatal("no Name header")
		}
		return h.Bounds
	}
	if h, a := head(), uitest.Find(t, tt, "Age"); h.X < a.X || h.W != 160 {
		t.Fatalf("restored: Name %v, Age %v", h, a)
	}
	pull := func(dx float32) {
		h := head()
		from := ui.Point{X: h.X + h.W - 2, Y: h.Y + h.H/2}
		tt.Drag(from, ui.Point{X: from.X + dx, Y: from.Y})
		tt.Frame()
	}
	for _, step := range []struct{ by, want float32 }{{20, 180}, {300, 200}, {-300, 100}} {
		pull(step.by)
		if w := layout.Peek().Widths["Name"]; w != step.want || head().W != step.want {
			t.Errorf("pull %v: width %v, shown %v, want %v", step.by, w, head().W, step.want)
		}
	}
	if order.Peek() != (ui.SortOrder{}) || *changes != 3 {
		t.Errorf("sort %+v, changed %d", order.Peek(), *changes)
	}
	layout.Set(ui.TableLayout{Order: []string{"Name", "Age"}, Widths: map[string]float32{"Name": 130}})
	tt.Frame()
	if h, a := head(), uitest.Find(t, tt, "Age"); h.X > a.X || h.W != 130 || *changes != 3 {
		t.Errorf("app's layout: Name %v, Age %v, changed %d", h, a, *changes)
	}
	layout.Peek().Widths["Name"] = 190
	layout.Notify()
	tt.Frame()
	if h := head(); h.W != 190 || *changes != 3 {
		t.Errorf("layout changed in place: Name %v, changed %d", h, *changes)
	}
	pull(-20)
	if w := layout.Peek().Widths["Name"]; w != 170 {
		t.Errorf("a pull after it: width %v, want 170", w)
	}
}

func TestDataTableCells(t *testing.T) {
	type row struct{ id int }
	var items []row
	for i := range 100000 {
		items = append(items, row{i})
	}
	built := 0
	cols := []ui.TableColumn{{Title: "Name"}, {Title: "Kind"}, {Title: "Size"}}
	rows, cells := ui.NewSet[int](), ui.NewSignal(ui.ColumnRange{})
	changes, changed := count()
	tt := uitest.Open(t, func() {
		DataTable("Files", items, func(r row) int { return r.id }, cols, func(r row, col int) {
			built++
			ui.Text(fmt.Sprintf("r%dc%d", r.id, col))
		}, DataTableOptions[int]{Height: 320, Rows: rows, Cells: cells}).OnChange(changed)
	}, 500, 400)
	if built == 0 || built >= 200 {
		t.Fatalf("%d cells built", built)
	}
	uitest.Click(t, tt, "r2c1")
	if !rows.PeekHas(2) || rows.PeekLen() != 1 || cells.Peek().Cursor != "Kind" || *changes != 1 {
		t.Fatalf("click: rows %v, cells %+v, changed %d", rows.PeekKeys(), cells.Peek(), *changes)
	}
	tt.Key(ui.Shift, ui.KeyRight)
	if *changes != 2 {
		t.Errorf("Shift+Right: changed %d, want 2", *changes)
	}
	tt.Key(ui.Shift, ui.KeyDown)
	if *changes != 3 {
		t.Errorf("Shift+Down: changed %d, want 3", *changes)
	}
	if !rows.PeekHas(3) || rows.PeekLen() != 2 || cells.Peek().Cursor != "Size" || cells.Peek().Anchor != "Kind" {
		t.Fatalf("shift: rows %v, cells %+v", rows.PeekKeys(), cells.Peek())
	}
	chosen := 0
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleCell && a.Selected {
			chosen++
		}
	}
	if chosen != 4 {
		t.Errorf("%d cells reported chosen, want 4", chosen)
	}
	tt.Key(0, ui.KeyEnd)
	if !rows.PeekHas(99999) || rows.PeekLen() != 1 {
		t.Errorf("End: rows %v", rows.PeekKeys())
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyLeft)
	if !rows.PeekHas(1) || cells.Peek().Cursor != "Kind" {
		t.Errorf("Home, Down, Left: rows %v, cells %+v", rows.PeekKeys(), cells.Peek())
	}
}
