package account

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Session is one signed-in session; Location and Icon are optional.
type Session struct {
	ID, Device, Location, Last, Icon string
	Current                          bool
}

// SessionsOptions word the card; Label takes action and device.
type SessionsOptions struct{ Title, SignOut, Current, Empty, Label string }

// Sessions signs out other sessions; cue Close.
func Sessions(sessions *ui.Signal[[]Session], o SessionsOptions) ui.Element {
	if sessions == nil {
		panic("account: Sessions needs sessions")
	}
	def(&o.Title, "Active sessions")
	def(&o.SignOut, "Sign out")
	def(&o.Current, "This device")
	def(&o.Empty, "No other sessions")
	def(&o.Label, "%s %s")
	all := listed("Sessions", sessions.Get, func(it Session) string { return it.ID }, func(list []Session) {
		for _, it := range list {
			if it.Device == "" || it.Last == "" {
				panic(fmt.Sprintf("account: Sessions %q needs a device and last seen", it.ID))
			}
		}
	})
	root := card().Role(ui.RoleList)
	return root.Children(func() {
		counted("monitor-smartphone", o.Title, all.size)
		list(all.empty, "monitor-smartphone", o.Empty, func(stagger func(ui.Element) ui.Element) {
			all.each(func(id string, item func() Session) {
				current := func() bool { return item().Current }
				stagger(listRow()).Children(func() {
					tile(func() string {
						mark := item().Icon
						def(&mark, "monitor")
						return mark
					}, pick(current, s.Palette.Success, s.Palette.TextMuted), 9)
					lines(func() {
						headline(func() string { return item().Device })
						metas(func() {
							ui.Show(func() bool { return item().Location != "" }, func() {
								meta(func() string { return item().Location })
								dot()
							})
							meta(func() string { return item().Last })
						})
					})
					ui.Show(current, func() { kit.Chip(o.Current, s.Palette.Success) }, func() {
						label := func() string { return fmt.Sprintf(o.Label, o.SignOut, item().Device) }
						outline(label, o.SignOut, "log-out", s.Palette.Danger).OnClick(func() {
							remove(sessions, all.index(id))
							root.SetChanged()
							sound.Play(sound.Close)
							kit.Log("Sessions", "signedOut", "count", len(sessions.Peek()))
						})
					})
				})
			})
		})
	})
}
