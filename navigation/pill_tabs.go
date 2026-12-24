package navigation

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	pillsBase = s.Of(line, s.Gap(2), s.Padding(2))
	pillFace  = s.Of(across, s.Padding(6, 16))
	pillThumb = s.Of(cover, round, s.Background(s.Palette.Background), s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: kit.Shade(0.12)}))
)

// PillTabs are tabs whose pill slides to the chosen one.
func PillTabs(label string, names []string, active *ui.Signal[string]) ui.Element {
	tabs("PillTabs", label, names, active)
	parts, slide := tabRow("PillTabs", label, names, active), slides()
	return parts.List.BaseStyle(pillsBase).Style(start, round, s.Background(s.Palette.Surface)).Children(func() {
		for _, name := range names {
			parts.Tab().Label(name).BaseStyle(line).Style(snappy, fgLook, round).Children(func() {
				ui.Show(func() bool { return active.Get() == name }, func() { ui.Box().Style(pillThumb, slide) })
				ui.Row().BaseStyle(pillFace).Children(func() { ui.Text(name).Style(single) })
			})
		}
	})
}
