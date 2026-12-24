package desktop

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Access is a permission answer.
type Access int

// Answers.
const (
	Undecided Access = iota
	Allowed
	Denied
)

// PermissionPromptOptions word the prompt; Title formats app and resource.
type PermissionPromptOptions struct{ Icon, Title, Text, Allow, Deny, Allowed, Denied string }

var (
	permissionBase = s.Of(s.Gap(12), s.Padding(20), centered)
	answerBase     = s.Of(middle, s.Padding(8, 12))
	answerLook     = s.Of(s.Grow(1), pill, s.BorderWidth(2), s.BorderColor(s.Palette.Border))
	denyLook       = s.Of(surfaces(s.Palette.Background, s.Palette.SurfaceHover), s.Checked(s.BorderColor(s.Palette.Accent)))
	allowLook      = s.Of(accented, s.Checked(s.BorderColor(s.Palette.Text.Alpha(0.3))))
)

// PermissionPrompt asks to allow access; cue Tap.
func PermissionPrompt(app, resource string, access *ui.Signal[Access], o PermissionPromptOptions) ui.Element {
	def(&o.Icon, "shield")
	def(&o.Title, "%s would like to access your %s")
	def(&o.Allow, "Allow")
	def(&o.Deny, "Don't allow")
	def(&o.Allowed, "Access allowed. Change it in Settings.")
	def(&o.Denied, "Access denied. Change it in Settings.")
	bad := fmt.Sprintf("desktop: PermissionPrompt %q needs a resource and a known answer", app)
	if blank(app) || blank(resource) || access == nil {
		panic(bad)
	}
	ui.Effect(func() {
		if a := access.Get(); a < Undecided || a > Denied {
			panic(bad)
		}
	})
	title := fmt.Sprintf(o.Title, app, resource)
	root := card(permissionBase).Role(ui.RoleAlertDialog).Label(title)
	answer := func(a Access, label string, look s.Attr) {
		b := kit.Press(ui.ButtonBase().BaseStyle(answerBase).Label(label).Checked(func() bool { return access.Get() == a }).
			Style(answerLook, look, s.Basis(kit.Space(30))))
		b.OnClick(func() {
			if access.Peek() == a {
				return
			}
			access.Set(a)
			root.SetChanged()
			sound.Play(sound.Tap)
			kit.Log("PermissionPrompt", "answered", "allowed", a == Allowed)
		}).Children(func() { ui.Text(label).Style(rem(0.8), bold, fullLine, center) })
	}
	return root.Children(func() {
		kit.Arrive(tile(o.Icon, s.Palette.Accent, 12).Style(pill), kit.From{Scale: 0.6, Fade: 1}, 0)
		ui.Text(title).Style(rem(0.92), bold, filled, center)
		if o.Text != "" {
			kit.Muted(o.Text).Style(rem(0.8), filled, center)
		}
		ui.Row().BaseStyle(across, s.Gap(8)).Style(filled, s.Wrap(true)).Children(func() {
			answer(Denied, o.Deny, denyLook)
			answer(Allowed, o.Allow, allowLook)
		})
		ui.DynamicOn(access.Get, func(a Access) {
			switch a {
			case Allowed:
				answered("circle-check", o.Allowed, s.Palette.Success)
			case Denied:
				answered("circle-x", o.Denied, s.Palette.Danger)
			}
		})
	})
}

func answered(mark, note string, ink s.Color) {
	row := ui.Row().BaseStyle(across, s.Gap(6)).Style(filled)
	kit.Arrive(row, kit.From{Y: 4, Fade: 1}, 0).Children(func() {
		glyph(mark, 14).Style(s.TextColor(ink))
		kit.Muted(note).Style(rem(0.76), rest)
	})
}
