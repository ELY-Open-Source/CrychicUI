package chat

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SendState is where an outgoing message stands.
type SendState uint8

// Send states.
const (
	Sending SendState = iota
	Failed
	sendStateCount
)

// MessageStatusOptions name the states and retry.
type MessageStatusOptions struct {
	Sending, Failed, Retry string
}

var (
	retryBase = s.Of(across, kept, s.Gap(6), s.Padding(6, 12))
	retryLook = s.Of(pill, danger, s.Hover(s.Background(s.Palette.Danger.Alpha(0.12))))
)

// MessageStatus shows a sending clock or a failed retry.
func MessageStatus(state func() SendState, retry func(), o MessageStatusOptions) ui.Element {
	need("MessageStatus", "state", state)
	now := valid(state, func(v SendState) {
		if v >= sendStateCount || retry == nil {
			panic(fmt.Sprintf("chat: MessageStatus state %d needs a retry func", v))
		}
	})
	def(&o.Sending, "Sending")
	def(&o.Failed, "Failed")
	def(&o.Retry, "Retry")
	sending := func() bool { return now.Get() == Sending }
	root := ui.Box().BaseStyle(across, s.Gap(4)).Style(hugged).Role(ui.RoleStatus).
		Label(pick(sending, o.Sending, o.Failed)).Tooltip(pick(sending, o.Sending, ""))
	return root.Children(func() {
		ui.Show(sending, func() { glyph("clock-3").Style(muted, spinning(2*time.Second)) }, func() {
			glyph("triangle-alert").Style(danger)
			pressable(retryBase, o.Retry, retryLook).OnClick(func() {
				retry()
				root.SetChanged()
				sound.Play(sound.Send)
				kit.Log("MessageStatus", "retried")
			}).Children(func() {
				glyph("rotate-cw")
				ui.Text(o.Retry).Style(bold, oneLine, rem(0.9))
			})
		})
	})
}
