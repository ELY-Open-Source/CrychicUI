package navigation

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	relatedBase = s.Of(upward, s.Width(320), s.Gap(2))
	relatedHead = s.Padding(4, 12)
)

// RelatedNav is a titled list of links after content.
func RelatedNav(title string, links []string, onPick func(link string)) ui.Element {
	if title == "" || len(links) == 0 || onPick == nil {
		panic(fmt.Sprintf("navigation: RelatedNav %q needs links and a pick or -1", title))
	}
	kit.Unique(links, same, who("RelatedNav", title))
	return ui.Column().BaseStyle(relatedBase).FocusGroup(ui.Vertical).Label(title).Children(func() {
		kit.Muted(title).BaseStyle(relatedHead).Style(bold, s.FontSize(kit.Rem(0.8)))
		for i, l := range links {
			hover := ui.NewSignal(false)
			kit.OnClick(rowBase(l).OnHover(hover.Set), sound.Tap, func() {
				onPick(l)
				kit.Log("RelatedNav", "picked", "index", i)
			}).Children(func() {
				ui.Text(l).Style(single, accent, s.Grow(1))
				glyph("arrow-right").Style(accent, nudged(hover.Get, 1, ui.Snappy))
			})
		}
	})
}
