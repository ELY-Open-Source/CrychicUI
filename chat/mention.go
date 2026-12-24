package chat

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	mentionBase = s.Of(across, kept, s.Padding(0, 4))
	mentionLook = s.Of(accent, s.Background(s.Palette.Accent.Alpha(0.1)), s.Hover(s.Background(s.Palette.Accent.Alpha(0.2))))
)

// Mention is a highlighted "@name" in text.
func Mention(name string, onOpen func()) ui.Element {
	if name == "" {
		panic("chat: Mention needs a name")
	}
	need("Mention", "onOpen", onOpen)
	return kit.OnClick(pressable(mentionBase, "@"+name, mentionLook, rounded()), sound.Tap, func() {
		kit.Log("Mention", "opened")
		onOpen()
	}).Children(func() { ui.Text("@"+name).Style(bold, oneLine) })
}
