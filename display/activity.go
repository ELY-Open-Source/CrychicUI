package display

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var activityBase = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Width(s.Fill), s.Gap(4))

// Activity shows actor, action, object and time fading in.
func Activity(actor, action, object, when string) ui.Element {
	root := ui.Box().BaseStyle(activityBase).Children(func() {
		ui.Text(actor).Style(s.FontWeight(s.Bold))
		kit.Muted(action)
		ui.Text(object)
		ui.Box().Style(s.Grow(1))
		kit.Muted(when).Style(s.FontSize(kit.Rem(0.85)))
	})
	return kit.Arrive(root, kit.From{Fade: 1}, 0)
}
