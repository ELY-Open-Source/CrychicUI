package desktop

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TrayItem is a tray command; its ID lasts.
type TrayItem struct{ ID, Label, Icon, Shortcut string }

func trayID(it TrayItem) string { return it.ID }

// TrayMenuOptions name the tray icon.
type TrayMenuOptions struct{ Label, Icon string }

// TrayMenu is a tray command menu; opening reports; cue Open.
func TrayMenu[V ui.ListValue[TrayItem]](items V, chosen *ui.Signal[string], o TrayMenuOptions) ui.Element {
	def(&o.Label, "Tray")
	def(&o.Icon, "app-window")
	bad := fmt.Sprintf("desktop: TrayMenu %q needs items and a chosen command", o.Label)
	if chosen == nil {
		panic(bad)
	}
	read := listed("TrayMenu", "items", items, func(all []TrayItem) {
		unique("TrayMenu", column(all, func(it TrayItem) string { return it.Label }))
		unique("TrayMenu", column(all, trayID))
		if len(all) == 0 {
			panic(bad)
		}
	})
	root := ui.Column().Style(s.Align(s.Start)).Role(ui.RoleGroup)
	kit.Arrive(root, kit.From{Y: 4, Fade: 1}, 0)
	return root.Children(func() {
		m, open := menu(root, "TrayMenu")
		kit.Press(m.Trigger.BaseStyle(middle, s.Padding(6)).Label(o.Label).
			Style(rounded(1), triggerLook, s.When(open, triggerOpen))).Children(func() { glyph(o.Icon, 16) })
		menuPanel(m, 224, func() {}, func() {
			each(read, trayID, func(id string, item func() TrayItem) {
				menuRow(m, s.Gap(8), func() string { return item().Icon }, func() string { return item().Label },
					func() string { return item().Shortcut }, func() {
						chosen.Set(id)
						root.SetChanged()
						sound.Play(sound.Tap)
						kit.Log("TrayMenu", "chose")
					})
			})
		})
	})
}
