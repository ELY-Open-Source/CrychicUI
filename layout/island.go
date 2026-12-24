package layout

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Island is an inverted pill; its size springs.
func Island(content func()) ui.Element {
	need("Island", "content", content)
	return ui.Box().BaseStyle(rowed, s.Gap(8), s.Padding(8, 16)).
		Style(springy, s.Radius(999), s.Overflow(s.ClipX), s.Background(s.Palette.Text), s.TextColor(s.Palette.Background),
			s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: kit.Shade(0.06)})).Children(content)
}
