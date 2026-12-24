package navigation

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/motion"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var dockBase = s.Of(across, s.Justify(s.Center), s.Padding(8))

// DockBar is a bottom dock whose icons magnify by pointer.
func DockBar(label string, apps []NavItem, opened *ui.Signal[string]) ui.Element {
	bad := fmt.Sprintf("navigation: DockBar %q needs apps and an opened app or -1", label)
	if label == "" || len(apps) == 0 || opened == nil {
		panic(bad)
	}
	kit.Unique(apps, navID, who("DockBar", label))
	oneOrNone(bad, navIDs(apps), opened)
	list := make([]motion.MagnifyItem, len(apps))
	for i, a := range apps {
		list[i] = motion.MagnifyItem{ID: a.ID, Icon: a.Icon, Label: a.Label}
	}
	root := ui.Row().BaseStyle(dockBase).Style(fill).FocusGroup(ui.Horizontal).Label(label)
	return root.Children(func() {
		motion.Magnify(list, opened).OnChange(func() {
			root.SetChanged()
			kit.Log("DockBar", "opened", "index", slices.Index(navIDs(apps), opened.Peek()))
		})
	})
}
