package mail

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ContactCardOptions word the actions and field names.
type ContactCardOptions struct{ Call, Message, Email, Phone string }

// ContactCard shows a person; onAction gets "call" or "message".
func ContactCard(person Contact, onAction func(id string), o ContactCardOptions) ui.Element {
	validContact("ContactCard", person)
	if onAction == nil {
		panic("mail: ContactCard needs action state")
	}
	def(&o.Call, "Call")
	def(&o.Message, "Message")
	def(&o.Email, "Email")
	def(&o.Phone, "Phone")
	return card().Children(func() {
		ui.Column().BaseStyle(s.Gap(4), s.Align(s.Center), s.Padding(16, 12, 12, 12)).Style(filled).Children(func() {
			avatar(person.Name, 16)
			text(person.Name, 1, bold).BaseStyle(s.Padding(4, 0, 0, 0))
			if person.Role != "" {
				quiet(person.Role, 0.78)
			}
		})
		ui.Box().BaseStyle(across, s.Gap(24), s.Justify(s.Center), s.Padding(0, 12, 12, 12)).Style(filled).Children(func() {
			for _, item := range []struct{ label, mark, id string }{{o.Call, "phone", "call"}, {o.Message, "message-square", "message"}} {
				roundAction(item.label, always(item.mark), paint(s.Palette.Accent.Alpha(0.12), s.Palette.Accent), func() {
					sound.Play(sound.Tap)
					kit.Log("ContactCard", "action", "id", item.id)
					onAction(item.id)
				})
			}
		})
		ui.Column().BaseStyle(s.Padding(4, 0)).Style(filled, above).Children(func() {
			for _, f := range []struct{ name, mark, value string }{{o.Email, "mail", person.Email}, {o.Phone, "phone", person.Phone}} {
				if f.value == "" {
					continue
				}
				bar(s.Gap(10), s.Padding(8, 12)).Style(filled).Children(func() {
					glyph(f.mark, 14).Style(muted)
					ui.Column().BaseStyle(s.Gap(1)).Style(rest).Children(func() {
						quiet(f.name, 0.68)
						text(f.value, 0.82, line)
					})
				})
			}
		})
	})
}
