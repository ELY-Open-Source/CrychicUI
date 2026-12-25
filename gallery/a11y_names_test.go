package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// a11yControls need a name, issue 3 acceptance 1.
var a11yControls = map[ui.AccessRole]bool{
	ui.RoleButton: true, ui.RoleToggleButton: true, ui.RoleLink: true, ui.RoleCheckBox: true,
	ui.RoleSwitch: true, ui.RoleRadio: true, ui.RoleSlider: true, ui.RoleTab: true, ui.RoleTextField: true,
	ui.RoleComboBox: true, ui.RolePopUpButton: true, ui.RoleMenuButton: true, ui.RoleMenuItem: true,
	ui.RoleMenuItemCheckBox: true, ui.RoleMenuItemRadio: true, ui.RoleSplitter: true,
}

func a11yUnnamed(p *a11yPage, where string, report func(string, ...any)) {
	for _, a := range p.tt.AccessAll() {
		if a.Name != "" || !a11yControls[a.Role] && !a.Focusable {
			continue
		}
		report("%sa %s at %.0f,%.0f has no accessible name (placeholder %q, value %q)",
			where, a11yRole(a.Role), a.UnclippedBounds.X, a.UnclippedBounds.Y, a.Placeholder, a.Value)
	}
}

// a11yPlotted finds a named element of plot size.
func a11yPlotted(p *a11yPage) bool {
	for _, a := range p.tt.AccessAll() {
		if a.Name != "" && a.Role != ui.RoleText && a.UnclippedBounds.W >= 40 && a.UnclippedBounds.H >= 24 {
			return true
		}
	}
	return false
}

// Fields, buttons and plots have names, popups too.
func TestA11yNames(t *testing.T) {
	a11yEach(t, nil, func(t *testing.T, e Entry) {
		report := a11yReport(t, e)
		p := a11yOpen(t, e)
		a11yUnnamed(p, "", report)
		if (e.Category == "chart" || e.Category == "diagram") && !a11yPlotted(p) {
			report("no element of the plot has an accessible name")
		}
		for _, o := range a11yPopupsOf(t, e) {
			if open := o.open(t, e); open != nil {
				a11yUnnamed(open, "in the popup of "+o.opener+", ", report)
				open.tt.Close()
			}
		}
	})
}
