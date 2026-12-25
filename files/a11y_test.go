package files

import (
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

// onItem checks the tree item that has the focus.
func onItem(t *testing.T, tt *ui.Tester, name string, open bool) {
	t.Helper()
	for _, a := range tt.AccessAll() {
		if a.Focused {
			if a.Role != ui.RoleTreeItem || a.Name != name || a.Expanded != open {
				t.Errorf("focus on %v %q, open %v; want %q, open %v", a.Role, a.Name, a.Expanded, name, open)
			}
			return
		}
	}
	t.Errorf("no focus; want %q", name)
}

func TestMoveDialogTreeByKeys(t *testing.T) {
	target := ui.NewSignal("")
	n := 0
	tt := open(t, func() {
		MoveDialog("L", []string{"Acme", "Acme/Finance", "Home"}, target, func(string) {}, MoveDialogOptions{}).
			OnChange(func() { n++ })
	}, 500, 400)
	press := func(k ui.Key) {
		tt.Key(0, k)
		uitest.Rests(t, tt, "the key")
	}
	press(ui.KeyTab)
	press(ui.KeyHome)
	onItem(t, tt, "Acme", true)
	press(ui.KeyLeft)
	onItem(t, tt, "Acme", false)
	if tt.HasExactText("Finance") {
		t.Error("a shut folder shows its subfolder")
	}
	press(ui.KeyRight)
	press(ui.KeyDown)
	onItem(t, tt, "Acme/Finance", false)
	press(ui.KeyEnter)
	if target.Peek() != "Acme/Finance" || n != 1 {
		t.Errorf("Enter: %q, changes %d", target.Peek(), n)
	}
	press(ui.KeyDown)
	press(ui.KeySpace)
	if target.Peek() != "Home" || n != 2 {
		t.Errorf("Space: %q, changes %d", target.Peek(), n)
	}
}

func TestMoveDialogSelectionIsTarget(t *testing.T) {
	target := ui.NewSignal("Acme")
	tt := open(t, func() {
		MoveDialog("L", []string{"Acme", "Acme/Finance"}, target, func(string) {}, MoveDialogOptions{})
	}, 500, 400)
	for _, k := range []ui.Key{ui.KeyTab, ui.KeyDown} {
		tt.Key(0, k)
		uitest.Rests(t, tt, "the key")
	}
	onItem(t, tt, "Acme/Finance", false)
	a, _ := tt.AccessByRole(ui.RoleTreeItem, "Acme")
	b, _ := tt.AccessByRole(ui.RoleTreeItem, "Acme/Finance")
	if !a.Selected || b.Selected {
		t.Errorf("after Down: Acme %v, Acme/Finance %v", a.Selected, b.Selected)
	}
}

func TestRenameRowNamed(t *testing.T) {
	name := ui.NewSignal("plan.pdf")
	tt := open(t, func() { RenameRow(name) }, 400, 200)
	tt.Key(0, ui.KeyTab)
	for _, a := range tt.AccessAll() {
		if a.Focused && a.Name != "plan.pdf" {
			t.Errorf("the focused name box is told as %q", a.Name)
		}
	}
	change(tt, name, "plan-2.pdf")
	if _, ok := tt.AccessByRole(ui.RoleGroup, "plan-2.pdf"); !ok {
		t.Error("the box keeps the old name")
	}
}
