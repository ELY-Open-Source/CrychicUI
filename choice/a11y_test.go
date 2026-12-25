package choice

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// told finds the first element of role and name.
func told(tt *ui.Tester, role ui.AccessRole, name string) (ui.AccessInfo, bool) {
	for _, a := range tt.AccessAll() {
		if a.Role == role && a.Name == name {
			return a, true
		}
	}
	return ui.AccessInfo{}, false
}

// openByKey tabs to the trigger and presses Enter.
func openByKey(tt *ui.Tester) {
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)
}

func TestSelectListHasTheLabel(t *testing.T) {
	groups := []DropdownGroup{{"g", "Group", []string{"Pear"}}}
	ran := 0
	for name, view := range map[string]func(v *ui.Signal[string]){
		"Dropdown":        func(v *ui.Signal[string]) { Dropdown("Fruit", []string{"Pear"}, v) },
		"GroupedDropdown": func(v *ui.Signal[string]) { GroupedDropdown("Fruit", groups, v) },
	} {
		t.Run(name, func(t *testing.T) {
			ran++
			sel := ui.NewSignal("Pear")
			tt := uitest.Open(t, func() { view(sel) }, 300, 300)
			openByKey(tt)
			if _, ok := told(tt, ui.RoleList, "Fruit"); !ok {
				t.Error("no list named Fruit")
			}
		})
	}
	if ran == 0 {
		t.Error("no case ran")
	}
}

func TestTreeDropdownIsATree(t *testing.T) {
	tree := []TreeItem{{"d", "Docs", []TreeItem{{"a", "API", nil}}}}
	for _, rtl := range []bool{false, true} {
		sel := ui.NewSignal("d")
		tt := uitest.Open(t, func() {
			TreeDropdown("Section", tree, sel, TreeDropdownOptions{})
		}, 300, 300)
		if rtl {
			tt.SetDirection(ui.RightToLeft)
		}
		openByKey(tt)
		if _, ok := told(tt, ui.RoleTree, "Section"); !ok {
			t.Fatal("no tree named Section")
		}
		open, shut := ui.KeyRight, ui.KeyLeft
		if rtl {
			open, shut = shut, open
		}
		expanded := func(want bool) {
			t.Helper()
			a, ok := told(tt, ui.RoleTreeItem, "Docs")
			if !ok || a.Level != 1 || !a.Expandable || a.Expanded != want || !a.Focused {
				t.Fatalf("rtl %v: branch %+v, want expanded %v and focused", rtl, a, want)
			}
		}
		expanded(false)
		tt.Key(0, shut)
		expanded(false)
		before := uitest.Baseline()
		tt.Key(0, open)
		tt.Advance(time.Second)
		expanded(true)
		if a, ok := told(tt, ui.RoleTreeItem, "API"); !ok || a.Level != 2 || a.Expandable {
			t.Errorf("rtl %v: child %+v, want a leaf at level 2", rtl, a)
		}
		uitest.Cues(t, before, sound.Tick)
		tt.Key(0, shut)
		tt.Advance(time.Second)
		expanded(false)
	}
}

func TestMultiDropdownTakesTheFocus(t *testing.T) {
	sel := ui.NewSignalFunc[[]string](nil, nil)
	tt := uitest.Open(t, func() { MultiDropdown("Labels", []string{"Bug", "Docs"}, sel) }, 300, 300)
	openByKey(tt)
	if a, ok := told(tt, ui.RoleCheckBox, "Bug"); !ok || !a.Focused {
		t.Fatalf("first row %+v is not focused", a)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if a, ok := told(tt, ui.RoleButton, "Labels"); !ok || !a.Focused || a.Expanded {
		t.Errorf("after Escape the opener is %+v", a)
	}
}

func TestTreeDropdownKeys(t *testing.T) {
	tree := []TreeItem{{"d", "Docs", []TreeItem{{"a", "API", nil}}}, {"b", "Blog", nil}}
	sel := ui.NewSignal("d")
	changes := 0
	tt := uitest.Open(t, func() {
		TreeDropdown("Section", tree, sel, TreeDropdownOptions{}).OnChange(func() { changes++ })
		ui.Button("Next")
	}, 300, 400)
	trigger := func() ui.AccessInfo {
		t.Helper()
		a, ok := told(tt, ui.RolePopUpButton, "Section")
		if !ok {
			t.Fatal("no trigger")
		}
		return a
	}
	for _, choose := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		sel.Set("d")
		tt.Frame()
		if !trigger().Focused {
			tt.Key(0, ui.KeyTab)
		}
		tt.Key(0, ui.KeyDown)
		tt.Advance(time.Second)
		tt.Key(0, ui.KeyDown)
		if sel.Peek() != "d" {
			t.Fatalf("moving chose %q", sel.Peek())
		}
		was := changes
		tt.Key(0, choose)
		tt.Advance(time.Second)
		if sel.Peek() != "b" || changes != was+1 || !trigger().Focused || trigger().Expanded {
			t.Fatalf("key %v: chose %q, %d changes, trigger %+v", choose, sel.Peek(), changes-was, trigger())
		}
	}
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)
	tt.Key(0, ui.KeyTab)
	tt.Advance(time.Second)
	if a, ok := told(tt, ui.RoleButton, "Next"); !ok || !a.Focused || trigger().Expanded {
		t.Errorf("Tab leaves %+v, trigger expanded %v", a, trigger().Expanded)
	}
}

// The pointer highlights and first letters choose, as before.
func TestTreeDropdownPointerAndLetters(t *testing.T) {
	tree := []TreeItem{{"a", "Alpha", nil}, {"b", "Bravo", nil}, {"c", "Cocoa", nil}}
	sel := ui.NewSignal("a")
	tt := uitest.Open(t, func() { TreeDropdown("Pick", tree, sel, TreeDropdownOptions{}) }, 300, 400)
	openByKey(tt)
	marked := func(name string) {
		t.Helper()
		if a, ok := told(tt, ui.RoleTreeItem, name); !ok || !a.Selected {
			t.Errorf("%s is not highlighted: %v %v", name, a.Selected, ok)
		}
	}
	r := uitest.Find(t, tt, "Bravo")
	tt.MoveTo(r.Center())
	tt.MoveTo(ui.Point{X: r.Center().X + 2, Y: r.Center().Y})
	tt.Advance(time.Second)
	marked("Bravo")
	tt.Key(0, ui.KeyC)
	tt.Advance(time.Second)
	marked("Cocoa")
	if sel.Peek() != "a" {
		t.Errorf("highlighting chose %q", sel.Peek())
	}
}
