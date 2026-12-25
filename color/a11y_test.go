package color

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The picker's popup takes the focus and gives it back.
func TestPickerPopupTakesTheFocus(t *testing.T) {
	ran := 0
	for name, view := range map[string]func(label string, v *ui.Signal[s.Color]) ui.Element{
		"Picker": Picker,
		"Well":   Well,
	} {
		t.Run(name, func(t *testing.T) {
			ran++
			value := ui.NewSignal(s.RGB(10, 20, 30))
			tt := uitest.Open(t, func() { view("Brand", value) }, 400, 500)
			focused := func() (ui.AccessInfo, bool) {
				for _, a := range tt.AccessAll() {
					if a.Focused {
						return a, true
					}
				}
				return ui.AccessInfo{}, false
			}
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyEnter)
			tt.Advance(time.Second)
			if a, ok := focused(); !ok || a.Role != ui.RolePopup || a.Name != "Brand" {
				t.Fatalf("focus %+v, want the popup named Brand", a)
			}
			tt.Key(0, ui.KeyTab)
			if a, ok := focused(); !ok || a.Role != ui.RoleSlider {
				t.Errorf("Tab goes to %+v, want the picker's square", a)
			}
			tt.Key(0, ui.KeyEscape)
			tt.Advance(time.Second)
			if a, ok := focused(); !ok || a.Role != ui.RoleButton || a.Expanded {
				t.Errorf("after Escape the focus is %+v, want the opener", a)
			}
		})
	}
	if ran == 0 {
		t.Error("no case ran")
	}
}
