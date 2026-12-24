package overlay

import (
	"reflect"

	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BusyVeil covers content with a spinner and message while busy.
func BusyVeil[B ui.BoolValue, M ui.StringValue](busy B, message M, content func()) ui.Element {
	if blank(message) || content == nil {
		panic("overlay: BusyVeil needs a message and content")
	}
	nonNil("BusyVeil", "busy", busy)
	on := follow[bool](busy)
	if on == nil {
		fixed := reflect.ValueOf(busy).Bool()
		on = func() bool { return fixed }
	}
	moved(on, "BusyVeil")
	return ui.Box().Busy(on).Children(func() {
		cover(on, sharp, content, func() {
			ui.Column().BaseStyle(veilBase).Style(filled, s.Height(s.Fill), s.Radius(kit.Radius(1)), s.Background(s.Palette.Background.Alpha(0.85))).
				Role(ui.RoleStatus).Label(message).Children(func() {
				feedback.Spin(current(message), feedback.SpinOptions{}).Label(message)
				kit.Muted(message)
			})
		})
	})
}
