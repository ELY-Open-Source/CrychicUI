package account

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ChangeEmailOptions word the card.
type ChangeEmailOptions struct {
	Title string
	// Current follows, showing the present address.
	Current             func() string
	Email, Verify, Sent string
}

// ChangeEmail verifies a new email; cue Send.
func ChangeEmail(email *ui.Signal[string], onVerify func(email string), o ChangeEmailOptions) ui.Element {
	if email == nil {
		panic("account: ChangeEmail needs email")
	}
	needs("ChangeEmail", "onVerify", onVerify)
	def(&o.Title, "Change email")
	def(&o.Email, "New email")
	def(&o.Verify, "Verify")
	def(&o.Sent, "We sent a confirmation link to %s.")
	if o.Current == nil {
		o.Current = always("")
	}
	c := ui.Current()
	sent := ui.NewSignal("")
	root := card(formBase).Role(ui.RoleGroup)
	return root.Children(func() {
		head("mail", o.Title, o.Current)
		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.End), s.Gap(8)).Style(filled).Children(func() {
			var in ui.Element
			ui.Column().Style(rest).Children(func() {
				in = field(o.Email, "at-sign", email, false).OnChange(func() { root.SetChanged() })
			})
			submits(o.Verify, "send", in, func() bool { return validEmail(email.Get()) }, sound.Send, func() {
				sent.Set(email.Peek())
				c.Announce(fmt.Sprintf(o.Sent, sent.Peek()))
				kit.Log("ChangeEmail", "verify")
				onVerify(email.Peek())
			})
		})
		ui.Show(func() bool { return sent.Get() != "" && sent.Get() == email.Get() }, func() {
			note("mail-check", func() string { return fmt.Sprintf(o.Sent, sent.Get()) }, s.Palette.Success)
		})
	})
}
