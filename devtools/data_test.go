package devtools

import (
	"image"
	"strings"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestTablesPickAndPlurals(t *testing.T) {
	tables := list(Table{Name: "orders", Rows: 48213, Size: 100}, Table{Name: "settings", Rows: 1, Size: 10})
	selected := ui.NewSignal("")
	tt := open(t, func() { Tables(tables, selected, TablesOptions{}) }, 500, 300)
	shows(t, tt, "48,213 rows", "1 row")
	swapUnderPress(t, tt, "orders", func() { swap(tables) })
	if selected.Peek() == "settings" {
		t.Error("a press on orders picked settings after the swap")
	}
	tt = open(t, func() { Tables([]Table(nil), selected, TablesOptions{}) }, 500, 300)
	shows(t, tt, "No tables")
}

func TestQueryRun(t *testing.T) {
	sql, runs := ui.NewSignal("  "), 0
	tt := open(t, func() { Query(sql, func() { runs++ }, QueryOptions{}) }, 500, 400)
	before := uitest.Baseline()
	if err := tt.Click("Run"); err == nil {
		tt.Frame()
	}
	if runs != 0 {
		t.Errorf("blank SQL ran %d times", runs)
	}
	shows(t, tt, "1 line")
	sql.Set("SELECT 1\nFROM orders;")
	tt.Frame()
	uitest.Click(t, tt, "Run")
	uitest.Cues(t, before, sound.Tap)
	if runs != 1 {
		t.Errorf("ran %d times", runs)
	}
	shows(t, tt, "2 lines")
}

func TestQueryResultGrid(t *testing.T) {
	cols := []string{"id", "name"}
	rows := [][]string{{"1", "Maya Chen"}, {"NULL", "Priya Nair"}}
	tt := open(t, func() { QueryResult(cols, rows, fixed(1500*time.Microsecond), QueryResultOptions{}) }, 500, 300)
	shows(t, tt, "2 rows", "1.5 ms", "Maya Chen", "NULL")
	// Only ink tells where the drawn header title ends.
	img, head, cell := tt.Image(), uitest.Find(t, tt, "id"), uitest.Find(t, tt, "1")
	title := inkEnd(img, head.X, head.X+head.W, head.Y+4, head.Y+head.H-4)
	value := inkEnd(img, head.X, head.X+head.W, cell.Y, cell.Y+cell.H)
	if title < 0 || value < 0 || title-value > 3 || value-title > 3 {
		t.Errorf("numeric title ends at %d and its value at %d", title, value)
	}
	panics(t, `devtools: QueryResult "Result" row 0 has 1 cells for 2 columns`, func() {
		QueryResult(cols, [][]string{{"1"}}, fixed(time.Duration(0)), QueryResultOptions{})
	})
	tt = open(t, func() { QueryResult(cols, [][]string(nil), fixed(time.Duration(0)), QueryResultOptions{}) }, 500, 300)
	shows(t, tt, "No rows", "0 rows")
}

func TestSchemaAndMigrations(t *testing.T) {
	cols := []Column{{Name: "id", Type: "bigint", Primary: true}, {Name: "coupon", Type: "text", Nullable: true, Default: "''"}}
	tt := open(t, func() { Schema("orders", cols, SchemaOptions{}) }, 500, 300)
	shows(t, tt, "2 columns", "NULL", "default ''")
	panics(t, `devtools: Schema "orders" column "coupon" needs a type`, func() {
		Schema("orders", []Column{{Name: "coupon"}}, SchemaOptions{})
	})
	ms := []Migration{{ID: "1", Name: "Create", Applied: true, At: "Oct 2"}, {ID: "2", Name: "Add"}, {ID: "3", Name: "Backfill"}}
	tt = open(t, func() { Migrations(ms, MigrationsOptions{}) }, 500, 400)
	shows(t, tt, "1 applied", "2 pending")
	if n := strings.Count(strings.Join(tt.Texts(), "|"), "Next"); n != 1 {
		t.Errorf("%d migrations are next: %q", n, tt.Texts())
	}
	panics(t, `devtools: Migrations "3" is applied after a pending one`, func() {
		Migrations([]Migration{ms[0], ms[1], {ID: "3", Name: "Late", Applied: true, At: "Oct 9"}}, MigrationsOptions{})
	})
}

func TestInspectorProps(t *testing.T) {
	tree := Node{ID: "app", Tag: "App", Children: []Node{{ID: "btn", Tag: "Button", Props: []Attr{{Key: "label", Value: `"Pay"`}}}, {ID: "box", Tag: "Box"}}}
	selected := ui.NewSignal("")
	tt := open(t, func() { Inspector(fixed(tree), selected, InspectorOptions{}) }, 480, 400)
	shows(t, tt, "Pick an element to see its props")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Button btn")
	uitest.Cues(t, before, sound.Select)
	uitest.Settles(t, tt, "the change")
	if selected.Peek() != "btn" {
		t.Errorf("selected %q", selected.Peek())
	}
	shows(t, tt, `"Pay"`)
	uitest.Click(t, tt, "Box box")
	uitest.Settles(t, tt, "the change")
	shows(t, tt, "No props")
	panics(t, `devtools: Inspector item "a" is blank or repeated`, func() {
		Inspector(fixed(Node{ID: "a", Tag: "A", Children: []Node{{ID: "a", Tag: "B"}}}), selected, InspectorOptions{})
	})
}

// inkEnd is a band's last inked column, or -1.
func inkEnd(img *image.RGBA, left, right, top, bottom float32) int {
	for x := int(right) - 1; x > int(left)+1; x-- {
		for y := int(top); y < int(bottom); y++ {
			p, bg := img.RGBAAt(x, y), img.RGBAAt(int(left)+1, y)
			if max(absDiff(p.R, bg.R), absDiff(p.G, bg.G), absDiff(p.B, bg.B)) > 60 {
				return x
			}
		}
	}
	return -1
}
