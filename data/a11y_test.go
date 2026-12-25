package data

import (
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

// roles counts the elements of each role.
func roles(tt *ui.Tester) map[ui.AccessRole]int {
	n := map[ui.AccessRole]int{}
	for _, a := range tt.AccessAll() {
		n[a.Role]++
	}
	return n
}

// focused is the element screen readers have the focus on.
func focused(tt *ui.Tester) ui.AccessInfo {
	for _, a := range tt.AccessAll() {
		if a.Focused {
			return a
		}
	}
	return ui.AccessInfo{}
}

// press taps a key and settles what it starts.
func press(t *testing.T, tt *ui.Tester, k ui.Key) {
	t.Helper()
	tt.Key(0, k)
	uitest.Rests(t, tt, "the key")
}

// branch checks the focused tree item and its fold.
func branch(t *testing.T, tt *ui.Tester, name string, open bool) {
	t.Helper()
	a := focused(tt)
	if a.Role != ui.RoleTreeItem || a.Name != name || !a.Expandable || a.Expanded != open {
		t.Errorf("focus on %v %q, expands %v, open %v; want tree item %q, open %v", a.Role, a.Name, a.Expandable, a.Expanded, name, open)
	}
}

func TestTablesToldAsTables(t *testing.T) {
	cols := []Column{{Title: "Name"}, {Title: "Role"}}
	items := list("Ada", "Grace")
	key := func(s string) string { return s }
	cell := func(s string, _ int) { ui.Text(s) }
	lines := []Line{{ID: "1", Cells: []string{"Ada", "Math"}}}
	for _, c := range []struct {
		name  string
		view  func()
		rows  int
		heads int
	}{
		{"SelectTable", func() { SelectTable("P", cols, items, key, ui.NewSet[string](), cell, SelectTableOptions{}) }, 3, 3},
		{"SelectTable scrolled", func() {
			SelectTable("P", cols, items, key, ui.NewSet[string](), cell, SelectTableOptions{Height: 200})
		}, 3, 3},
		{"ExpandTable", func() {
			ExpandTable("P", cols, items, key, ui.NewSet("Ada"), cell, func(s string) { ui.Text(s) }, ExpandTableOptions{})
		}, 4, 3},
		{"EditTable", func() { EditTable("P", cols, ui.NewSignalFunc(lines, nil), ui.NewSignal(Cell{}), EditTableOptions{}) }, 2, 2},
		{"TreeTable", func() {
			TreeTable("P", cols, list(TreeRow{ID: "a", Cells: []string{"Ada", "Math"}}), ui.NewSet[string](), TreeTableOptions{})
		}, 2, 2},
		{"EmptyTable", func() { EmptyTable("P", cols, "None", "Add", func() {}, EmptyTableOptions{}) }, 1, 2},
		{"CSVPreview", func() { CSVPreview("P", "Name,Role\nAda,Math", ui.NewSignal(true), CSVPreviewOptions{}) }, 2, 2},
		{"TotalsRow", func() { TotalsRow("P", cols, list(int64(3)).Get, TotalsRowOptions{}) }, 1, 0},
		{"Paginated", func() { Paginated("P", cols, items, key, cell, ui.NewSignal(0), PaginatedOptions{}) }, 3, 2},
		{"KVTable", func() { KVTable("P", list(Pair{"Region", "eu"}), KVTableOptions{}) }, 1, 1},
		{"Spreadsheet", func() { Spreadsheet("P", ui.NewSignalFunc(lines, nil), ui.NewSignal(Cell{"1", 0})) }, 2, 4},
	} {
		tt := uitest.Open(t, c.view, 500, 400)
		n := roles(tt)
		heads := n[ui.RoleColumnHeader] + n[ui.RoleRowHeader]
		if n[ui.RoleTable]+n[ui.RoleGrid] != 1 || n[ui.RoleRow] != c.rows || heads != c.heads || n[ui.RoleCell] == 0 && c.name != "EmptyTable" {
			t.Errorf("%s: tables %d, rows %d, heads %d, cells %d", c.name, n[ui.RoleTable]+n[ui.RoleGrid], n[ui.RoleRow], heads, n[ui.RoleCell])
		}
	}
}

func TestDirTreeByKeys(t *testing.T) {
	dirs := []Dir{{"d", "Documents", 2, []Dir{{"i", "Invoices", 1, nil}}}}
	open, chosen := ui.NewSet[string](), ui.NewSignal("")
	changes, changed := count()
	tt := uitest.Open(t, func() {
		DirTree("Folders", dirs, open, chosen, DirTreeOptions{}).OnChange(changed)
		ui.Button("Next")
	}, 400, 400)
	press(t, tt, ui.KeyTab)
	press(t, tt, ui.KeyHome)
	branch(t, tt, "Documents", false)
	press(t, tt, ui.KeyRight)
	branch(t, tt, "Documents", true)
	if !open.PeekHas("d") || *changes != 1 || chosen.Peek() != "" {
		t.Fatalf("open %v, changes %d, chosen %q", open.PeekKeys(), *changes, chosen.Peek())
	}
	press(t, tt, ui.KeyEnter)
	if chosen.Peek() != "d" || !focused(tt).Selected || *changes != 2 {
		t.Errorf("Enter chose %q, changes %d", chosen.Peek(), *changes)
	}
	open.Delete("d")
	uitest.Rests(t, tt, "the app's fold")
	branch(t, tt, "Documents", false)
	if *changes != 2 {
		t.Errorf("the app's fold reported: %d", *changes)
	}
	chosen.Set("")
	tt.Frame()
	if focused(tt).Selected {
		t.Error("an unchosen folder is told as selected")
	}
	press(t, tt, ui.KeyTab)
	if a := focused(tt); a.Role != ui.RoleButton || a.Name != "Next" {
		t.Errorf("Tab stops inside the tree: %q", a.Name)
	}
}

func TestJSONTreeByKeys(t *testing.T) {
	open := ui.NewSet("$")
	changes, changed := count()
	v := func() any { return map[string]any{"a": 1.0} }
	tt := uitest.Open(t, func() { JSONTree("Payload", v, open, JSONTreeOptions{}).OnChange(changed) }, 400, 400)
	press(t, tt, ui.KeyTab)
	press(t, tt, ui.KeyHome)
	branch(t, tt, "$", true)
	press(t, tt, ui.KeyLeft)
	branch(t, tt, "$", false)
	if open.PeekHas("$") || *changes != 1 {
		t.Errorf("open %v, changes %d", open.PeekKeys(), *changes)
	}
	press(t, tt, ui.KeyEnter)
	branch(t, tt, "$", true)
	if !open.PeekHas("$") || *changes != 2 {
		t.Errorf("Enter: open %v, changes %d", open.PeekKeys(), *changes)
	}
}

func TestCheckTreeByKeys(t *testing.T) {
	nodes := []Node{{"f", "Fruit", []Node{{"a", "Apple", nil}}}}
	checked := ui.NewSet[string]()
	changes, changed := count()
	tt := uitest.Open(t, func() { CheckTree("Food", nodes, checked).OnChange(changed) }, 400, 400)
	press(t, tt, ui.KeyTab)
	press(t, tt, ui.KeyHome)
	branch(t, tt, "Fruit", true)
	press(t, tt, ui.KeySpace)
	if !checked.PeekHas("a") || !focused(tt).Selected || *changes != 1 {
		t.Errorf("Space: %v, changes %d", checked.PeekKeys(), *changes)
	}
	press(t, tt, ui.KeyEnter)
	if checked.PeekLen() != 0 || focused(tt).Selected || *changes != 2 {
		t.Errorf("Enter: %v, changes %d", checked.PeekKeys(), *changes)
	}
	press(t, tt, ui.KeyLeft)
	branch(t, tt, "Fruit", false)
}

// item is the tree item of that name.
func item(t *testing.T, tt *ui.Tester, name string) ui.AccessInfo {
	t.Helper()
	a, ok := tt.AccessByRole(ui.RoleTreeItem, name)
	if !ok {
		t.Fatalf("no tree item %q", name)
	}
	return a
}

// clean checks that the reactive diagnostics are empty.
func clean(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if n := len(tt.Untracked()) + len(tt.OwnedWrites()) + len(tt.StaticEffects()) + len(tt.StoreWrites()); n != 0 {
		t.Error("reactive faults:", tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects(), tt.StoreWrites())
	}
}

func TestCheckTreeSelectionIsTicks(t *testing.T) {
	nodes := []Node{{"a", "Apple", nil}, {"b", "Banana", nil}}
	checked := ui.NewSet("a")
	tt := uitest.Open(t, func() { CheckTree("Food", nodes, checked) }, 400, 400)
	press(t, tt, ui.KeyTab)
	press(t, tt, ui.KeyDown)
	if a, b := item(t, tt, "Apple"), item(t, tt, "Banana"); !a.Selected || b.Selected || !b.Focused {
		t.Errorf("after Down: Apple %v, Banana %v, focus %v", a.Selected, b.Selected, b.Focused)
	}
	uitest.Click(t, tt, "Banana")
	press(t, tt, ui.KeyUp)
	if a, b := item(t, tt, "Apple"), item(t, tt, "Banana"); !a.Selected || !b.Selected {
		t.Errorf("after click, Up: Apple %v, Banana %v", a.Selected, b.Selected)
	}
	checked.Clear()
	tt.Frame()
	if item(t, tt, "Apple").Selected || item(t, tt, "Banana").Selected {
		t.Error("unticked rows are told selected")
	}
	clean(t, tt)
}

func TestCheckTreeFirstRowByKeys(t *testing.T) {
	for _, k := range []ui.Key{ui.KeySpace, ui.KeyEnter} {
		checked := ui.NewSet[string]()
		tt := uitest.Open(t, func() {
			CheckTree("Food", []Node{{"a", "Apple", nil}, {"b", "Banana", nil}}, checked)
		}, 400, 400)
		press(t, tt, ui.KeyTab)
		press(t, tt, k)
		if !checked.PeekHas("a") || checked.PeekLen() != 1 {
			t.Errorf("Tab, %v ticks %v", k, checked.PeekKeys())
		}
	}
}

func TestDirTreeSelectionIsChoice(t *testing.T) {
	dirs := []Dir{{"d", "Documents", 2, nil}, {"p", "Photos", 1, nil}}
	chosen := ui.NewSignal("d")
	tt := uitest.Open(t, func() { DirTree("Folders", dirs, ui.NewSet[string](), chosen, DirTreeOptions{}) }, 400, 400)
	press(t, tt, ui.KeyTab)
	press(t, tt, ui.KeyEnd)
	d, p := item(t, tt, "Documents"), item(t, tt, "Photos")
	if !d.Selected || p.Selected || !p.Focused {
		t.Errorf("after End: Documents %v, Photos %v, focus %v", d.Selected, p.Selected, p.Focused)
	}
	if a, _ := tt.AccessByRole(ui.RoleTree, "Folders"); a.Multiselectable {
		t.Error("a single choice is told as many")
	}
	clean(t, tt)
}

func TestDirTreeClickThenArrows(t *testing.T) {
	dirs := []Dir{{"d", "Documents", 2, nil}, {"p", "Photos", 1, nil}}
	for _, start := range []string{"", "d"} {
		chosen := ui.NewSignal(start)
		tt := uitest.Open(t, func() { DirTree("Folders", dirs, ui.NewSet[string](), chosen, DirTreeOptions{}) }, 400, 400)
		press(t, tt, ui.KeyTab)
		press(t, tt, ui.KeyEnd)
		uitest.Click(t, tt, "Documents")
		uitest.Rests(t, tt, "the click")
		press(t, tt, ui.KeyDown)
		if a := focused(tt); a.Role != ui.RoleTreeItem || a.Name != "Photos" {
			t.Errorf("chosen %q: click, Down focuses %v %q", start, a.Role, a.Name)
		}
	}
}

func TestTreeArrowClickKeepsTreeFocus(t *testing.T) {
	dirs := []Dir{{"d", "Documents", 2, []Dir{{"i", "Invoices", 1, nil}}}}
	open := ui.NewSet[string]()
	tt := uitest.Open(t, func() { DirTree("Folders", dirs, open, ui.NewSignal(""), DirTreeOptions{}) }, 400, 400)
	uitest.Click(t, tt, "Expand Documents")
	uitest.Rests(t, tt, "the click")
	press(t, tt, ui.KeyDown)
	if a := focused(tt); !open.PeekHas("d") || a.Role != ui.RoleTreeItem || a.Name != "Invoices" {
		t.Errorf("open %v, arrow click, Down focuses %v %q", open.PeekKeys(), a.Role, a.Name)
	}
}

func TestCheckTreeBoxClickKeepsTreeFocus(t *testing.T) {
	checked := ui.NewSet[string]()
	tt := uitest.Open(t, func() {
		CheckTree("Food", []Node{{"a", "Apple", nil}, {"b", "Banana", nil}}, checked)
	}, 400, 400)
	// The box sits past the fold's room in the row.
	r := item(t, tt, "Apple").Bounds
	tt.ClickAt(ui.Point{X: r.X + 32, Y: r.Y + r.H/2})
	uitest.Rests(t, tt, "the click")
	press(t, tt, ui.KeyDown)
	if a := focused(tt); !checked.PeekHas("a") || a.Role != ui.RoleTreeItem || a.Name != "Banana" {
		t.Errorf("ticked %v, box click, Down focuses %v %q", checked.PeekKeys(), a.Role, a.Name)
	}
}

// list is a caller's list; every Set wakes its readers.
func list[T any](items ...T) *ui.Signal[[]T] { return ui.NewSignalFunc(items, nil) }
