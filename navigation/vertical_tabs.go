package navigation

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	sideTabsBase = s.Of(upward, s.NoShrink(true), s.Gap(2), s.Width(192))
	sideTabBase  = s.Of(s.Direction(s.Horizontal), s.Align(s.Stretch), s.NoShrink(true))
	sideTabText  = s.Padding(8, 12)
	sideTabLook  = s.Of(fill, fgLook, clear, s.Hover(lit), s.Checked(clear))
)

// VerticalTabs are tabs in a column; the indicator slides.
func VerticalTabs(label string, names []string, active *ui.Signal[string]) ui.Element {
	tabs("VerticalTabs", label, names, active)
	parts, slide, r := tabRow("VerticalTabs", label, names, active), slides(), kit.Radius(1)
	return parts.List.BaseStyle(sideTabsBase).Style(start).Children(func() {
		for _, name := range names {
			parts.Tab().Label(name).BaseStyle(sideTabBase).Style(snappy, sideTabLook, s.Radius(r)).Children(func() {
				sideline(func() bool { return active.Get() == name }, slide)
				ui.Text(name).BaseStyle(sideTabText).Style(single)
			})
		}
	})
}
