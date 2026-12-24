package account

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Member is one team member; an Owner cannot be removed.
type Member struct {
	ID, Name, Email, Role string
	Owner                 bool
}

// TeamMembersOptions word the card; Label takes action and name.
type TeamMembersOptions struct{ Title, Remove, Empty, Label string }

// TeamMembers lists members with roles and remove; cue Delete.
func TeamMembers(members *ui.Signal[[]Member], o TeamMembersOptions) ui.Element {
	if members == nil {
		panic("account: TeamMembers needs members")
	}
	all := listed("TeamMembers", members.Get, func(m Member) string { return m.ID }, func(list []Member) {
		for _, m := range list {
			if m.Name == "" || m.Email == "" || m.Role == "" {
				panic(fmt.Sprintf("account: TeamMembers %q needs a name, email and role", m.ID))
			}
		}
	})
	def(&o.Title, "Team")
	def(&o.Remove, "Remove")
	def(&o.Empty, "No team members yet")
	def(&o.Label, "%s %s")
	root := card().Role(ui.RoleList)
	return root.Children(func() {
		counted("users", o.Title, all.size)
		list(all.empty, "users", o.Empty, func(stagger func(ui.Element) ui.Element) {
			all.each(func(id string, item func() Member) {
				owner := func() bool { return item().Owner }
				stagger(listRow()).Children(func() {
					avatar(func() string { return item().Name }, 9, 0.75)
					lines(func() {
						headline(func() string { return item().Name })
						meta(func() string { return item().Email }).Style(filled)
					})
					kit.Chip(func() string { return item().Role }, pick(owner, s.Palette.Warning, s.Palette.TextMuted))
					ui.Show(owner, nil, func() {
						label := func() string { return fmt.Sprintf(o.Label, o.Remove, item().Name) }
						roundButton(label, removing, func() { glyph("user-x", 16) }).OnClick(func() {
							remove(members, all.index(id))
							root.SetChanged()
							sound.Play(sound.Delete)
							kit.Log("TeamMembers", "removed", "count", len(members.Peek()))
						})
					})
				})
			})
		})
	})
}
