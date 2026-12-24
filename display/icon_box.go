package display

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// IconBoxOptions tune an IconBox.
type IconBoxOptions struct {
	// Color tints both and is followed; unset is Accent.
	Color func() s.Color
}

var iconBoxBase = s.Of(s.AlignSelf(s.Start), s.Size(40, 40), s.Align(s.Center), s.Justify(s.Center), recolor)

// IconBox is an icon in a tinted rounded square.
func IconBox(name string, o IconBoxOptions) ui.Element {
	color := func() s.Color {
		if o.Color != nil {
			if c := o.Color(); paints(c) {
				return c
			}
		}
		return s.Palette.Accent
	}
	return ui.Column().BaseStyle(iconBoxBase).Style(s.Radius(kit.Radius(1)), s.TextColor(color),
		s.Background(func() s.Color { return color().Alpha(0.14) })).Children(func() {
		ui.Icon(icon.Must(name)).Style(s.Size(16, 16))
	})
}
