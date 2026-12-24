package motion

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var zooming = s.Of(s.GroupHover(s.Scale(1.06)), ui.Animate(&ui.Transition{Animation: ui.Smooth, Pose: true}))

// HoverZoom scales content inside a clip while hovered.
func HoverZoom(content func()) ui.Element {
	if content == nil {
		panic("motion: HoverZoom needs content")
	}
	return ui.Box().Style(s.Overflow(s.Clip), s.Radius(kit.Radius(1))).Group().Children(func() {
		ui.Box().Style(zooming).Children(content)
	})
}
