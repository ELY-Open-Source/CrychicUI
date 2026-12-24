package chat

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ChatHeaderOptions name the call buttons and hear them.
type ChatHeaderOptions struct {
	Voice, Video     string
	OnVoice, OnVideo func()
}

var headerBase = s.Of(across, s.Gap(12), s.Padding(8, 12))

// ChatHeader shows avatar, name, status and call buttons.
func ChatHeader[S ui.StringValue](name string, status S, image func() *ui.Bitmap, o ChatHeaderOptions) ui.Element {
	state := filledText(status, fmt.Sprintf("chat: ChatHeader %q needs a name and a status", name), name)
	def(&o.Voice, "Voice call")
	def(&o.Video, "Video call")
	root := ui.Column().Style(filled).Role(ui.RoleGroup).Label(name)
	call := func(label, glyphName, event string, fn func()) {
		round(label, glyphName).OnClick(func() {
			root.SetChanged()
			sound.Play(sound.Tap)
			kit.Log("ChatHeader", event)
			if fn != nil {
				fn()
			}
		})
	}
	return root.Children(func() {
		ui.Box().BaseStyle(headerBase).Style(filled).Children(func() {
			display.Avatar(name, image)
			ui.Column().Style(flexible).Children(func() {
				ui.Text(name).Style(bold, oneLine)
				fading(state.Get).Style(muted, rem(0.8))
			})
			call(o.Voice, "phone", "voice", o.OnVoice)
			call(o.Video, "video", "video", o.OnVideo)
		})
		ui.Box().Style(filled, s.Height(1), s.Background(s.Palette.Border))
	})
}
