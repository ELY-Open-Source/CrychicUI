package desktop

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WindowFrameOptions mark an inactive window.
type WindowFrameOptions struct {
	// Inactive follows; nil is the active window.
	Inactive func() bool
}

var resting = s.Shadow(s.BoxShadow{Y: 2, Blur: 8, Color: s.Palette.Text.Alpha(0.08)})

// WindowFrame is a window with a title bar around body.
func WindowFrame[T ui.StringValue](title T, o WindowFrameOptions, body func()) ui.Element {
	name, inactive := words(title), optional(o.Inactive)
	if first := ui.Untrack(name); blank(first) || body == nil {
		panic(fmt.Sprintf("desktop: WindowFrame %q needs a title and a body", first))
	}
	return window().Role(ui.RoleGroup).Label(name).Style(s.When(inactive, resting)).Children(func() {
		titleBar(name, func() bool { return !inactive() })
		ui.Column().BaseStyle(s.Padding(16)).Style(filled).Children(body)
	})
}
