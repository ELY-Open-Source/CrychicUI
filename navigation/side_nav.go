package navigation

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var sideNavBase = s.Of(upward, s.Width(224), s.Gap(2), s.Padding(8))

// SideNav is a column of destinations; the highlight slides.
func SideNav(label string, list []NavItem, active *ui.Signal[string]) ui.Element {
	items("SideNav", label, list, active)
	root := ui.Column().BaseStyle(sideNavBase).FocusGroup(ui.Vertical).Label(label)
	return root.Children(func() { navList(root, "SideNav", list, active, nil) })
}
