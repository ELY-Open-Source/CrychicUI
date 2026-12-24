package marketing

import (
	"fmt"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NewsletterOptions word the signup band.
type NewsletterOptions struct{ Title, Text, Label, Send, Sent, Note string }

// Newsletter signs up a valid email; cue Success.
func Newsletter(email *ui.Signal[string], sent *ui.Signal[bool], onSend func(), o NewsletterOptions) ui.Element {
	def(&o.Title, "Get the monthly letter")
	if email == nil || sent == nil {
		panic(fmt.Sprintf("marketing: Newsletter %q needs an email and a sent state", o.Title))
	}
	need("Newsletter", o.Title, "onSend", onSend)
	def(&o.Label, "Email address")
	def(&o.Send, "Subscribe")
	def(&o.Sent, "You're on the list")
	ready := ui.NewMemo(func() bool { return validEmail(email.Get()) && !sent.Get() })
	root := card(s.Gap(12), s.Padding(24, 20)).Style(s.Background(mixed(s.Palette.Background, s.Palette.Accent, 0.04))).Role(ui.RoleGroup)
	var in, button ui.Element
	send := func() {
		if !ready.Get() {
			return
		}
		sent.Set(true)
		root.SetChanged()
		sound.Play(sound.Success)
		kit.Log("Newsletter", "subscribed")
		onSend()
		if button.Focused() && !ready.Get() {
			in.Focus() // the button turns off under the focus
		}
	}
	return root.Children(func() {
		ui.Box().BaseStyle(across, s.Gap(12)).Style(filled).Children(func() {
			tile("mail", s.Palette.Accent, 11)
			ui.Column().BaseStyle(s.Gap(2)).Style(flexible).Children(func() {
				say(o.Title, 1.05, bold, filled)
				if o.Text != "" {
					mute(o.Text, 0.8, filled)
				}
			})
		})
		ui.Box().BaseStyle(across, s.Wrap(true), s.Gap(8)).Style(filled).Children(func() {
			in = emailField(o.Label, email, func() {
				sent.Set(false)
				root.SetChanged()
				kit.Log("Newsletter", "edited", "runes", utf8.RuneCountInString(email.Peek()))
			}, send)
			button = action(o.Send, "arrow-right", true, 60).Disabled(func() bool { return !ready.Get() }).OnClick(send)
		})
		ui.Column().Style(filled).Children(func() {
			ui.Show(sent, func() { thanks(o.Sent) }, func() {
				if o.Note != "" {
					mute(o.Note, 0.74, filled)
				}
			})
		})
	})
}
