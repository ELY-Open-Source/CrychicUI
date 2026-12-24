package account

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MenuItem is one account menu entry.
type MenuItem struct {
	ID, Label, Icon string
}

// AccountMenuOptions word the menu.
type AccountMenuOptions struct{ Label, SignOut string }

// AccountMenu is an avatar menu with sign out; cue Open.
func AccountMenu[N, E ui.StringValue, V ui.ListValue[MenuItem]](name N, email E, items V, onChoose func(id string), o AccountMenuOptions) ui.Element {
	const bad = "account: AccountMenu %q needs a name, email and choice"
	who, mail := str(name), str(email)
	if who == nil || mail == nil || onChoose == nil {
		label := ""
		if who != nil {
			label = ui.Untrack(who)
		}
		panic(fmt.Sprintf(bad, label))
	}
	needs("AccountMenu", "items", items)
	all := listed("AccountMenu", kit.List[MenuItem](items), func(it MenuItem) string { return it.ID }, func(list []MenuItem) {
		for _, it := range list {
			if it.Label == "" || it.Icon == "" || it.ID == "signout" {
				panic(fmt.Sprintf("account: AccountMenu item %q needs a label and icon, and signout is reserved", it.ID))
			}
		}
	})
	person := ui.NewMemo(func() string {
		all.all.Get() // checked here, as a closed menu reads none
		if who() == "" || mail() == "" {
			panic(fmt.Sprintf(bad, who()))
		}
		return who()
	})
	def(&o.Label, "Account menu")
	def(&o.SignOut, "Sign out")
	return ui.Row().Role(ui.RoleGroup).Children(func() {
		m, open := menu("AccountMenu")
		kit.Press(m.Trigger.BaseStyle(row, s.Gap(8), s.Padding(3, 9, 3, 3)).Label(o.Label).Style(pill, openLook,
			s.When(open, s.Background(s.Palette.SurfaceHover), s.BorderColor(s.Palette.Accent)))).Children(func() {
			avatar(person.Get, 8, 0.7)
			chevron(14, open)
		})
		m.Popup(func(panel ui.Element) {
			menuPanel(panel, s.Width(256), 1)
			ui.Row().BaseStyle(rowBase).Style(filled).Children(func() {
				avatar(person.Get, 10, 0.8)
				ui.Column().Style(rest).Children(func() {
					headline(person.Get).Style(size(0.88))
					meta(mail).Style(filled)
				})
			})
			rule().Style(filled)
			menuRows(192, func() {
				all.each(func(id string, item func() MenuItem) {
					menuEntry(m, func() string { return item().Label }, func() string { return item().Icon }, s.Palette.Text, sound.Tap, func() {
						kit.Log("AccountMenu", "chose", "index", all.index(id))
						onChoose(id)
					})
				})
			})
			rule().Style(filled)
			menuEntry(m, always(o.SignOut), always("log-out"), s.Palette.Danger, sound.Close, func() {
				kit.Log("AccountMenu", "signedOut")
				onChoose("signout")
			})
		})
	})
}

// menuEntry is a command row in ink.
func menuEntry(m *ui.MenuParts, label, mark func() string, ink s.Color, cue sound.Cue, run func()) {
	lit := s.Background(ink.Alpha(0.1))
	item := kit.Press(m.Item().BaseStyle(itemBase, s.Gap(10)).Label(label).
		Style(filled, rounded(1), kept, s.TextColor(ink), s.Background(ink.Alpha(0)), s.Hover(lit), s.Focused(lit)))
	kit.OnClick(item, cue, run).Children(func() {
		ui.Icon(func() *ui.SVG { return icon.Must(mark()) }).Style(s.Size(16), kept)
		ui.Text(label).Style(size(0.85), s.Grow(1), single)
	})
}
