package chat

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HandoffOptions word the event, "%s" taking the name.
type HandoffOptions struct {
	Joined string
}

var handoffBase = s.Of(across, s.Justify(s.Center), s.Gap(8))

// Handoff is an "agent joined" event with an avatar.
func Handoff(name string, image func() *ui.Bitmap, at time.Time, o HandoffOptions) ui.Element {
	if name == "" || at.IsZero() {
		panic(fmt.Sprintf("chat: Handoff %q needs a name and a time", name))
	}
	def(&o.Joined, "%s joined the chat")
	root := ui.Box().BaseStyle(handoffBase).Style(filled).Role(ui.RoleStatus)
	return kit.Arrive(root, fadingIn, 0).Children(func() {
		display.Avatar(name, image)
		ui.Column().Children(func() {
			ui.Text(sprintf(o.Joined, name)).Style(rem(0.9))
			note(when(at), 0.75)
		})
	})
}
