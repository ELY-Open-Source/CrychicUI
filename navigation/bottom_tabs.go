package navigation

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	bottomBase = s.Of(across, s.Padding(6, 8))
	bottomItem = s.Of(s.Direction(s.Vertical), s.Align(s.Center), s.Gap(4), s.Padding(6, 0))
	bottomLook = s.Of(s.Grow(1), s.Basis(0), muted, s.Checked(accent))
	bouncy     = ui.Animate(&ui.Transition{Animation: ui.Bouncy})
	lifted     = s.Of(s.Y(-2), s.Scale(1.15))
)

// BottomTabs are mobile tabs; the active icon bounces.
func BottomTabs(label string, list []NavItem, active *ui.Signal[string]) ui.Element {
	items("BottomTabs", label, list, active)
	size := kit.Rem(0.75)
	root := ui.Row().BaseStyle(bottomBase).Style(fill, framed, s.Background(s.Palette.Background)).FocusGroup(ui.Horizontal).Label(label)
	return root.Children(func() {
		for i, it := range list {
			on := func() bool { return active.Get() == it.ID }
			b := kit.Press(ui.ButtonBase().Label(it.Label).Checked(on).BaseStyle(bottomItem).Style(bottomLook))
			kit.OnClick(b, sound.Select, choose(root, "BottomTabs", active, it.ID, i)).Children(func() {
				glyph(it.Icon).Style(bouncy, s.When(on, lifted))
				ui.Text(it.Label).Style(single, s.FontSize(size))
			})
		}
	})
}
