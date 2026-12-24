package navigation

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var stripBase = s.Of(across, s.Gap(2), s.Padding(2))

// MenuStrip is a bar of titles opening links.
func MenuStrip(label string, menus []LinkGroup, onPick func(group, link string), opened *ui.Signal[string]) ui.Element {
	groups("MenuStrip", label, menus, onPick)
	openGroup(fmt.Sprintf("navigation: MenuStrip %q needs an open menu or -1", label), menus, opened)
	shown := make([]*ui.Signal[bool], len(menus))
	for i, g := range menus {
		shown[i] = ui.NewSignal(opened.Peek() == g.ID)
	}
	ui.Watch(opened.Get, func(id, _ string) {
		for i, g := range menus {
			shown[i].Set(g.ID == id)
		}
	})
	root := ui.Row().BaseStyle(stripBase).Style(start, s.Background(s.Palette.Surface), s.Radius(kit.Radius(1))).
		FocusGroup(ui.Horizontal).Label(label)
	// One watch over all: moving between menus is one change.
	ui.Watch(func() string {
		now := ""
		for i, g := range menus {
			if shown[i].Get() && (now == "" || now == opened.Peek()) {
				now = g.ID
			}
		}
		return now
	}, func(id, _ string) {
		if id == opened.Peek() {
			return
		}
		opened.Set(id)
		moved(root, "MenuStrip", id != "")
	})
	return root.Children(func() {
		for g, grp := range menus {
			m := ui.MenuBase(shown[g])
			opener(m.Trigger, grp.Title, shown[g].Get, false)
			popup(m, 44, func() {
				for i, l := range grp.Links {
					linkRow(m, l, func() {
						onPick(grp.ID, l)
						kit.Log("MenuStrip", "picked", "menu", g, "index", i)
					})
				}
			})
		}
	})
}
