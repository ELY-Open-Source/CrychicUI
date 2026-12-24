package agent

import (
	"strings"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PromptBoxOptions tune a PromptBox.
type PromptBoxOptions struct {
	Placeholder, Attach, Send, Hint string
	// OnAttach runs as the user asks to attach.
	OnAttach func()
}

var (
	boxLook  = s.Of(filled, ringed, s.Background(s.Palette.Background), s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: kit.Shade(0.06)}))
	nameBase = s.Of(across, s.Gap(4), s.Padding(4, 8))
	unsent   = s.Of(s.Background(s.Palette.SurfaceHover), muted)
)

// PromptBox is a large prompt input with model and attach.
func PromptBox[M ui.StringValue](draft *ui.Signal[string], model M, onSend func(text string), o PromptBoxOptions) ui.Element {
	const bad = "agent: PromptBox needs a draft, a model and a send func"
	if draft == nil || kit.IsNil(model) || onSend == nil {
		panic(bad)
	}
	named := filledText(str(model), bad)
	def(&o.Placeholder, "Ask anything")
	def(&o.Attach, "Attach")
	def(&o.Send, "Send")
	def(&o.Hint, "Enter to send · Shift+Enter for a new line")
	blank := func() bool { return strings.TrimSpace(draft.Get()) == "" }
	root := ui.Column().BaseStyle(stackBase).Style(boxLook, s.Radius(kit.Radius(2)))
	sent := func(text string) {
		onSend(text)
		root.SetChanged()
		sound.Play(sound.Send)
		kit.Log("PromptBox", "sent", "runes", utf8.RuneCountInString(text))
	}
	return root.Children(func() {
		in := ui.TextAreaBase(draft).Lines(2, 8).Placeholder(o.Placeholder).OnTextKey(func(k ui.TextKey) bool {
			if k.Key != ui.KeyEnter || k.Mods != 0 {
				return false
			}
			if text := strings.TrimSpace(k.Text()); text != "" {
				k.SetText("")
				sent(text)
			}
			return true
		}).OnChange(func() { root.SetChanged() })
		in.Label(o.Placeholder).Style(filled)
		ui.Row().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
			kit.OnClick(round(o.Attach, "paperclip"), sound.Tap, func() {
				kit.Log("PromptBox", "attach")
				if o.OnAttach != nil {
					o.OnAttach()
				}
			})
			ui.Row().BaseStyle(nameBase).Style(kept, pill, s.Background(s.Palette.Surface)).Children(func() {
				glyph("sparkles").Style(accent)
				ui.Text(named).Style(rem(0.8), kept)
			})
			note(o.Hint, 0.75).Style(restLine)
			send := kit.Press(ui.ButtonBase().BaseStyle(roundBase).Style(kept, pill, solid, s.When(blank, unsent)).
				Label(o.Send).Tooltip(o.Send)).Disabled(blank)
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
			}).Children(func() { glyph("arrow-up") })
		})
	})
}
