package gallery

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

// a11yMenus open a menu of commands or choices.
var a11yMenus = []string{
	"overlay/Menu", "overlay/ContextMenu", "button/DropdownButton", "data/ExportMenu", "data/RowActions",
	"media/SpeedMenu", "media/QualityMenu", "account/AccountMenu", "account/OrgSwitcher", "account/LanguagePrefs",
	"content/VersionSelect", "desktop/TrayMenu", "desktop/MenuBar", "desktop/WifiItem", "geo/RegionSelect",
	"navigation/MegaMenu", "navigation/MenuStrip", "navigation/NavDropdown", "navigation/AppSwitcher",
	"navigation/WorkspaceSwitcher", "navigation/AccountNav", "navigation/LanguageMenu", "navigation/SortMenu",
	"navigation/RecentNav", "chat/MessageMenu",
}

// a11yLists open a list picked from with the same keys.
var a11yLists = []string{"overlay/SelectMenu", "overlay/MentionMenu", "overlay/SlashMenu"}

func a11yItem(r ui.AccessRole) bool {
	return r == ui.RoleMenuItem || r == ui.RoleMenuItemRadio || r == ui.RoleMenuItemCheckBox
}

// Menu roles; Up, Down, Enter and Escape work.
func TestA11yMenus(t *testing.T) {
	a11yListed(t, a11yMenus...)
	a11yListed(t, a11yLists...)
	listed := func(e Entry) bool {
		name := e.Category + "/" + e.Name
		return slices.Contains(a11yMenus, name) || slices.Contains(a11yLists, name)
	}
	a11yEach(t, listed, func(t *testing.T, e Entry) {
		report := a11yReport(t, e)
		found := a11yPopupsOf(t, e)
		if len(found) == 0 {
			report("no key on a Tab stop opens the menu")
			return
		}
		menu := slices.Contains(a11yMenus, e.Category+"/"+e.Name)
		a11yCheckMenu(t, e, found[0], menu, report)
	})
}

func a11yCheckMenu(t *testing.T, e Entry, o a11yPopup, menu bool, report func(string, ...any)) {
	t.Helper()
	p := o.open(t, e)
	if p == nil {
		report("the menu does not open twice")
		return
	}
	defer p.tt.Close()
	items, menus := 0, 0
	for _, a := range p.tt.AccessAll() {
		switch {
		case a.Role == ui.RoleMenu:
			menus++
			if a.Name == "" {
				report("the menu has no accessible name")
			}
		case a11yItem(a.Role) || !menu && a.Role == ui.RoleListItem:
			items++
		}
	}
	if menu && menus == 0 {
		report("opens no element of role menu")
	}
	if items == 0 {
		report("reports no menu item or list item; its entries are told as something else")
	}
	// A choice shows as focus or as the marked item.
	at := func() string {
		for _, a := range p.tt.AccessAll() {
			if a.Focused && a.Role != ui.RoleTextField || a.Selected && a.Role == ui.RoleListItem {
				return a11ySame(a)
			}
		}
		return "nothing"
	}
	first := at()
	p.key(0, ui.KeyDown)
	second := at()
	if items > 1 {
		if second == first {
			report("Down does not move from %s", first)
		} else if p.key(0, ui.KeyUp); at() != first {
			report("Up does not move back from %s to %s", second, first)
		}
	}
	p.tt.Close()
	if p = o.open(t, e); p == nil {
		report("the menu does not open again")
		return
	}
	defer p.tt.Close()
	p.key(0, ui.KeyDown)
	logged := len(p.logs)
	p.key(0, ui.KeyEnter)
	p.tt.Advance(a11ySettle)
	if len(p.logs) == logged {
		report("Enter on an item does nothing the demo hears")
	}
	if o.isOpen(p) {
		report("Enter on an item leaves the menu open")
	}
	p.tt.Close()
	if p = o.open(t, e); p == nil {
		report("the menu does not open a third time")
		return
	}
	defer p.tt.Close()
	p.key(0, ui.KeyEscape)
	p.tt.Advance(a11ySettle)
	if o.isOpen(p) {
		report("Escape does not close the menu")
	} else if p.focusKey() != o.opener {
		report("after Escape the focus is on %s, not back on %s", p.focusKey(), o.opener)
	}
}
