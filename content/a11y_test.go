package content

import (
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

func TestDocSidebarTreeItems(t *testing.T) {
	current := ui.NewSignal("quick")
	changes := new(int)
	tt := open(t, func() { changes = edits(DocSidebar(sections(), current)) }, 400, 500)
	press := func(k ui.Key, name string, level int, open bool) {
		t.Helper()
		tt.Key(0, k)
		uitest.Rests(t, tt, "the key")
		for _, a := range tt.AccessAll() {
			if a.Focused {
				if a.Role != ui.RoleTreeItem || a.Name != name || a.Level != level || a.Expanded != open {
					t.Errorf("focus on %v %q level %d open %v; want %q level %d open %v", a.Role, a.Name, a.Level, a.Expanded, name, level, open)
				}
				return
			}
		}
		t.Errorf("no focus; want %q", name)
	}
	press(ui.KeyTab, "Getting started", 1, true)
	press(ui.KeyLeft, "Getting started", 1, false)
	press(ui.KeyRight, "Getting started", 1, true)
	press(ui.KeyRight, "Introduction", 2, false)
	press(ui.KeyDown, "Quickstart", 2, false)
	press(ui.KeyUp, "Introduction", 2, false)
	press(ui.KeyLeft, "Getting started", 1, true)
	press(ui.KeyEnd, "Kilns", 1, false)
	press(ui.KeyHome, "Getting started", 1, true)
	press(ui.KeyDown, "Introduction", 2, false)
	press(ui.KeyEnter, "Introduction", 2, false)
	if current.Peek() == "quick" {
		t.Error("Enter opens no page")
	}
	changed(t, changes, 3)
}
