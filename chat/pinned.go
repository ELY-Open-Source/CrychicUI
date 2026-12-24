package chat

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PinnedOptions tune a Pinned bar.
type PinnedOptions struct {
	// Label names the bar for assistive technology.
	Label string
}

var (
	pinnedBase = s.Of(across, kept, s.Gap(8), s.Padding(8, 12))
	pinnedLook = s.Of(filled, bordered, surface, hovering)
)

// Pinned is a pinned message bar; a click jumps.
func Pinned(sender, text string, onJump func(), o PinnedOptions) ui.Element {
	if sender == "" || text == "" {
		panic(fmt.Sprintf("chat: Pinned %q needs a sender and text", sender))
	}
	need(fmt.Sprintf("Pinned %q", sender), "onJump", onJump)
	def(&o.Label, "Pinned message")
	root := kit.Arrive(pressable(pinnedBase, o.Label, pinnedLook, rounded()), kit.From{Y: -8, Fade: 1}, 0)
	return kit.OnClick(root, sound.Tap, func() {
		kit.Log("Pinned", "jumped")
		onJump()
	}).Children(func() {
		glyph("pin").Style(accent)
		ui.Column().Style(flexible).Children(func() {
			ui.Text(sender).Style(bold, accent, oneLine, rem(0.8))
			ui.Text(text).Style(oneLine, rem(0.9))
		})
	})
}
