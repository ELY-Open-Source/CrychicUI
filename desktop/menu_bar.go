package desktop

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MenuItem is a command with a shortcut; its ID lasts.
type MenuItem struct{ ID, Label, Shortcut string }

// Menu is a titled list of commands; its ID lasts.
type Menu struct {
	ID, Title string
	Items     []MenuItem
}

func menuItemID(it MenuItem) string { return it.ID }

func menuID(m Menu) string { return m.ID }

var (
	menuBarBase = s.Of(across, s.Gap(2), s.Padding(2, 8))
	menuTitle   = s.Of(middle, s.Padding(4, 8))
	commandBase = s.Of(s.Gap(16), s.Padding(5, 8))
)

// MenuBar is an app menu bar; opening reports; cue Open.
func MenuBar[V ui.ListValue[Menu]](app string, menus V, chosen *ui.Signal[string]) ui.Element {
	if blank(app) || chosen == nil {
		panic(fmt.Sprintf("desktop: MenuBar %q needs an app name and a chosen command", app))
	}
	read := listed("MenuBar", "menus", menus, func(all []Menu) {
		var labels, ids []string
		for _, m := range all {
			if len(m.Items) == 0 {
				panic(fmt.Sprintf("desktop: MenuBar menu %q needs items", m.Title))
			}
			labels = append(labels, column(m.Items, func(it MenuItem) string { return it.Label })...)
			ids = append(ids, column(m.Items, menuItemID)...)
		}
		unique("MenuBar", column(all, func(m Menu) string { return m.Title }))
		unique("MenuBar", column(all, menuID))
		// chosen names a command, so commands are unique across menus.
		unique("MenuBar", labels)
		unique("MenuBar", ids)
	})
	root := ui.Box().BaseStyle(menuBarBase).Style(filled, bar, under).Role(ui.RoleMenuBar)
	kit.Arrive(root, kit.From{Y: -4, Fade: 1}, 0)
	return root.Children(func() {
		ui.Text(app).BaseStyle(s.Padding(4, 8), s.MaxWidth(144)).Style(rem(0.8), bold, hugging)
		each(read, menuID, func(_ string, now func() Menu) {
			title := func() string { return now().Title }
			m, open := menu(root, "MenuBar")
			m.Trigger.BaseStyle(menuTitle).Label(title).Style(eased, rounded(1), triggerLook, s.When(open, triggerOpen)).Children(func() {
				ui.Text(title).BaseStyle(s.MaxWidth(120)).Style(rem(0.8), hugging)
			})
			menuPanel(m, 208, func() {}, func() {
				each(func() []MenuItem { return now().Items }, menuItemID, func(id string, item func() MenuItem) {
					menuRow(m, commandBase, always(""), func() string { return item().Label }, func() string { return item().Shortcut }, func() {
						chosen.Set(id)
						root.SetChanged()
						sound.Play(sound.Tap)
						kit.Log("MenuBar", "chose")
					})
				})
			})
		})
	})
}
