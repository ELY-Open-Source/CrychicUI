package account

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TwoFactorOptions word the verification card.
type TwoFactorOptions struct{ Title, Subtitle, Code, Resend, Verify, Verified string }

// TwoFactor verifies six digits with resend; cue Success.
func TwoFactor(code *ui.Signal[string], resent *ui.Signal[int], verified *ui.Signal[bool], onVerify func(code string), o TwoFactorOptions) ui.Element {
	const bad = "account: TwoFactor needs code and state"
	if code == nil || resent == nil || verified == nil {
		panic(bad)
	}
	needs("TwoFactor", "onVerify", onVerify)
	ui.Effect(func() {
		if resent.Get() < 0 {
			panic(bad)
		}
	})
	def(&o.Title, "Two-step verification")
	def(&o.Subtitle, "Enter the code from your authenticator app.")
	def(&o.Code, "Six-digit code")
	def(&o.Resend, "Resend")
	def(&o.Verify, "Verify")
	def(&o.Verified, "Verified")
	c := ui.Current()
	root := card(formBase).Role(ui.RoleGroup)
	return root.Children(func() {
		head("smartphone", o.Title, o.Subtitle)
		var in ui.Element
		ui.Column().BaseStyle(s.Gap(8)).Style(filled).Children(func() {
			in = field(o.Code, "key-round", code, false).OnChange(func() { root.SetChanged() })
			ui.Row().BaseStyle(row, s.Gap(6)).Style(filled).Children(func() {
				for i := range 6 {
					ui.Box().BaseStyle(s.Height(4)).Style(s.Grow(1), pill, eased, s.Background(s.Palette.SurfaceHover),
						s.When(func() bool {
							v := code.Get()
							return i < len(v) && v[i] >= '0' && v[i] <= '9'
						}, s.Background(s.Palette.Accent)))
				}
			})
		})
		ui.Row().BaseStyle(row, s.Gap(8)).Style(filled).Children(func() {
			resend(root, outline(o.Resend, o.Resend, "rotate-cw", s.Palette.Text), "TwoFactor", resent)
			submits(o.Verify, "shield-check", in, func() bool { return sixDigits(code.Get()) && !verified.Get() }, sound.Success, func() {
				verified.Set(true)
				root.SetChanged()
				c.Announce(o.Verified)
				kit.Log("TwoFactor", "verified")
				onVerify(code.Peek())
			}).Style(s.Grow(1))
		})
		ui.Show(verified, func() { note("circle-check", o.Verified, s.Palette.Success) })
	})
}

func sixDigits(s string) bool {
	if len(s) != 6 {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
