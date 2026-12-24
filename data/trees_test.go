package data

import (
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestCheckTree(t *testing.T) {
	nodes := []Node{{"f", "Fruit", []Node{{"a", "Apple", nil}, {"p", "Pear", nil}}}, {"k", "Kale", nil}}
	checked := ui.NewSet[string]()
	changes, changed := count()
	tt := uitest.Open(t, func() { CheckTree("Food", nodes, checked).OnChange(changed) }, 400, 400)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Fruit")
	if !checked.PeekHas("a") || !checked.PeekHas("p") || checked.PeekLen() != 2 {
		t.Fatalf("parent check: %v", checked.PeekKeys())
	}
	uitest.Click(t, tt, "Apple")
	if checked.PeekHas("a") || !checked.PeekHas("p") {
		t.Fatalf("leaf uncheck failed")
	}
	uitest.Click(t, tt, "Fruit")
	if checked.PeekLen() != 2 || *changes != 3 {
		t.Errorf("mixed parent click: %v, changed %d", checked.PeekKeys(), *changes)
	}
	uitest.Cues(t, before, sound.Toggle, sound.Toggle, sound.Toggle)
	checked.Clear()
	tt.Frame()
	if tt.Checked("Fruit") || *changes != 3 {
		t.Errorf("app's clear: shown %v, changed %d", tt.Checked("Fruit"), *changes)
	}
	rejects(t, `data: CheckTree "x" names need text, no /, and no twins`, func() { CheckTree("x", []Node{{"1", "a/b", nil}}, checked) })
}

func TestDirTree(t *testing.T) {
	dirs := []Dir{{"s", "src", 12, []Dir{{"l", "lib", 4, nil}}}, {"d", "docs", 3, nil}}
	open, chosen := ui.NewSet[string](), ui.NewSignal("")
	changes, changed := count()
	tt := uitest.Open(t, func() { DirTree("Files", dirs, open, chosen, DirTreeOptions{}).OnChange(changed) }, 400, 400)
	if tt.HasText("lib") || !tt.HasText("12") {
		t.Fatalf("start %q", tt.Texts())
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Expand src")
	if !open.PeekHas("s") || !tt.HasText("lib") {
		t.Fatalf("open: %q", tt.Texts())
	}
	uitest.Settles(t, tt, "opened")
	uitest.Click(t, tt, "lib")
	if chosen.Peek() != "l" || *changes != 2 {
		t.Errorf("chose %q, changed %d", chosen.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Toggle, sound.Select)
	if _, ok := tt.AccessByRole(ui.RoleTree, "Files"); !ok {
		t.Error("no tree of that name")
	}
	chosen.Set("d")
	tt.Frame()
	if docs, ok := tt.AccessByRole(ui.RoleTreeItem, "docs"); !ok || !docs.Selected || *changes != 2 {
		t.Errorf("app's choice: %+v, changed %d", docs, *changes)
	}
	rejects(t, `data: DirTree "x" counts must not be negative`, func() { DirTree("x", []Dir{{"1", "a", -1, nil}}, open, chosen, DirTreeOptions{}) })
}

func decoded(t *testing.T, text string) func() any {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(text), &v); err != nil {
		t.Fatal(err)
	}
	return func() any { return v }
}

func TestJSONTree(t *testing.T) {
	v, open := decoded(t, `{"name":"Ada","age":36,"tags":["x"],"ok":true,"none":null}`), ui.NewSet[string]()
	changes, changed := count()
	tt := uitest.Open(t, func() { JSONTree("Payload", v, open, JSONTreeOptions{}).OnChange(changed) }, 400, 400)
	if !tt.HasText("{5}") || tt.HasText(`"Ada"`) {
		t.Fatalf("closed %q", tt.Texts())
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Expand $")
	uitest.Settles(t, tt, "opened")
	for _, want := range []string{`"Ada"`, "36", "true", "null", "[1]"} {
		if !tt.HasText(want) {
			t.Errorf("no %s in %q", want, tt.Texts())
		}
	}
	if !tinted(tt, uitest.Find(t, tt, `"Ada"`), s.Palette.Success) {
		t.Error("strings are not in the success color")
	}
	uitest.Cues(t, before, sound.Toggle)
	open.Clear()
	tt.Frame()
	uitest.Rests(t, tt, "closed")
	if tt.HasText("36") || *changes != 1 {
		t.Errorf("app's close %q, changed %d", tt.Texts(), *changes)
	}
	rejects(t, "data: JSONTree cannot show int", func() { JSONTree("x", func() any { return 3 }, open, JSONTreeOptions{}) })
}

func TestJSONTreeSlashKeys(t *testing.T) {
	v, open := decoded(t, `{"a":{"b":{"x":1}},"a/b":{"y":2}}`), ui.NewSet[string]()
	tt := uitest.Open(t, func() { JSONTree("Payload", v, open, JSONTreeOptions{}) }, 400, 400)
	for _, k := range []string{"$", "a", "b"} {
		uitest.Click(t, tt, "Expand "+k)
		uitest.Settles(t, tt, k)
	}
	if !slices.Contains(tt.Texts(), "x") || slices.Contains(tt.Texts(), "y") {
		t.Errorf("shows %q", tt.Texts())
	}
}

func TestKVTable(t *testing.T) {
	changes, changed := count()
	tt := uitest.Open(t, func() {
		KVTable("Server", []Pair{{"Host", "a.dev"}, {"Port", "443"}}, KVTableOptions{}).OnChange(changed)
	}, 500, 300)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Copy Port")
	if tt.Clipboard() != "443" || *changes != 1 || !moving(tt) {
		t.Fatalf("copy: %q, changed %d", tt.Clipboard(), *changes)
	}
	tt.Advance(500 * time.Millisecond)
	if !tinted(tt, uitest.Find(t, tt, "Copy Port"), s.Palette.Success) {
		t.Error("no check after copying")
	}
	// The check holds 1.5 s, then crossfades back.
	uitest.Rests(t, tt, "check")
	if tinted(tt, uitest.Find(t, tt, "Copy Port"), s.Palette.Success) {
		t.Error("check did not turn back")
	}
	uitest.Cues(t, before, sound.Pop)
	rejects(t, `data: KVTable "x" items need distinct text`, func() { KVTable("x", []Pair{{"a", "1"}, {"a", "2"}}, KVTableOptions{}) })
}

func TestPropertyGrid(t *testing.T) {
	name, visible, size := ui.NewSignal("Box"), ui.NewSignal(false), ui.NewSignal(10.0)
	changes, changed := count()
	tt := uitest.Open(t, func() {
		PropertyGrid("Layer", []Property{{Name: "Name", Value: name}, {Name: "Visible", Value: visible},
			{Name: "Size", Value: size, Min: 0, Max: 100}}).OnChange(changed)
	}, 500, 300)
	uitest.Settles(t, tt, "grid")
	before := uitest.Baseline()
	// Name texts match the editors' labels: go by Tab.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	if !visible.Peek() {
		t.Fatal("switch did not flip")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	tt.Type("2")
	if name.Peek() != "Box2" {
		t.Fatalf("name %q", name.Peek())
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyUp)
	if size.Peek() != 11 || *changes != 3 {
		t.Errorf("size %v, changed %d", size.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Tick, sound.Tick, sound.Tick)
	visible.Set(false)
	size.Set(50)
	tt.Frame()
	if !tt.HasText("50") || *changes != 3 {
		t.Errorf("app's values %q, changed %d", tt.Texts(), *changes)
	}
	rejects(t, `data: PropertyGrid "x" number "n" needs finite Min < Max, Step and value`, func() {
		PropertyGrid("x", []Property{{Name: "n", Value: ui.NewSignal(5.0), Min: 10, Max: 1}})
	})
	rejects(t, `data: PropertyGrid "x" cannot edit *reactive.Signal[int]`, func() { PropertyGrid("x", []Property{{Name: "n", Value: ui.NewSignal(5)}}) })
}
