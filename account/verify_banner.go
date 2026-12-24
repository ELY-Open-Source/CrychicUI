package account

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VerifyBannerOptions word the banner; Message takes the email.
type VerifyBannerOptions struct{ Message, Resend, Sent string }

var (
	bannerBase = s.Of(row, s.Wrap(true), s.Gap(12), s.Padding(12, 16))
	bannerLook = s.Of(filled, s.Background(s.Palette.Warning.Alpha(0.1)), s.BorderWidth(1),
		s.BorderColor(s.Palette.Warning.Alpha(0.35)))
	bannerButton = s.Of(kept, s.Background(s.Palette.Warning.Alpha(0.12)), s.TextColor(s.Palette.Text),
		s.Hover(s.Background(s.Palette.Warning.Alpha(0.22))))
)

// VerifyBanner asks to verify an email with resend; cue Send.
func VerifyBanner[E ui.StringValue](email E, resent *ui.Signal[int], o VerifyBannerOptions) ui.Element {
	address := resending("account: VerifyBanner %q needs an email and resend count", str(email), resent)
	def(&o.Message, "Verify %s to keep your account secure.")
	def(&o.Resend, "Resend email")
	def(&o.Sent, "Email sent")
	sent := func() bool { return resent.Get() > 0 }
	root := ui.Row().BaseStyle(bannerBase).Style(bannerLook, rounded(1.5)).Role(ui.RoleStatus)
	return kit.Arrive(root, kit.From{Y: -8, Fade: 1}, 0).Children(func() {
		mark := glyph("mail-warning", 20).Style(s.TextColor(s.Palette.Warning))
		kit.Arrive(mark, kit.From{Scale: 1.2}, 200*time.Millisecond)
		ui.Text(func() string { return fmt.Sprintf(o.Message, address.Get()) }).BaseStyle(s.MinWidth(160)).
			Style(size(0.85), s.Grow(1))
		b := kit.Press(ui.ButtonBase().BaseStyle(middle, s.Padding(6, 12)).Label(o.Resend).
			Style(bannerButton, rounded(1), s.When(sent, s.TextColor(s.Palette.Success))))
		resend(root, b, "VerifyBanner", resent).Children(func() {
			ui.DynamicOn(sent, func(sent bool) {
				text, mark := o.Resend, "send"
				if sent {
					text, mark = o.Sent, "check"
				}
				ui.Row().BaseStyle(row, s.Gap(6)).Children(func() {
					kit.Arrive(glyph(mark, 14), kit.From{Scale: 0.5, Fade: 1}, 0)
					ui.Text(text).Style(size(0.8), bold, kept)
				})
			})
		})
	})
}
