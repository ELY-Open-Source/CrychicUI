package mail

import (
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Compose is one outgoing message.
type Compose struct {
	To, Subject, Body string
}

// ComposeWindowOptions word the window and its fields.
type ComposeWindowOptions struct{ Title, To, Subject, Body, Send string }

var (
	noteBase = s.Of(s.Cursor(s.CursorText), s.Padding(10, 12))
	sendBase = s.Padding(8, 16)
	sendLook = s.Of(pill, s.TextColor(s.Palette.AccentText), s.Background(s.Palette.Accent), s.Hover(s.Background(s.Palette.AccentHover)))
)

// ComposeWindow edits and sends mail; cue Send.
func ComposeWindow(value *ui.Signal[Compose], onSend func(), o ComposeWindowOptions) ui.Element {
	if value == nil {
		panic("mail: ComposeWindow needs a value")
	}
	need(onSend, "ComposeWindow", "onSend")
	def(&o.Title, "New message")
	def(&o.To, "To")
	def(&o.Subject, "Subject")
	def(&o.Body, "Message")
	def(&o.Send, "Send")
	valid := ui.NewMemo(func() bool {
		v := value.Get()
		_, err := mail.ParseAddress(v.To)
		return err == nil && strings.TrimSpace(v.Subject) != "" && strings.TrimSpace(v.Body) != ""
	})
	root := card()
	changed := func() { root.SetChanged() }
	return root.Children(func() {
		kit.CardHead("pen-line", o.Title, nil)
		field := func(label string, at func(*Compose) *string) (in ui.Element) {
			text, save := part(value, at)
			bar(s.Gap(8), s.Padding(8, 12)).Style(filled, below).Children(func() {
				quiet(label, 0.8, cut, kept).BaseStyle(s.Width(56))
				in = ui.TextInputBase(text).Placeholder(label).OnChange(func() { save(changed) }).Label(label).
					Style(s.FontSize(kit.Rem(0.85)), rest)
			})
			return in
		}
		to := field(o.To, func(v *Compose) *string { return &v.To })
		field(o.Subject, func(v *Compose) *string { return &v.Subject })
		body, save := part(value, func(v *Compose) *string { return &v.Body })
		ui.TextAreaBase(body).Lines(5, 10).Placeholder(o.Body).OnChange(func() { save(changed) }).Label(o.Body).
			BaseStyle(noteBase).Style(s.FontSize(kit.Rem(0.85)), filled)
		ui.Box().BaseStyle(across, s.Justify(s.End), s.Padding(8, 12)).Style(filled, above).Children(func() {
			send := kit.Press(ui.ButtonBase().BaseStyle(sendBase).Style(sendLook).Label(o.Send))
			send.Disabled(func() bool { return !valid.Get() }).OnClick(func() {
				sound.Play(sound.Send)
				kit.Log("ComposeWindow", "sent", "bodyRunes", utf8.RuneCountInString(value.Peek().Body))
				onSend()
				if !valid.Peek() && send.Focused() {
					to.Focus() // Send turns off under the focus
				}
			}).Children(func() {
				bar(s.Gap(6)).Children(func() {
					text(o.Send, 0.85, bold, kept)
					glyph("send", 14)
				})
			})
		})
	})
}
