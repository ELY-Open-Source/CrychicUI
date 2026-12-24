package overlay

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MenuItem is a label, Lucide icon and shortcut text.
type MenuItem struct{ ID, Label, Icon, Keys string }

// Menu is a button opening a styled list of items.
func Menu(label string, list []MenuItem, chosen *ui.Signal[string], open *ui.Signal[bool]) ui.Element {
	items("Menu", label, list, chosen)
	if open == nil {
		panic("overlay: Menu needs open")
	}
	moved(open.Get, "Menu", sound.Open)
	root := ui.Box().Style(atStart)
	return root.Children(func() {
		m := ui.MenuBase(bound(open, func() { root.SetChanged() }))
		kit.Press(m.Trigger.BaseStyle(centered, s.Gap(6), s.Padding(6, 10)).Label(label)).
			Style(hovered, s.Radius(kit.Radius(1)), s.When(open, s.Background(s.Palette.SurfaceHover))).Children(func() {
			ui.Text(label).Style(single)
			glyph("chevron-down").Style(snappy, s.When(open, s.Rotate(180)))
		})
		m.Popup(func(panel ui.Element) { entries("Menu", m, panel, list, chosen) }, below(4))
	})
}

// entries fills a menu's panel; the menu closes itself.
func entries(component string, m *ui.MenuParts, panel ui.Element, list []MenuItem, chosen *ui.Signal[string]) {
	pop(panel, 0.95, s.Width(250), s.Padding(4), s.Gap(2))
	for i, it := range list {
		kit.Press(m.Item().BaseStyle(line, s.NoShrink(true), s.Gap(8), s.Padding(6, 10)).Label(it.Label)).
			Checked(func() bool { return chosen.Get() == it.ID }).
			Style(filled, s.Radius(kit.Radius(1)), s.Background(s.Palette.SurfaceHover.Alpha(0)),
				s.Focused(s.Background(s.Palette.SurfaceHover)), s.Checked(tinted)).
			OnClick(func() {
				chosen.Set(it.ID)
				sound.Play(sound.Select)
				kit.Log(component, "chose", "index", i)
			}).Children(func() {
			if it.Icon != "" {
				glyph(it.Icon)
			}
			ui.Text(it.Label).Style(growing, single)
			if it.Keys != "" {
				kit.Muted(it.Keys).Style(s.FontSize(kit.Rem(0.8)))
			}
		})
	}
}

// items checks menu items and a chosen ID or none.
func items(component, label string, list []MenuItem, chosen *ui.Signal[string]) {
	name := fmt.Sprintf("overlay: %s %q", component, label)
	if label == "" || len(list) == 0 || chosen == nil {
		panic(name + " needs items and a choice or -1")
	}
	for _, it := range list {
		if it.Label == "" {
			panic(name + " items need labels")
		}
		if it.Icon != "" {
			icon.Must(it.Icon)
		}
	}
	ids := idsOf(list, func(it MenuItem) string { return it.ID })
	identified(name, ids)
	oneOf(name+" needs items and a choice or -1", ids, chosen, true)
}
