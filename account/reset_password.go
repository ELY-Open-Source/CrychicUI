package account

import (
	"unicode"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ResetValue is one password reset form.
type ResetValue struct {
	Password, Confirm string
}

// ResetPasswordOptions word the reset form.
type ResetPasswordOptions struct{ Title, Subtitle, Password, Confirm, Submit, Weak, Strong, Mismatch string }

// ResetPassword resets with strength and confirmation; cue Success.
func ResetPassword(value *ui.Signal[ResetValue], onReset func(password string), o ResetPasswordOptions) ui.Element {
	if value == nil {
		panic("account: ResetPassword needs a value")
	}
	needs("ResetPassword", "onReset", onReset)
	def(&o.Title, "Choose a new password")
	def(&o.Subtitle, "Mix letters, numbers and symbols.")
	def(&o.Password, "New password")
	def(&o.Confirm, "Confirm password")
	def(&o.Submit, "Reset password")
	def(&o.Weak, "Weak")
	def(&o.Strong, "Strong")
	def(&o.Mismatch, "Passwords do not match")
	score := func() int { return passwordStrength(value.Get().Password) }
	long := func() bool { return utf8.RuneCountInString(value.Get().Password) >= 8 }
	strong := func() bool { return long() && score() >= 3 }
	ink := func() s.Color {
		switch {
		case strong():
			return s.Palette.Success
		case score() >= 2:
			return s.Palette.Warning
		}
		return s.Palette.Danger
	}
	root := card(formBase).Role(ui.RoleGroup)
	return root.Children(func() {
		head("shield-check", o.Title, o.Subtitle)
		var password ui.Element
		ui.Column().BaseStyle(s.Gap(12)).Style(filled).Children(func() {
			edited := func() { root.SetChanged() }
			password = partField(o.Password, "lock", value, func(v *ResetValue) *string { return &v.Password }, true, edited)
			ui.Row().BaseStyle(row, s.Gap(8)).Style(filled).Children(func() {
				ui.Row().BaseStyle(row, s.Gap(4)).Style(s.Grow(1)).Children(func() {
					for i := range 4 {
						ui.Box().BaseStyle(s.Height(5)).Style(s.Grow(1), pill, eased, s.Background(func() s.Color {
							if i < score() {
								return ink()
							}
							return s.Palette.SurfaceHover
						}))
					}
				})
				ui.Text(pick(strong, o.Strong, o.Weak)).Style(size(0.75), bold, kept, eased, s.TextColor(ink))
			})
			partField(o.Confirm, "lock-keyhole", value, func(v *ResetValue) *string { return &v.Confirm }, true, edited)
			ui.Show(func() bool {
				v := value.Get()
				return v.Confirm != "" && v.Confirm != v.Password
			}, func() { note("circle-alert", o.Mismatch, s.Palette.Danger) })
		})
		submits(o.Submit, "", password, func() bool {
			v := value.Get()
			return long() && score() >= 2 && v.Password == v.Confirm
		}, sound.Success, func() {
			kit.Log("ResetPassword", "reset", "strength", ui.Untrack(score))
			onReset(value.Peek().Password)
		}).Style(filled)
	})
}

func passwordStrength(s string) int {
	score := 0
	if utf8.RuneCountInString(s) >= 8 {
		score++
	}
	classes := [4]bool{}
	for _, r := range s {
		switch {
		case unicode.IsLower(r):
			classes[0] = true
		case unicode.IsUpper(r):
			classes[1] = true
		case unicode.IsDigit(r):
			classes[2] = true
		case unicode.IsPunct(r) || unicode.IsSymbol(r):
			classes[3] = true
		}
	}
	for _, present := range classes {
		if present {
			score++
		}
	}
	return min(4, score)
}
