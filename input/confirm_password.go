package input

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ConfirmPasswordOptions tune a ConfirmPassword.
type ConfirmPasswordOptions struct {
	// Password, Confirm and Error are caller copy.
	Password, Confirm, Error string
}

// ConfirmPassword compares two masked fields and draws a match mark.
func ConfirmPassword(password, confirm *ui.Signal[string], o ConfirmPasswordOptions) ui.Element {
	if password == nil || confirm == nil {
		panic("input: ConfirmPassword needs both values")
	}
	def(&o.Password, "Password")
	def(&o.Confirm, "Confirm password")
	def(&o.Error, "Passwords do not match.")
	match := func() bool { return password.Get() != "" && password.Get() == confirm.Get() }
	root := stack(8)
	return root.Children(func() {
		var matched bool
		masked := func(value *ui.Signal[string], label string) {
			in := themed(value, label).Password(true)
			in.Label(label)
			forward(root, in.Element)
			in.OnChange(func() {
				if match() && !matched {
					sound.Play(sound.Success)
				}
			})
		}
		masked(password, o.Password)
		masked(confirm, o.Confirm)
		// It runs after the edit's own handler.
		ui.Watch(match, func(now, _ bool) { matched = now })
		ui.Box().BaseStyle(across, s.Gap(4)).Children(func() {
			ui.Show(match, func() {
				kit.Arrive(glyph(icon.Must("check-circle")).Style(s.TextColor(s.Palette.Success)), kit.From{Scale: 0.5, Fade: 1}, 0)
			}, func() {
				ui.Show(func() bool { return confirm.Get() != "" }, func() {
					ui.Text(o.Error).Style(s.TextColor(s.Palette.Danger), s.FontSize(kit.Rem(0.85)))
				})
			})
		})
	})
}
