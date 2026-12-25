package code

import (
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

func TestVariablesByKeys(t *testing.T) {
	vars := []Variable{{Name: "plan", Value: "{}", Children: []Variable{{Name: "seats", Value: "14"}}}}
	changes := 0
	tt := open(t, 500, 300, func() { Variables("Locals", vars).OnChange(func() { changes++ }) })
	press := func(k ui.Key, open bool, n int) {
		t.Helper()
		tt.Key(0, k)
		uitest.Rests(t, tt, "the key")
		for _, a := range tt.AccessAll() {
			if a.Focused && (a.Role != ui.RoleTreeItem || a.Name != "plan" || a.Expanded != open) {
				t.Errorf("focus on %v %q, open %v, want open %v", a.Role, a.Name, a.Expanded, open)
			}
		}
		if changes != n {
			t.Errorf("%d changes, want %d", changes, n)
		}
	}
	tt.Key(0, ui.KeyTab)
	press(ui.KeyHome, true, 0)
	press(ui.KeyLeft, false, 1)
	press(ui.KeyRight, true, 2)
	press(ui.KeyEnter, false, 3)
}
