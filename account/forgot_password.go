package account

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ForgotPasswordOptions word the recovery form, read once.
type ForgotPasswordOptions struct{ Title, Subtitle, Email, Send, Sent string }

// ForgotPassword sends a recovery link; cue Send.
func ForgotPassword(email *ui.Signal[string], onSend func(email string), o ForgotPasswordOptions) ui.Element {
	if email == nil {
		panic("account: ForgotPassword needs email")
	}
	if onSend == nil {
		panic("account: ForgotPassword requires non-nil onSend")
	}
	def(&o.Title, "Forgot your password?")
	def(&o.Subtitle, "We will email you a link to reset it.")
	def(&o.Email, "Email")
	def(&o.Send, "Send link")
	def(&o.Sent, "Link sent. Check your inbox.")
	c := ui.Current()
	sent := ui.NewSignal(false)
	root := card(formBase).Role(ui.RoleGroup)
	return root.Children(func() {
		head("key-round", o.Title, o.Subtitle)
		in := field(o.Email, "mail", email, false).OnChange(func() {
			sent.Set(false)
			root.SetChanged()
		})
		submits(o.Send, "send", in, func() bool { return validEmail(email.Get()) }, sound.Send, func() {
			sent.Set(true)
			c.Announce(o.Sent)
			kit.Log("ForgotPassword", "sent")
			onSend(email.Peek())
		}).Style(filled)
		ui.Show(sent, func() { note("mail-check", o.Sent, s.Palette.Success) })
	})
}
