package button

import (
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var nudged = s.Of(snappy, s.GroupHover(s.X(2)))

// IconLabel pairs an icon and text with motion.
func IconLabel[L ui.StringValue](label L, iconName string, onClick func()) ui.Element {
	b := textButton("IconLabel", label, sound.Tap, onClick).Style(s.TextColor(s.Palette.Text), surface, reacting)
	return b.Group().Children(func() {
		glyph(iconName).Style(nudged)
		words(label)
	})
}
