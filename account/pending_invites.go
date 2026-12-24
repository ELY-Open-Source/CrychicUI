package account

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Invite is one pending team invitation; Resent marks a resend.
type Invite struct {
	ID, Email, Role, Sent string
	Resent                bool
}

// PendingInvitesOptions word the card; Label takes action and email.
type PendingInvitesOptions struct{ Title, Resend, Resent, Revoke, Empty, Label string }

// PendingInvites resends and revokes invites; cue Send, Delete.
func PendingInvites(invites *ui.Signal[[]Invite], o PendingInvitesOptions) ui.Element {
	if invites == nil {
		panic("account: PendingInvites needs invites")
	}
	all := listed("PendingInvites", invites.Get, func(v Invite) string { return v.ID }, func(list []Invite) {
		for _, v := range list {
			if !validEmail(v.Email) || v.Role == "" || v.Sent == "" {
				panic(fmt.Sprintf("account: PendingInvites %q needs an email, role and sent time", v.ID))
			}
		}
	})
	def(&o.Title, "Pending invites")
	def(&o.Resend, "Resend")
	def(&o.Resent, "Sent")
	def(&o.Revoke, "Revoke")
	def(&o.Empty, "No pending invites")
	def(&o.Label, "%s %s")
	root := card().Role(ui.RoleList)
	return root.Children(func() {
		counted("mail", o.Title, all.size)
		list(all.empty, "mail-check", o.Empty, func(stagger func(ui.Element) ui.Element) {
			all.each(func(id string, item func() Invite) {
				done := func() bool { return item().Resent }
				label := func(action string) func() string {
					return func() string { return fmt.Sprintf(o.Label, action, item().Email) }
				}
				stagger(listRow()).Children(func() {
					tile(always("mail"), always(s.Palette.Accent), 9)
					lines(func() {
						headline(func() string { return item().Email })
						metas(func() {
							meta(func() string { return item().Role })
							dot()
							meta(func() string { return item().Sent })
						})
					})
					send := outline(label(o.Resend), pick(done, o.Resent, o.Resend), pick(done, "check", "rotate-cw"), s.Palette.Text)
					send.Disabled(done).OnClick(func() {
						i := all.index(id)
						change(invites, i, func(v *Invite) { v.Resent = true })
						root.SetChanged()
						sound.Play(sound.Send)
						kit.Log("PendingInvites", "resent", "index", i)
					})
					roundButton(label(o.Revoke), removing, func() { glyph("x", 16) }).OnClick(func() {
						remove(invites, all.index(id))
						root.SetChanged()
						sound.Play(sound.Delete)
						kit.Log("PendingInvites", "revoked", "count", len(invites.Peek()))
					})
				})
			})
		})
	})
}
