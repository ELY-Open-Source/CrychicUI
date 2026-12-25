package devtools

import (
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

func TestInspectorFoldsByKey(t *testing.T) {
	tree := Node{ID: "app", Tag: "App", Children: []Node{{ID: "btn", Tag: "Button"}}}
	tt := open(t, func() { Inspector(fixed(tree), ui.NewSignal(""), InspectorOptions{}) }, 480, 400)
	press := func(k ui.Key) {
		tt.Key(0, k)
		uitest.Rests(t, tt, "the key")
	}
	press(ui.KeyTab)
	press(ui.KeyHome)
	press(ui.KeyLeft)
	if tt.HasExactText("<Button>") {
		t.Error("Left leaves the branch open")
	}
	press(ui.KeyRight)
	if !tt.HasExactText("<Button>") {
		t.Error("Right leaves the branch shut")
	}
}

func TestInspectorShowsOutsidePick(t *testing.T) {
	tree := Node{ID: "app", Tag: "App", Children: []Node{{ID: "bar", Tag: "Bar", Children: []Node{{ID: "c", Tag: "Button"}}}}}
	selected := ui.NewSignal("")
	tt := open(t, func() { Inspector(fixed(tree), selected, InspectorOptions{}) }, 480, 400)
	for _, k := range []ui.Key{ui.KeyTab, ui.KeyHome, ui.KeyLeft} {
		tt.Key(0, k)
		uitest.Rests(t, tt, "the key")
	}
	selected.Set("c")
	uitest.Rests(t, tt, "the pick")
	if !tt.HasExactText("<Button>") {
		t.Fatal("the picked element stays folded away")
	}
	tt.Key(0, ui.KeyUp)
	uitest.Rests(t, tt, "the key")
	if a, _ := tt.AccessByRole(ui.RoleTreeItem, "Bar bar"); !a.Focused {
		t.Error("the keys do not start at the pick")
	}
}
