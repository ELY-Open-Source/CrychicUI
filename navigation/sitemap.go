package navigation

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Sitemap is a nested page list fading in.
func Sitemap(label string, list []Node, picked *ui.Signal[string]) ui.Element {
	if label == "" || len(list) == 0 || picked == nil {
		panic(fmt.Sprintf("navigation: Sitemap %q needs pages and a pick", label))
	}
	nodes("Sitemap", list)
	root, n := ui.Column().BaseStyle(upward, s.Gap(2)).FocusGroup(ui.Vertical).Label(label), 0
	var level func(list []*spot, depth int)
	level = func(list []*spot, depth int) {
		for _, p := range list {
			b := ui.ButtonBase().Label(p.node.Label).Checked(func() bool { return picked.Get() == p.path }).
				BaseStyle(across, s.Padding(4, 12), s.PaddingStart(12+20*float32(depth))).
				Style(fill, hovers, s.TextColor(s.Palette.Text), s.Checked(accent), s.Radius(kit.Radius(1)))
			kit.Arrive(kit.Press(b), kit.From{X: -8, Fade: 1}, time.Duration(n)*40*time.Millisecond)
			n++
			kit.OnClick(b, sound.Tap, choose(root, "Sitemap", picked, p.path, depth)).Children(func() {
				text := ui.Text(p.node.Label).Style(single, fill)
				if depth == 0 {
					text.Style(bold)
				}
			})
			level(p.kids, depth+1)
		}
	}
	return root.Children(func() { level(spots(list, ""), 0) })
}
