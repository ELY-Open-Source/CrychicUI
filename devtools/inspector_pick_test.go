package devtools

import (
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

// told is the tree item of that name.
func told(t *testing.T, tt *ui.Tester, name string) ui.AccessInfo {
	t.Helper()
	a, ok := tt.AccessByRole(ui.RoleTreeItem, name)
	if !ok {
		t.Fatalf("no tree item %q", name)
	}
	return a
}

func TestInspectorSelectionIsPick(t *testing.T) {
	tree := Node{ID: "app", Tag: "App", Children: []Node{{ID: "btn", Tag: "Button"}}}
	selected := ui.NewSignal("app")
	changes := 0
	tt := open(t, func() { Inspector(fixed(tree), selected, InspectorOptions{}).OnChange(func() { changes++ }) }, 480, 400)
	press := func(k ui.Key) {
		tt.Key(0, k)
		uitest.Rests(t, tt, "the key")
	}
	press(ui.KeyTab)
	press(ui.KeyDown)
	app, btn := told(t, tt, "App app"), told(t, tt, "Button btn")
	if !app.Selected || btn.Selected || !btn.Focused || changes != 0 {
		t.Errorf("after Down: App %v, Button %v, focus %v, changes %d", app.Selected, btn.Selected, btn.Focused, changes)
	}
	press(ui.KeyEnter)
	if selected.Peek() != "btn" || told(t, tt, "App app").Selected || !told(t, tt, "Button btn").Selected || changes != 1 {
		t.Errorf("Enter picked %q, changes %d", selected.Peek(), changes)
	}
	selected.Set("")
	uitest.Rests(t, tt, "the clearing")
	if told(t, tt, "App app").Selected || told(t, tt, "Button btn").Selected {
		t.Error("a cleared pick is still told as selected")
	}
	if a, _ := tt.AccessByRole(ui.RoleTree, "Inspector"); a.Multiselectable {
		t.Error("a single pick is told as many")
	}
}

func TestInspectorArrowClickFolds(t *testing.T) {
	tree := Node{ID: "app", Tag: "App", Children: []Node{{ID: "btn", Tag: "Button"}}}
	selected := ui.NewSignal("")
	tt := open(t, func() { Inspector(fixed(tree), selected, InspectorOptions{}) }, 480, 400)
	for _, shown := range []bool{false, true} {
		r := told(t, tt, "App app").Bounds
		// The fold follows 8 of padding, 12 wide.
		tt.ClickAt(ui.Point{X: r.X + 14, Y: r.Y + r.H/2})
		uitest.Rests(t, tt, "the click")
		if a := told(t, tt, "App app"); a.Expanded != shown || selected.Peek() != "" {
			t.Errorf("arrow click: open %v, want %v, picked %q", a.Expanded, shown, selected.Peek())
		}
	}
}
