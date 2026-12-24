package navigation

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	footerBase = s.Of(s.Direction(s.Horizontal), s.Align(s.Start), s.Wrap(true), s.Gap(40), s.Padding(16))
	footerCol  = s.Of(s.Direction(s.Vertical), s.Align(s.Start), s.Gap(8))
)

// FooterNav is columns of links under titles.
func FooterNav(label string, gs []LinkGroup, onPick func(group, link string)) ui.Element {
	groups("FooterNav", label, gs, onPick)
	size := kit.Rem(0.85)
	return ui.Row().BaseStyle(footerBase).Style(fill).Label(label).Children(func() {
		for g, grp := range gs {
			kit.Arrive(ui.Column().BaseStyle(footerCol), kit.From{Y: 8, Fade: 1}, 0).Children(func() {
				ui.Text(grp.Title).Style(bold, single, s.FontSize(size))
				for i, l := range grp.Links {
					b := kit.Press(ui.ButtonBase().Label(l).BaseStyle(line).Style(fgLook, s.Radius(kit.Radius(1))))
					kit.OnClick(b, sound.Tap, func() {
						onPick(grp.ID, l)
						kit.Log("FooterNav", "picked", "group", g, "index", i)
					}).Children(func() { ui.Text(l).Style(single) })
				}
			})
		}
	})
}
