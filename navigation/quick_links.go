package navigation

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	quickBase = s.Of(s.Columns(s.Repeat(3, s.Fr(1))), s.Gap(8))
	quickTile = s.Of(s.Direction(s.Vertical), s.Align(s.Start), s.Gap(8), s.Padding(12))
	quickLook = s.Of(framed, s.Background(s.Palette.Surface), s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: kit.Shade(0.06)}),
		s.Hover(s.Y(-4), s.Shadow(s.BoxShadow{Y: 4, Blur: 8, Color: kit.Shade(0.14)})))
)

// QuickLinks is a grid of lifting icon tiles.
func QuickLinks(label string, links []NavItem, onPick func(id string)) ui.Element {
	if label == "" || len(links) == 0 || onPick == nil {
		panic(fmt.Sprintf("navigation: QuickLinks %q needs links and a pick or -1", label))
	}
	for _, l := range links {
		if l.Label == "" {
			panic(fmt.Sprintf("navigation: QuickLinks %q links need labels", label))
		}
		icon.Must(l.Icon)
	}
	kit.Unique(links, navID, who("QuickLinks", label))
	return ui.Box().BaseStyle(quickBase).Style(fill).Label(label).Children(func() {
		for i, l := range links {
			tile := kit.Press(ui.ButtonBase().Label(l.Label).BaseStyle(quickTile).Style(quickLook, s.Radius(kit.Radius(1))))
			kit.OnClick(tile, sound.Tap, func() {
				onPick(l.ID)
				kit.Log("QuickLinks", "picked", "index", i)
			}).Children(func() {
				glyph(l.Icon).Style(accent, start)
				ui.Text(l.Label).Style(single)
			})
		}
	})
}
