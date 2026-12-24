package choice

import (
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestDropdown(t *testing.T) {
	plan := ui.NewSignal("Free")
	changes, changed := count()
	tt := uitest.Open(t, func() { Dropdown("Plan", []string{"Free", "Pro", "Team"}, plan).OnChange(changed) }, 300, 260)
	uitest.Click(t, tt, "Plan")
	uitest.Settles(t, tt, "Dropdown popup")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Team")
	tt.Frame()
	if plan.Peek() != "Team" || *changes != 1 || tt.HasText("Pro") {
		t.Fatalf("plan %q changes %d texts %q", plan.Peek(), *changes, tt.Texts())
	}
	uitest.Cues(t, before, sound.Select)
	for _, key := range []ui.Key{ui.KeyDown, ui.KeyUp, ui.KeyEnter} {
		tt.Key(0, key)
		tt.Frame()
	}
	if plan.Peek() != "Pro" || *changes != 2 {
		t.Errorf("keys chose %q, changes %d", plan.Peek(), *changes)
	}
}

func TestMultiDropdown(t *testing.T) {
	sel := texts()
	changes, changed := count()
	tt := uitest.Open(t, func() { MultiDropdown("Labels", []string{"Bug", "Docs", "UI"}, sel).OnChange(changed) }, 300, 260)
	uitest.Click(t, tt, "Labels")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Docs")
	uitest.Click(t, tt, "UI")
	if !slices.Equal(sel.Peek(), []string{"Docs", "UI"}) || *changes != 2 {
		t.Fatalf("selection %v changes %d", sel.Peek(), *changes)
	}
	if !tt.HasText("2") || !tt.HasText("Bug") {
		t.Errorf("count or open popup missing: %q", tt.Texts())
	}
	uitest.Cues(t, before, sound.Toggle, sound.Toggle)
	uitest.Settles(t, tt, "MultiDropdown count")
	rejects(t, `choice: MultiDropdown "" needs a label`, func() { MultiDropdown("", []string{"A"}, texts()) })
}

func TestPopupFollowsTriggerWidth(t *testing.T) {
	ran := 0
	for _, p := range []struct {
		name, row string
		view      func() ui.Element
	}{
		{"MultiDropdown", "Docs", func() ui.Element { return MultiDropdown("Pick", []string{"Bug", "Docs"}, texts()) }},
		{"SearchDropdown", "Rust", func() ui.Element {
			return SearchDropdown("Pick", []string{"Go", "Rust"}, ui.NewSignal("Go"), SearchDropdownOptions{})
		}},
		{"Dropdown", "Rust", func() ui.Element { return Dropdown("Pick", []string{"Go", "Rust"}, ui.NewSignal("Go")) }},
	} {
		ran++
		w := ui.NewSignal[float32](200)
		tt := uitest.Open(t, func() {
			ui.Column().Style(s.Width(w)).Children(func() { p.view().Style(s.Width(s.Fill)) })
		}, 600, 300)
		uitest.Click(t, tt, "Pick")
		tt.MoveTo(ui.Point{X: 590, Y: 290})
		tt.Advance(time.Second)
		w.Set(450)
		tt.Frame()
		tt.Advance(time.Second)
		if r := uitest.Find(t, tt, p.row); r.W < 430 {
			t.Errorf("%s row %v after widening to 450", p.name, r)
		}
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

func TestGroupedDropdown(t *testing.T) {
	city := ui.NewSignal("Paris")
	groups := []DropdownGroup{{"eu", "Europe", []string{"Paris", "Rome"}}, {"as", "Asia", []string{"Tokyo"}}}
	changes, changed := count()
	tt := uitest.Open(t, func() { GroupedDropdown("City", groups, city).OnChange(changed) }, 300, 300)
	uitest.Click(t, tt, "City")
	uitest.Find(t, tt, "Europe")
	uitest.Find(t, tt, "Asia")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Tokyo")
	if city.Peek() != "Tokyo" || *changes != 1 {
		t.Fatalf("city %q changes %d", city.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Select)
	rejects(t, `choice: GroupedDropdown "x" needs distinct, non-empty items`, func() {
		GroupedDropdown("x", []DropdownGroup{{"a", "A", []string{"P"}}, {"b", "B", []string{"P"}}}, city)
	})
	rejects(t, `choice: GroupedDropdown "x" groups need options`, func() { GroupedDropdown("x", []DropdownGroup{{"a", "A", nil}}, city) })
}

func TestSearchDropdown(t *testing.T) {
	lang := ui.NewSignal("Go")
	changes, changed := count()
	tt := uitest.Open(t, func() {
		SearchDropdown("Language", []string{"Go", "Rust", "Ruby"}, lang, SearchDropdownOptions{Empty: "Nothing"}).OnChange(changed)
	}, 300, 300)
	uitest.Click(t, tt, "Language")
	tt.Type("ru")
	uitest.Find(t, tt, "Ruby")
	before := uitest.Baseline()
	tt.Key(0, ui.KeyEnter)
	if lang.Peek() != "Rust" || *changes != 1 {
		t.Fatalf("lang %q changes %d", lang.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Select)
	uitest.Click(t, tt, "Language")
	tt.Frame()
	uitest.Find(t, tt, "Ruby")
	tt.Type("zz")
	uitest.Find(t, tt, "Nothing")
	uitest.Settles(t, tt, "SearchDropdown empty note")
}

func TestTreeDropdown(t *testing.T) {
	item := ui.NewSignal("docs")
	tree := []TreeItem{{"docs", "Docs", []TreeItem{{"guides", "Guides", nil}, {"api", "API", nil}}}, {"blog", "Blog", nil}}
	changes, changed := count()
	tt := uitest.Open(t, func() { TreeDropdown("Section", tree, item, TreeDropdownOptions{}).OnChange(changed) }, 300, 300)
	uitest.Click(t, tt, "Section")
	if tt.HasText("Guides") {
		t.Fatal("children shown before expanding")
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Expand Docs")
	uitest.Settles(t, tt, "TreeDropdown rows")
	uitest.Find(t, tt, "Collapse Docs")
	uitest.Click(t, tt, "API")
	tt.Advance(time.Second)
	if item.Peek() != "api" || *changes != 1 || !tt.HasExactText("API") {
		t.Fatalf("item %q changes %d texts %q", item.Peek(), *changes, tt.Texts())
	}
	uitest.Cues(t, before, sound.Tick, sound.Select)
	rejects(t, `choice: TreeDropdown "x" needs a label and a valid selection`, func() { TreeDropdown("x", tree, ui.NewSignal("API"), TreeDropdownOptions{}) })
	rejects(t, `choice: TreeDropdown "x" duplicate key a (keys must be unique)`, func() {
		TreeDropdown("x", []TreeItem{{"a", "A", []TreeItem{{"a", "B", nil}}}}, ui.NewSignal("a"), TreeDropdownOptions{})
	})
}

func TestCascade(t *testing.T) {
	tree := []TreeItem{{"fr", "France", []TreeItem{{"paris", "Paris", nil}, {"lyon", "Lyon", nil}}}, {"jp", "Japan", []TreeItem{{"tokyo", "Tokyo", nil}}}}
	path := texts()
	changes, changed := count()
	tt := uitest.Open(t, func() { Cascade("Place", tree, path).OnChange(changed) }, 500, 200)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Japan")
	uitest.Settles(t, tt, "Cascade column")
	uitest.Click(t, tt, "Tokyo")
	if !slices.Equal(path.Peek(), []string{"jp", "tokyo"}) {
		t.Fatalf("path %v", path.Peek())
	}
	uitest.Click(t, tt, "France")
	if !slices.Equal(path.Peek(), []string{"fr"}) || !tt.HasText("Lyon") || *changes != 3 {
		t.Fatalf("path %v changes %d texts %q", path.Peek(), *changes, tt.Texts())
	}
	tt.Advance(time.Second)
	if tt.HasText("Tokyo") {
		t.Errorf("the old column stays: %q", tt.Texts())
	}
	uitest.Cues(t, before, sound.Select, sound.Select, sound.Select)
	const leaves = `choice: Cascade "x" path leaves the tree`
	rejects(t, leaves, func() { Cascade("x", tree, texts("mars")) })
	bad := texts("fr", "lyon")
	later(t, leaves, func() { Cascade("x", tree, bad) }, func() { bad.Set([]string{"fr", "lyon", "bron"}) })
	rejects(t, `choice: Cascade "x" needs a label, items and a path`, func() { Cascade("x", tree, nil) })
}

func TestTransfer(t *testing.T) {
	left, right := texts("Alpha", "Beta"), texts("Gamma")
	changes, changed := count()
	tt := uitest.Open(t, func() { Transfer(left, right, TransferOptions{RightTitle: "Picked"}).OnChange(changed) }, 500, 260)
	uitest.Find(t, tt, "Available")
	uitest.Find(t, tt, "Picked")
	before := uitest.Baseline()
	a := uitest.Find(t, tt, "Alpha")
	uitest.Click(t, tt, "Alpha")
	if !slices.Equal(left.Peek(), []string{"Beta"}) || !slices.Equal(right.Peek(), []string{"Gamma", "Alpha"}) || *changes != 1 {
		t.Fatalf("left %v right %v changes %d", left.Peek(), right.Peek(), *changes)
	}
	if b := uitest.Find(t, tt, "Alpha"); b.X != a.X {
		t.Errorf("flight starts at %v, want %v", b, a)
	}
	uitest.Settles(t, tt, "Transfer flight")
	if b := uitest.Find(t, tt, "Alpha"); b.X <= a.X+100 {
		t.Errorf("Alpha landed at %v", b)
	}
	uitest.Click(t, tt, "Gamma")
	if !slices.Equal(left.Peek(), []string{"Beta", "Gamma"}) {
		t.Errorf("left %v", left.Peek())
	}
	uitest.Cues(t, before, sound.Drop, sound.Drop)
	rejects(t, "choice: Transfer needs both lists", func() { Transfer(texts("A"), nil, TransferOptions{}) })
	const twins = "choice: Transfer needs distinct, non-empty items"
	rejects(t, twins, func() { Transfer(texts("A"), texts("A"), TransferOptions{}) })
	later(t, twins, func() { Transfer(left, right, TransferOptions{}) }, func() { right.Set([]string{"Beta"}) })
}

// The only item crosses without the lists counting as empty.
func TestTransferMovesTheOnlyItem(t *testing.T) {
	left, right := texts("Alpha"), texts()
	changes, changed := count()
	tt := uitest.Open(t, func() { Transfer(left, right, TransferOptions{}).OnChange(changed) }, 500, 260)
	uitest.Click(t, tt, "Alpha")
	uitest.Rests(t, tt, "Transfer")
	if len(left.Peek()) != 0 || !slices.Equal(right.Peek(), []string{"Alpha"}) || *changes != 1 {
		t.Errorf("left %v right %v changes %d", left.Peek(), right.Peek(), *changes)
	}
	uitest.Click(t, tt, "Alpha")
	if !slices.Equal(left.Peek(), []string{"Alpha"}) || len(right.Peek()) != 0 || *changes != 2 {
		t.Errorf("back: left %v right %v changes %d", left.Peek(), right.Peek(), *changes)
	}
}
