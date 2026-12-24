package chat

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ReplyQuoteOptions tune a ReplyQuote.
type ReplyQuoteOptions struct {
	// Label names the quote for assistive technology.
	Label string
}

var (
	quoteBase = s.Of(s.Direction(s.Horizontal), s.Align(s.Stretch), kept, s.Gap(8), s.Padding(6, 8))
	quoteLook = s.Of(filled, s.Background(s.Palette.Text.Alpha(0.05)), s.Hover(s.Background(s.Palette.Text.Alpha(0.1))))
)

// ReplyQuote quotes a message; a click jumps to it.
func ReplyQuote(sender, text string, onJump func(), o ReplyQuoteOptions) ui.Element {
	if sender == "" || text == "" {
		panic(fmt.Sprintf("chat: ReplyQuote %q needs a sender and text", sender))
	}
	need(fmt.Sprintf("ReplyQuote %q", sender), "onJump", onJump)
	def(&o.Label, "Quoted message")
	return kit.OnClick(pressable(quoteBase, o.Label, quoteLook, rounded()), sound.Tap, func() {
		kit.Log("ReplyQuote", "jumped")
		onJump()
	}).Children(func() {
		ui.Box().BaseStyle(s.Width(3)).Style(kept, pill, s.Background(s.Palette.Accent))
		ui.Column().Style(flexible).Children(func() {
			ui.Text(sender).Style(bold, accent, oneLine, rem(0.85))
			note(text, 0.9).Style(oneLine)
		})
	})
}
