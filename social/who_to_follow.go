package social

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WhoToFollowOptions word the card; Label takes action, name.
type WhoToFollowOptions struct{ Title, Follow, Following, Label string }

// WhoToFollow follows suggested people; cue Toggle.
func WhoToFollow[V ui.ListValue[User]](users V, following *ui.Signal[map[string]bool], o WhoToFollowOptions) ui.Element {
	const bad = "social: WhoToFollow needs users and state"
	needMap(following, bad)
	all := people("WhoToFollow", bad, users)
	def(&o.Title, "Who to follow")
	def(&o.Follow, "Follow")
	def(&o.Following, "Following")
	def(&o.Label, "%s %s")
	pill := toggles{"WhoToFollow", "following", "user-plus", o.Following, o.Follow, o.Label, sound.Toggle}
	root := card().Role(ui.RoleGroup)
	return root.Children(func() {
		kit.CardHead("user-plus", o.Title, nil)
		userList(all, 8, func(id string, at func() spot[User]) {
			avatar(func() User { return at().item }, 10)
			ui.Column().BaseStyle(s.Gap(1)).Style(flexible).Children(func() {
				line(nameOf(at), 0.85, bold)
				line(handleOf(at), 0.75, muted)
				ui.Show(func() bool { return at().item.Bio != "" }, func() { line(func() string { return at().item.Bio }, 0.75) })
			})
			pill.add(root, following, id, at)
		})
	})
}
