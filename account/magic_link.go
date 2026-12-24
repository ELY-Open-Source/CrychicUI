package account

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MagicLinkOptions word the card; Again takes the resend count.
type MagicLinkOptions struct{ Title, Message, Resend, Again string }

// MagicLink shows check-email state with resend; cue Send.
func MagicLink[E ui.StringValue](email E, resent *ui.Signal[int], o MagicLinkOptions) ui.Element {
	address := resending("account: MagicLink %q needs an email and resend state", str(email), resent)
	def(&o.Title, "Check your email")
	def(&o.Message, "We sent a sign-in link to")
	def(&o.Resend, "Resend")
	def(&o.Again, "Sent again ×%d")
	root := card(noticeBase)
	return root.Children(func() {
		ui.DynamicOn(resent.Get, func(int) {
			kit.Arrive(disc(16, 0.1, s.Palette.Accent), kit.From{Y: -12, Scale: 0.7, Fade: 1}, 0).Children(func() {
				kit.Arrive(glyph("mail-check", 32), kit.From{Scale: 0.5}, 150*time.Millisecond)
			})
		})
		ui.Text(o.Title).Style(size(1.1), bold, kept)
		ui.Column().BaseStyle(s.Gap(4), s.Align(s.Center)).Children(func() {
			kit.Muted(o.Message).Style(size(0.85), center)
			ui.Text(address).Style(size(0.88), bold, center, s.TextColor(s.Palette.Accent))
		})
		resend(root, outline(o.Resend, o.Resend, "rotate-cw", s.Palette.Text), "MagicLink", resent)
		kit.Muted(func() string { return fmt.Sprintf(o.Again, resent.Get()) }).Style(size(0.75)).
			Hidden(func() bool { return resent.Get() == 0 })
	})
}

// resending checks an email with its resend count.
func resending(bad string, email func() string, resent *ui.Signal[int]) *ui.Memo[string] {
	if email == nil || resent == nil {
		text := ""
		if email != nil {
			text = ui.Untrack(email)
		}
		panic(fmt.Sprintf(bad, text))
	}
	return ui.NewMemo(func() string {
		v := email()
		if !validEmail(v) || resent.Get() < 0 {
			panic(fmt.Sprintf(bad, v))
		}
		return v
	})
}
