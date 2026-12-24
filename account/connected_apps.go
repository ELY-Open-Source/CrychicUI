package account

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// App is one connected third-party app; Icon is optional.
type App struct {
	ID, Name, Access, Since, Icon string
}

// ConnectedAppsOptions word the card; Label takes action and app.
type ConnectedAppsOptions struct{ Title, Disconnect, Empty, Label string }

// ConnectedApps disconnects apps; cue Close.
func ConnectedApps(apps *ui.Signal[[]App], o ConnectedAppsOptions) ui.Element {
	if apps == nil {
		panic("account: ConnectedApps needs apps")
	}
	all := listed("ConnectedApps", apps.Get, func(a App) string { return a.ID }, func(list []App) {
		for _, a := range list {
			if a.Name == "" || a.Access == "" || a.Since == "" {
				panic(fmt.Sprintf("account: ConnectedApps %q needs a name, access and since", a.ID))
			}
		}
	})
	def(&o.Title, "Connected apps")
	def(&o.Disconnect, "Disconnect")
	def(&o.Empty, "No apps connected")
	def(&o.Label, "%s %s")
	inks := []s.Color{s.Palette.Accent, s.Palette.Success, s.Palette.Warning, s.Palette.Danger}
	root := card().Role(ui.RoleList)
	return root.Children(func() {
		counted("plug", o.Title, all.size)
		list(all.empty, "unplug", o.Empty, func(stagger func(ui.Element) ui.Element) {
			all.each(func(id string, item func() App) {
				stagger(listRow()).Children(func() {
					tile(func() string {
						mark := item().Icon
						def(&mark, "plug")
						return mark
					}, func() s.Color { return inks[max(0, all.at(id))%len(inks)] }, 9)
					lines(func() {
						headline(func() string { return item().Name })
						metas(func() {
							meta(func() string { return item().Access })
							dot()
							meta(func() string { return item().Since })
						})
					})
					label := func() string { return fmt.Sprintf(o.Label, o.Disconnect, item().Name) }
					outline(label, o.Disconnect, "unplug", s.Palette.Danger).OnClick(func() {
						remove(apps, all.index(id))
						root.SetChanged()
						sound.Play(sound.Close)
						kit.Log("ConnectedApps", "disconnected", "count", len(apps.Peek()))
					})
				})
			})
		})
	})
}
