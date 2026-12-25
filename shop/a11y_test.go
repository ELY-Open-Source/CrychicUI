package shop

import (
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

func TestPopoversTakeFocus(t *testing.T) {
	sort, picked := ui.NewSignal("Price"), ui.NewSignal(false)
	sizes := []SizeRow{{"s", "S", "36", "28"}}
	for _, c := range []struct {
		opener, inside string
		role           ui.AccessRole
		view           func()
	}{
		{"Sort by", "Price", ui.RoleButton, func() {
			SortBar(func() int { return 2 }, sort, []string{"Newest", "Price"}, SortBarOptions{})
		}},
		{"Cart", "Cart", ui.RoleScroll, func() {
			MiniCart([]CartItem{{Product: testProduct(), Quantity: 1}}, "$", picked, MiniCartOptions{})
		}},
		{"Size guide", "Size guide", ui.RoleScroll, func() { SizeGuide(sizes, ui.NewSignal(false), SizeGuideOptions{}) }},
	} {
		tt := open(t, c.view, 500, 600)
		focused := func() (string, ui.AccessRole) {
			for _, a := range tt.AccessAll() {
				if a.Focused {
					return a.Name, a.Role
				}
			}
			return "", 0
		}
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyEnter)
		uitest.Settles(t, tt, "the popup")
		if got, role := focused(); got != c.inside || role != c.role {
			t.Errorf("%s: focus on %v %q, want %v %q", c.opener, role, got, c.role, c.inside)
		}
		tt.Key(0, ui.KeyEscape)
		uitest.Settles(t, tt, "the close")
		if got, role := focused(); got != c.opener || role != ui.RoleButton {
			t.Errorf("%s: after Escape on %q", c.opener, got)
		}
	}
}
