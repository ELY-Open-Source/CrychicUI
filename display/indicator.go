package display

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var indicatorBase = s.Of(s.AlignSelf(s.Start), s.Size(10, 10), s.Radius(999), recolor)

// Indicator is a colored dot animating to new states.
func Indicator[C s.ColorValue](color C) ui.Element {
	need(color, "Indicator", "color")
	return ui.Box().BaseStyle(indicatorBase).Style(s.Background(color))
}
