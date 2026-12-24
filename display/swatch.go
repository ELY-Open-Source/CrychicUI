package display

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var swatchBase = s.Of(s.Size(32, 32), s.BorderWidth(1), s.BorderColor(s.Palette.Border), recolor)

// Swatch is a color sample with its hex value.
func Swatch[C s.ColorValue](color C) ui.Element {
	need(color, "Swatch", "color")
	var read func() s.Color
	switch x := any(color).(type) {
	case s.Color:
		read = func() s.Color { return x }
	case func() s.Color:
		read = x
	case ui.Reader[s.Color]:
		read = x.Get
	}
	c, shown := ui.Current(), checked(read, paints, "display: Swatch needs a color")
	return ui.Box().BaseStyle(valueBase).Children(func() {
		ui.Box().BaseStyle(swatchBase).Style(s.Radius(kit.Radius(1)), s.Background(shown))
		kit.Muted(func() string {
			// A palette color has channels only in a theme.
			v := c.Theme().Resolve(shown.Get())
			if v.A != 255 {
				return fmt.Sprintf("#%02X%02X%02X%02X", v.R, v.G, v.B, v.A)
			}
			return fmt.Sprintf("#%02X%02X%02X", v.R, v.G, v.B)
		}).Style(s.Font("monospace"), s.FontSize(kit.Rem(0.85)))
	})
}
