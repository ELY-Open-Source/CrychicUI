package account

import (
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PasswordChange is one password change form.
type PasswordChange struct {
	Current, New string
}

// ChangePasswordOptions word the form and its two rules.
type ChangePasswordOptions struct{ Title, Current, New, Submit, Long, Different, Changed string }

// ChangePassword changes the current password; cue Success.
func ChangePassword(value *ui.Signal[PasswordChange], onSubmit func(value PasswordChange), o ChangePasswordOptions) ui.Element {
	if value == nil {
		panic("account: ChangePassword needs a value")
	}
	needs("ChangePassword", "onSubmit", onSubmit)
	def(&o.Title, "Change password")
	def(&o.Current, "Current password")
	def(&o.New, "New password")
	def(&o.Submit, "Update password")
	def(&o.Long, "At least 8 characters")
	def(&o.Different, "Different from the current one")
	def(&o.Changed, "Password updated")
	c := ui.Current()
	done := ui.NewSignal(false)
	long := func() bool { return utf8.RuneCountInString(value.Get().New) >= 8 }
	different := func() bool {
		v := value.Get()
		return v.New != "" && v.New != v.Current
	}
	root := card(formBase).Role(ui.RoleGroup)
	return root.Children(func() {
		head("lock-keyhole", o.Title, "")
		var current ui.Element
		ui.Column().BaseStyle(s.Gap(12)).Style(filled).Children(func() {
			edited := func() {
				done.Set(false)
				root.SetChanged()
			}
			current = partField(o.Current, "lock", value, func(v *PasswordChange) *string { return &v.Current }, true, edited)
			partField(o.New, "lock-keyhole", value, func(v *PasswordChange) *string { return &v.New }, true, edited)
		})
		ui.Column().BaseStyle(s.Gap(6)).Style(filled).Children(func() {
			met(o.Long, 0.78, long)
			met(o.Different, 0.78, different)
		})
		submits(o.Submit, "", current, func() bool { return value.Get().Current != "" && long() && different() }, sound.Success, func() {
			done.Set(true)
			c.Announce(o.Changed)
			kit.Log("ChangePassword", "changed")
			onSubmit(value.Peek())
		}).Style(filled)
		ui.Show(done, func() { note("circle-check", o.Changed, s.Palette.Success) })
	})
}
