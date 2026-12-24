package navigation

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	barBase  = s.Of(across, s.Gap(24), s.Padding(4, 16))
	barLook  = s.Of(fill, framed, s.Background(s.Palette.Background))
	barLinks = s.Of(across, s.Gap(4))
	barLink  = s.Of(upward, s.NoShrink(true), s.Gap(6), s.Padding(8, 8, 0, 8))
	barEnd   = s.Of(across, s.Gap(8))
)

// Navbar is a brand, links and actions; the underline slides.
func Navbar(brand string, links []string, active *ui.Signal[string], actions func()) ui.Element {
	const bad = "navigation: Navbar needs a brand, links and an active index"
	if brand == "" || len(links) == 0 || active == nil {
		panic(bad)
	}
	kit.Unique(links, same, who("Navbar", brand))
	oneOf(bad, links, active)
	slide := slides()
	root := ui.Row().BaseStyle(barBase).Style(barLook, s.Radius(kit.Radius(1)))
	return root.Children(func() {
		ui.Text(brand).Style(bold, single, s.FontSize(kit.Rem(1.1)))
		ui.Row().BaseStyle(barLinks).Style(s.Grow(1)).FocusGroup(ui.Horizontal).Label(brand).Children(func() {
			for i, l := range links {
				on := func() bool { return active.Get() == l }
				b := kit.Press(ui.ButtonBase().Label(l).Checked(on).BaseStyle(barLink).Style(fgLook))
				kit.OnClick(b, sound.Tap, choose(root, "Navbar", active, l, i)).Children(func() {
					ui.Text(l).Style(single)
					underline(on, slide)
				})
			}
		})
		if actions != nil {
			ui.Row().BaseStyle(barEnd).Children(actions)
		}
	})
}
