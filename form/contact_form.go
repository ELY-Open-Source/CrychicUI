package form

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// Contact is the value a ContactForm edits.
type Contact struct{ Name, Email, Message string }

// ContactFormOptions tune a ContactForm.
type ContactFormOptions struct {
	// Labels first, then the error messages.
	Name, Email, Message, Send          string
	NameError, EmailError, MessageError string
}

// ContactForm takes name, email and message; Send enables when valid.
func ContactForm(value *ui.Signal[Contact], onSend func(), o ContactFormOptions) ui.Element {
	if value == nil {
		panic("form: ContactForm needs a value")
	}
	needs("ContactForm", "onSend", onSend)
	def(&o.Name, "Name")
	def(&o.Email, "Email")
	def(&o.Message, "Message")
	def(&o.Send, "Send")
	def(&o.NameError, "Enter your name.")
	def(&o.EmailError, "Enter a valid email address.")
	def(&o.MessageError, "Write a message.")
	noName := func() bool { return blank(value.Get().Name) }
	badEmail := func() bool { return !emailPattern.MatchString(value.Get().Email) }
	noMessage := func() bool { return blank(value.Get().Message) }
	root, contact := stack(formBase), whole(value)
	return root.Children(func() {
		name := entry(o.Name, o.NameError, noName, func() ui.Element {
			return piece(root, contact, func(v *Contact) *string { return &v.Name }, textField)
		})
		entry(o.Email, o.EmailError, badEmail, func() ui.Element {
			return piece(root, contact, func(v *Contact) *string { return &v.Email }, textField)
		})
		entry(o.Message, o.MessageError, noMessage, func() ui.Element {
			return piece(root, contact, func(v *Contact) *string { return &v.Message }, area(4, 8))
		})
		submits(o.Send, sound.Send, name, func() bool { return !noName() && !badEmail() && !noMessage() }, func() {
			kit.Log("ContactForm", "send", "message", len(value.Peek().Message))
			onSend()
		})
	})
}
