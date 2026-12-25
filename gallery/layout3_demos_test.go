package gallery

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestWorkspaceDemoLogsItsLayout(t *testing.T) {
	i := slices.IndexFunc(Entries(), func(e Entry) bool { return e.Name == "Workspace" })
	_, tt := open(t, Entries()[i].Path())
	tt.Advance(time.Second)
	click := func(name string) {
		t.Helper()
		if err := tt.Click(name); err != nil {
			t.Fatal(err)
		}
		tt.Advance(time.Second)
	}
	click("Preview")
	if !tt.HasText("Workspace: groups: files search | invoice preview | terminal") {
		t.Errorf("log strip lacks the pick: %q", tt.Texts())
	}
	tab, ok := tt.AccessByRole(ui.RoleTab, "Preview")
	if !ok || !tab.Selected && !tab.Checked {
		t.Fatalf("preview not chosen: %+v", tab)
	}
	tt.Key(0, ui.KeyDelete)
	tt.Advance(time.Second)
	if !tt.HasText("Workspace: groups: files search | invoice | terminal") {
		t.Errorf("log strip lacks the close: %q", tt.Texts())
	}
	click("Reset layout")
	if _, ok := tt.AccessByRole(ui.RoleTab, "Preview"); !ok {
		t.Error("reset did not bring the panel back")
	}
}
