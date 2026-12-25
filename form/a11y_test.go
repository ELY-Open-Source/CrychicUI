package form

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

// The help takes the focus and gives it back.
func TestHelpPopoverTakesTheFocus(t *testing.T) {
	tt := uitest.Open(t, func() { HelpPopover("About the slug", "Used in links.", HelpPopoverOptions{}) }, 400, 300)
	focused := func(role ui.AccessRole) bool {
		for _, a := range tt.AccessAll() {
			if a.Focused {
				return a.Role == role && a.Name == "About the slug"
			}
		}
		return false
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)
	if !focused(ui.RolePopup) {
		t.Fatal("the focus is not on the named popup")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if !focused(ui.RoleButton) || tt.HasText("Used in links.") {
		t.Error("one Escape does not close and return")
	}
}
