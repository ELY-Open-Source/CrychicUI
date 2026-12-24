package navigation

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	railBase = s.Of(s.Direction(s.Vertical), s.Align(s.Center), s.Width(80), s.Gap(12), s.Padding(12, 0))
	railItem = s.Of(s.Direction(s.Vertical), s.Align(s.Center), s.NoShrink(true), s.Gap(4))
	railFace = s.Of(center, s.Size(56, 32))
)

// NavRail is a narrow rail: icons with labels under them.
func NavRail(label string, list []NavItem, active *ui.Signal[string]) ui.Element {
	items("NavRail", label, list, active)
	slide, size := slides(), kit.Rem(0.75)
	root := ui.Column().BaseStyle(railBase).FocusGroup(ui.Vertical).Label(label)
	return root.Children(func() {
		for i, it := range list {
			on := func() bool { return active.Get() == it.ID }
			b := kit.Press(ui.ButtonBase().Label(it.Label).Checked(on).BaseStyle(railItem).Style(fgLook))
			kit.OnClick(b, sound.Select, choose(root, "NavRail", active, it.ID, i)).Children(func() {
				ui.Box().BaseStyle(railFace).Children(func() {
					ui.Show(on, func() { ui.Box().Style(cover, round, s.Background(s.Palette.Accent.Alpha(0.16)), slide) })
					glyph(it.Icon)
				})
				ui.Text(it.Label).Style(single, s.FontSize(size))
			})
		}
	})
}
