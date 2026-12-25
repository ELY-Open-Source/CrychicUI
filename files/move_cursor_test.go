package files

import (
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

// moveTree shows a MoveDialog and returns its key presser.
func moveTree(t *testing.T, target *ui.Signal[string]) (*ui.Tester, func(ui.Key)) {
	t.Helper()
	tt := open(t, func() {
		MoveDialog("L", []string{"Acme", "Acme/Finance", "Acme/Finance/Tax", "Home"}, target, func(string) {}, MoveDialogOptions{})
	}, 500, 500)
	return tt, func(k ui.Key) {
		tt.Key(0, k)
		uitest.Rests(t, tt, "the key")
	}
}

func TestMoveDialogClearedTargetKeepsKeys(t *testing.T) {
	target := ui.NewSignal("Home")
	tt, press := moveTree(t, target)
	press(ui.KeyTab)
	change(tt, target, "")
	press(ui.KeyEnter)
	if target.Peek() != "Home" {
		t.Errorf("Enter after clearing chose %q", target.Peek())
	}
}

func TestMoveDialogShowsOutsideTarget(t *testing.T) {
	target := ui.NewSignal("")
	tt, press := moveTree(t, target)
	press(ui.KeyTab)
	press(ui.KeyHome)
	press(ui.KeyDown)
	press(ui.KeyLeft)
	press(ui.KeyUp)
	press(ui.KeyLeft)
	change(tt, target, "Acme/Finance/Tax")
	uitest.Rests(t, tt, "the target")
	if a, ok := tt.AccessByRole(ui.RoleTreeItem, "Acme/Finance/Tax"); !ok || !a.Selected {
		t.Fatalf("the target stays folded away: %v %v", ok, a.Selected)
	}
	press(ui.KeyLeft)
	onItem(t, tt, "Acme/Finance", true)
}

func TestMoveDialogArrowClickFolds(t *testing.T) {
	target := ui.NewSignal("")
	tt, _ := moveTree(t, target)
	for _, shown := range []bool{false, true} {
		a, ok := tt.AccessByRole(ui.RoleTreeItem, "Acme")
		if !ok {
			t.Fatal("no Acme")
		}
		// The fold follows 8 of padding, 14 wide.
		tt.ClickAt(ui.Point{X: a.Bounds.X + 15, Y: a.Bounds.Y + a.Bounds.H/2})
		uitest.Rests(t, tt, "the click")
		a, _ = tt.AccessByRole(ui.RoleTreeItem, "Acme")
		if a.Expanded != shown || target.Peek() != "" {
			t.Errorf("arrow click: open %v, want %v, target %q", a.Expanded, shown, target.Peek())
		}
	}
}
