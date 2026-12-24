package display

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ListItemOptions tune a ListItem.
type ListItemOptions struct {
	// Icon leads the row.
	Icon string
	// OnClick makes the row a button; nil leaves it static.
	OnClick func()
}

var itemBase = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Start), s.Width(s.Fill), s.Gap(12), s.Padding(8, 12),
	s.Background(s.Palette.SurfaceHover.Alpha(0)), s.Hover(s.Background(s.Palette.SurfaceHover)), recolor)

// ListItem is an icon, text and trailing slot row.
func ListItem(title, subtitle string, o ListItemOptions, trailing func()) ui.Element {
	var root ui.Element
	if o.OnClick != nil {
		root = kit.OnClick(ui.ButtonBase().Label(title), sound.Tap, o.OnClick)
		root.Style(s.NoShrink(true))
	} else {
		root = ui.Box()
	}
	return root.BaseStyle(itemBase).Style(s.Radius(kit.Radius(1))).Children(func() {
		if o.Icon != "" {
			ui.Icon(icon.Must(o.Icon)).Style(s.Size(16, 16), s.TextColor(s.Palette.TextMuted))
		}
		ui.Column().BaseStyle(s.Grow(1), s.Gap(2)).Children(func() {
			ui.Text(title)
			if subtitle != "" {
				kit.Muted(subtitle).Style(s.FontSize(kit.Rem(0.85)))
			}
		})
		if trailing != nil {
			ui.Row().Children(trailing)
		}
	})
}
