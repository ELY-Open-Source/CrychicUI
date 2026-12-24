package data

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestPinnedTable(t *testing.T) {
	var cols []Column
	for i := range 6 {
		cols = append(cols, Column{Title: fmt.Sprintf("C%d", i), Width: 120})
	}
	key := func(i int) int { return i }
	tt := uitest.Open(t, func() {
		PinnedTable("Wide", cols, []int{0, 1, 2}, key, func(r, col int) { ui.Text(fmt.Sprintf("r%dc%d", r, col)) })
	}, 400, 300)
	pin, far := uitest.Find(t, tt, "r1c0"), uitest.Find(t, tt, "r1c1")
	tt.Scroll(ui.Point{X: far.X, Y: far.Y}, 300, 0)
	tt.Frame()
	if p := uitest.Find(t, tt, "r1c0"); p.X != pin.X {
		t.Errorf("pinned cell moved from %v to %v", pin.X, p.X)
	}
	if f, ok := tt.Find("r1c1"); ok && f.W > 0 && f.X >= far.X {
		t.Errorf("rest did not scroll: %v then %v", far, f)
	}
	if a, b := uitest.Find(t, tt, "r2c0"), uitest.Find(t, tt, "r2c5"); a.Y != b.Y {
		t.Errorf("row 2 misaligned: %v and %v", a.Y, b.Y)
	}
	rejects(t, `data: PinnedTable "x" columns need widths`, func() { PinnedTable("x", nameAge, []int{1}, key, func(int, int) {}) })
}

func TestTotalsRow(t *testing.T) {
	sums := ui.NewSignalFunc([]int64{10, 7}, nil)
	tt := uitest.Open(t, func() {
		TotalsRow("Totals", []Column{{Title: "Item"}, {Title: "Qty"}, {Title: "Cost"}}, sums.Get, TotalsRowOptions{})
	}, 500, 100)
	if !tt.HasText("Total") || !tt.HasText("10") {
		t.Fatalf("shows %q", tt.Texts())
	}
	uitest.Rests(t, tt, "sums")
	sums.Set([]int64{11, 7})
	tt.Frame()
	uitest.Settles(t, tt, "roll")
	if !tt.HasText("11") {
		t.Errorf("shows %q", tt.Texts())
	}
	rejects(t, `data: TotalsRow "x" needs a sum per column after the first`, func() {
		TotalsRow("x", nameAge[:1], func() []int64 { return []int64{1} }, TotalsRowOptions{})
	})
}

func TestHeatTable(t *testing.T) {
	values := ui.NewSignalFunc([][]float64{{0, 10}}, nil)
	tt := uitest.Open(t, func() { HeatTable("Load", []string{"Mon"}, []string{"AM", "PM"}, values.Get, HeatTableOptions{}) }, 500, 200)
	uitest.Rests(t, tt, "heat")
	th := ui.LightTheme()
	hot := th.Resolve(s.Palette.Background).Mix(th.Resolve(s.Palette.Accent), 0.76)
	am, pm := uitest.Find(t, tt, "Mon, AM"), uitest.Find(t, tt, "Mon, PM")
	if tinted(tt, am, hot) || !tinted(tt, pm, hot) {
		t.Errorf("the high cell is not the hot one")
	}
	values.Set([][]float64{{10, 0}})
	tt.Frame()
	if tinted(tt, am, hot) {
		t.Error("tint jumped instead of animating")
	}
	uitest.Settles(t, tt, "tint")
	if !tinted(tt, am, hot) {
		t.Error("AM did not heat")
	}
	rejects(t, `data: HeatTable "x" values must be finite`, func() {
		HeatTable("x", []string{"a"}, []string{"b"}, func() [][]float64 { return [][]float64{{math.NaN()}} }, HeatTableOptions{})
	})
}

func TestMatrix(t *testing.T) {
	marks := ui.NewSet[Mark]()
	changes, changed := count()
	tt := uitest.Open(t, func() {
		Matrix("Access", []string{"Ada", "Grace"}, []string{"Read", "Write"}, marks, MatrixOptions{}).OnChange(changed)
	}, 500, 300)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Grace, Write")
	if !marks.PeekHas(Mark{"Grace", "Write"}) || marks.PeekLen() != 1 {
		t.Fatalf("marks %v", marks.PeekKeys())
	}
	uitest.Click(t, tt, "Grace, Write")
	if marks.PeekLen() != 0 || *changes != 2 {
		t.Errorf("marks %v, changed %d", marks.PeekKeys(), *changes)
	}
	uitest.Cues(t, before, sound.Toggle, sound.Toggle)
	marks.Add(Mark{"Ada", "Read"})
	tt.Frame()
	if !tt.Checked("Ada, Read") || *changes != 2 {
		t.Errorf("app's mark: shown %v, changed %d", tt.Checked("Ada, Read"), *changes)
	}
}

func TestPaginated(t *testing.T) {
	var rows []int
	for i := range 25 {
		rows = append(rows, i)
	}
	key, cell := func(i int) int { return i }, func(r, col int) { ui.Text(fmt.Sprintf("p%d-%d", r, col)) }
	page := ui.NewSignal(0)
	changes, changed := count()
	tt := uitest.Open(t, func() { Paginated("People", nameAge, rows, key, cell, page, PaginatedOptions{}).OnChange(changed) }, 500, 600)
	if !tt.HasText("p9-0") || tt.HasText("p10-0") || !tt.HasText("Page 1 of 3") {
		t.Fatalf("page 1 %q", tt.Texts())
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Next page")
	// The old page shows first; both fade by 50 ms.
	tt.Advance(50 * time.Millisecond)
	if page.Peek() != 1 || tinted(tt, uitest.Find(t, tt, "p10-0"), s.Palette.Text) {
		t.Fatalf("page %d did not fade in: %q", page.Peek(), tt.Texts())
	}
	uitest.Settles(t, tt, "fade")
	if !tinted(tt, uitest.Find(t, tt, "p10-0"), s.Palette.Text) {
		t.Fatal("page 2 never showed")
	}
	uitest.Click(t, tt, "Next page")
	if !tt.Focused("Previous page") {
		t.Error("the last step lost the focus")
	}
	uitest.Click(t, tt, "Next page")
	if page.Peek() != 2 || !tt.HasText("p24-0") || *changes != 2 {
		t.Errorf("last page %d, changed %d", page.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Tick, sound.Tick)
	page.Set(0)
	tt.Frame()
	if !tt.HasText("p0-0") || *changes != 2 {
		t.Errorf("app's page %q, changed %d", tt.Texts(), *changes)
	}
	const bad = `data: Paginated "x" page 3 is not among 3`
	rejects(t, bad, func() { Paginated("x", nameAge, rows, key, cell, ui.NewSignal(3), PaginatedOptions{}) })
	at := ui.NewSignal(0)
	later(t, bad, func() { Paginated("x", nameAge, rows, key, cell, at, PaginatedOptions{}) }, func() { at.Set(3) })
}

func TestDiffListAndInventory(t *testing.T) {
	tt := uitest.Open(t, func() {
		DiffList("Changes", []DiffItem{{"1", ChangeAdded, "logo.svg"}, {"2", ChangeRemoved, "old.png"}}, DiffListOptions{})
		Inventory("Stock", []Stock{{"A-1", "Bolts", 2, 100}, {"A-2", "Nuts", 90, 100}}, InventoryOptions{})
	}, 700, 400)
	uitest.Settles(t, tt, "lists")
	if !tt.HasText("logo.svg") || !tt.HasText("2 / 100") {
		t.Fatalf("shows %q", tt.Texts())
	}
	if !tinted(tt, uitest.Find(t, tt, "Added"), s.Palette.Success) {
		t.Error("added mark is not green")
	}
	if band(tt, uitest.Find(t, tt, "Bolts"), s.Palette.Danger) == 0 || band(tt, uitest.Find(t, tt, "Nuts"), s.Palette.Success) == 0 {
		t.Error("stock bars are not colored by level")
	}
	rejects(t, `data: Inventory "x" counts need 0 to a positive Max`, func() { Inventory("x", []Stock{{"a", "b", 5, 4}}, InventoryOptions{}) })
	rejects(t, `data: DiffList "x" items need text and a known change`, func() { DiffList("x", []DiffItem{{"1", 9, "a"}}, DiffListOptions{}) })
}
