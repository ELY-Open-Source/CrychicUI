package button

import (
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var slid = s.Of(snappy, s.GroupHover(s.X(4)))

// ArrowButton slides its arrow right on hover.
func ArrowButton[L ui.StringValue](label L, onClick func()) ui.Element {
	return textButton("ArrowButton", label, sound.Tap, onClick).Style(surface).Group().Children(func() {
		words(label)
		glyph("arrow-right").Style(slid)
	})
}
