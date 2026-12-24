package chat

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SystemMessage is a centered muted event line.
func SystemMessage(text string) ui.Element {
	if text == "" {
		panic("chat: SystemMessage needs text")
	}
	root := ui.Box().BaseStyle(across, s.Justify(s.Center)).Style(filled).Role(ui.RoleStatus)
	return kit.Arrive(root, fadingIn, 0).Children(func() {
		kit.Muted(text).BaseStyle(s.Padding(2, 8)).Style(pill, surface, rem(0.8))
	})
}
