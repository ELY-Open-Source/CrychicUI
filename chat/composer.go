package chat

import (
	"strings"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ComposerOptions tune a Composer.
type ComposerOptions struct {
	Placeholder, Attach, Send string
	// OnAttach runs as the user asks to attach.
	OnAttach func()
}

var (
	composerBase = s.Of(s.Direction(s.Horizontal), s.Align(s.End), s.Gap(8), s.Padding(8))
	composerLook = s.Of(filled, bordered, s.Background(s.Palette.Background))
)

// Composer has attach, a text area and send; Enter sends.
func Composer(draft *ui.Signal[string], onSend func(text string), o ComposerOptions) ui.Element {
	if draft == nil || onSend == nil {
		panic("chat: Composer needs a draft and a send func")
	}
	def(&o.Placeholder, "Message")
	def(&o.Attach, "Attach")
	def(&o.Send, "Send")
	root := ui.Box().BaseStyle(composerBase).Style(composerLook, rounded())
	sent := func(text string) {
		onSend(text)
		root.SetChanged()
		sound.Play(sound.Send)
		kit.Log("Composer", "sent", "runes", utf8.RuneCountInString(text))
	}
	return root.Children(func() {
		kit.OnClick(round(o.Attach, "paperclip"), sound.Tap, func() {
			kit.Log("Composer", "attach")
			if o.OnAttach != nil {
				o.OnAttach()
			}
		})
		in := ui.TextAreaBase(draft).Lines(1, 6).Placeholder(o.Placeholder).OnTextKey(func(k ui.TextKey) bool {
			if k.Key != ui.KeyEnter || k.Mods != 0 {
				return false
			}
			if text := strings.TrimSpace(k.Text()); text != "" {
				k.SetText("")
				sent(text)
			}
			return true
		}).OnChange(func() { root.SetChanged() })
		in.Label(o.Placeholder).Style(flexible, s.PaddingX(0), s.PaddingY(kit.Space(1.5)))
		send := pressable(roundBase, o.Send, pill, solid).Tooltip(o.Send).
			Disabled(func() bool { return strings.TrimSpace(draft.Get()) == "" })
		send.OnClick(func() {
			text := strings.TrimSpace(draft.Peek())
			if text == "" {
				return
			}
			draft.Set("")
			sent(text)
			// Send turns off under its focus.
			if send.Focused() && strings.TrimSpace(draft.Peek()) == "" {
				in.Focus()
			}
		}).Children(func() { glyph("send") })
	})
}
