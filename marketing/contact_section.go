package marketing

import (
	"fmt"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ContactInfo is one way to reach the team.
type ContactInfo struct{ ID, Icon, Label, Value string }

// ContactForm is a visitor's message.
type ContactForm struct{ Name, Email, Text *ui.Signal[string] }

// ContactSectionOptions word the section.
type ContactSectionOptions struct{ Title, Text, Name, Email, Message, Send, Sent string }

// ContactSection is contact info beside a form; cue Success.
func ContactSection(info []ContactInfo, form ContactForm, sent *ui.Signal[bool], onSend func(), o ContactSectionOptions) ui.Element {
	def(&o.Title, "Get in touch")
	def(&o.Name, "Your name")
	def(&o.Email, "Email address")
	def(&o.Message, "How can we help?")
	def(&o.Send, "Send message")
	def(&o.Sent, "Thanks, we will reply within a day")
	if form.Name == nil || form.Email == nil || form.Text == nil || sent == nil {
		panic(fmt.Sprintf("marketing: ContactSection %q needs a form and a sent state", o.Title))
	}
	need("ContactSection", o.Title, "onSend", onSend)
	for _, in := range info {
		if blank(in.Icon) || blank(in.Value) {
			panic(fmt.Sprintf("marketing: ContactSection %q item %q needs an icon and a value", o.Title, in.Label))
		}
	}
	distinct("ContactSection", o.Title, info, func(in ContactInfo) string { return in.Label }, func(in ContactInfo) string { return in.ID })
	root := card(s.Padding(20)).Role(ui.RoleGroup)
	return root.Children(func() {
		ui.Box().BaseStyle(wrapping, s.Gap(24)).Style(filled).Children(func() {
			ui.Column().BaseStyle(s.Gap(12)).Style(flexible, s.Basis(kit.Space(44))).Children(func() {
				say(o.Title, 1.2, bold, filled)
				if o.Text != "" {
					mute(o.Text, 0.82, filled)
				}
				ui.Column().BaseStyle(s.Gap(10), s.Padding(4, 0, 0, 0)).Style(filled).Children(func() {
					arrive := kit.Stagger()
					for _, in := range info {
						arrive(ui.Box().BaseStyle(across, s.Gap(10)).Style(filled)).Children(func() {
							tile(in.Icon, s.Palette.Accent, 9)
							ui.Column().BaseStyle(s.Gap(1)).Style(flexible).Children(func() {
								mute(in.Label, 0.7, fullLine)
								say(in.Value, 0.84, bold, filled)
							})
						})
					}
				})
			})
			ui.Column().BaseStyle(s.Gap(10)).Style(flexible, s.Basis(kit.Space(56))).Children(func() { contactFields(root, form, sent, onSend, o) })
		})
	})
}

// contactFields are the inputs, the button and the thanks.
func contactFields(root ui.Element, form ContactForm, sent *ui.Signal[bool], onSend func(), o ContactSectionOptions) {
	ready := ui.NewMemo(func() bool {
		return !blank(form.Name.Get()) && validEmail(form.Email.Get()) && !blank(form.Text.Get()) && !sent.Get()
	})
	var name, button ui.Element
	edited := func() {
		sent.Set(false)
		root.SetChanged()
		kit.Log("ContactSection", "edited", "runes", utf8.RuneCountInString(form.Name.Peek()+form.Email.Peek()+form.Text.Peek()))
	}
	send := func() {
		if !ready.Get() {
			return
		}
		sent.Set(true)
		root.SetChanged()
		sound.Play(sound.Success)
		kit.Log("ContactSection", "sent")
		onSend()
		if button.Focused() && !ready.Get() {
			name.Focus() // the button turns off under the focus
		}
	}
	name = field(o.Name, "user", form.Name, edited, send, filled, s.MinWidth(0))
	field(o.Email, "mail", form.Email, edited, send, filled, s.MinWidth(0))
	ui.Column().BaseStyle(s.Padding(10, 12)).Style(filled, fieldLook, s.Radius(kit.Radius(1))).Children(func() {
		ui.TextAreaBase(form.Text).Lines(3, 6).OnChange(edited).Placeholder(o.Message).Label(o.Message).Style(rem(0.86), filled)
	})
	ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Justify(s.End)).Style(filled).Children(func() {
		button = action(o.Send, "send", true, 60).Style(fitting).Disabled(func() bool { return !ready.Get() }).OnClick(send)
	})
	ui.Column().Style(filled).Children(func() { ui.Show(sent, func() { thanks(o.Sent) }) })
}
