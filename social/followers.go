package social

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FollowersOptions word the card; Label takes action, name.
type FollowersOptions struct{ Title, FollowBack, Following, FollowsYou, Label string }

// Followers follows back people in a list; cue Toggle.
func Followers[V ui.ListValue[User]](users V, following *ui.Signal[map[string]bool], o FollowersOptions) ui.Element {
	const bad = "social: Followers needs users and state"
	needMap(following, bad)
	all := people("Followers", bad, users)
	def(&o.Title, "Followers")
	def(&o.FollowBack, "Follow back")
	def(&o.Following, "Following")
	def(&o.FollowsYou, "Follows you")
	def(&o.Label, "%s %s")
	number := numbers()
	pill := toggles{"Followers", "following", "user-plus", o.Following, o.FollowBack, o.Label, sound.Toggle}
	root := card().Role(ui.RoleList)
	return root.Children(func() {
		kit.CardHead("users", o.Title, func() { kit.Chip(func() string { return number(len(all.Get().ids)) }, s.Palette.Accent) })
		userList(all, 8, func(id string, at func() spot[User]) {
			avatar(func() User { return at().item }, 10)
			ui.Column().BaseStyle(s.Gap(2)).Style(flexible).Children(func() {
				line(nameOf(at), 0.85, bold)
				ui.Box().BaseStyle(across, s.Gap(6)).Style(filled).Children(func() {
					kit.Muted(handleOf(at)).Style(size(0.75), s.MinWidth(0), s.SingleLine(true))
					ui.Text(o.FollowsYou).BaseStyle(s.Padding(0, 6)).
						Style(size(0.65), bold, kept, muted, s.Radius(kit.Radius(1)), s.Background(s.Palette.SurfaceHover))
				})
			})
			pill.add(root, following, id, at)
		})
	})
}
