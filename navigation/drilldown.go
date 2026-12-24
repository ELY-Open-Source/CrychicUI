package navigation

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DrilldownOptions tune a Drilldown.
type DrilldownOptions struct {
	// Back names the row leading up.
	Back string
}

var (
	drillBase = s.Of(upward, s.Width(256), s.Padding(4))
	drillUp   = s.Of(line, s.Gap(8), s.Padding(6, 8))
)

// Drilldown slides into submenus; a back row leads out.
func Drilldown(label string, list []Node, onChoose func(path string), trail *ui.Signal[[]string], o DrilldownOptions) ui.Element {
	if label == "" || len(list) == 0 || onChoose == nil || trail == nil {
		panic(fmt.Sprintf("navigation: Drilldown %q needs nodes, a choice and a trail", label))
	}
	nodes("Drilldown", list)
	def(&o.Back, "Back")
	level := func(trail []string) []Node {
		at := list
		for _, name := range trail {
			i := slices.IndexFunc(at, func(n Node) bool { return n.Label == name && n.Children != nil })
			if i < 0 {
				panic(fmt.Sprintf("navigation: Drilldown %q trail %v leads to no submenu", label, trail))
			}
			at = at[i].Children
		}
		return at
	}
	needs(func() bool { level(trail.Get()); return true }, "")
	root := ui.Column().BaseStyle(drillBase).Style(framed, s.Overflow(s.Clip), s.Radius(kit.Radius(1))).Label(label)
	tap := func(event string) {
		sound.Play(sound.Tap)
		kit.Log("Drilldown", event, "depth", len(trail.Peek()))
	}
	return root.Children(func() {
		kit.Slide(func() int { return len(trail.Get()) }, func(depth int) {
			// A pane sliding out keeps the trail it showed.
			mine := slices.Clone(trail.Peek())
			here := func() []string {
				if now := trail.Get(); len(now) == depth {
					mine = slices.Clone(now)
				}
				return mine
			}
			ui.Column().BaseStyle(bodyBase).Style(fill).FocusGroup(ui.Vertical).Children(func() {
				if depth > 0 {
					up := kit.Press(ui.ButtonBase().Label(o.Back).BaseStyle(drillUp).Style(fill, accent, hovers, s.Radius(kit.Radius(1))))
					up.OnClick(func() {
						if now := trail.Peek(); len(now) == depth {
							trail.Set(slices.Clone(now[:depth-1]))
							root.SetChanged()
							tap("up")
						}
					}).Children(func() {
						glyph("chevron-left")
						ui.Text(func() string { return here()[depth-1] }).Style(bold, single)
					})
				}
				ui.For(func() []string {
					at := level(here())
					names := make([]string, len(at))
					for i, n := range at {
						names[i] = n.Label
					}
					return names
				}, same, func(name string) {
					at := level(ui.Untrack(here))
					n := at[slices.IndexFunc(at, func(n Node) bool { return n.Label == name })]
					rowBase(name).OnClick(func() {
						path := append(slices.Clone(mine), name)
						if n.Children == nil {
							onChoose(strings.Join(path, "/"))
							tap("chose")
						} else if len(trail.Peek()) == depth {
							trail.Set(path)
							root.SetChanged()
							tap("down")
						}
					}).Children(func() {
						ui.Text(name).Style(single, s.Grow(1))
						if n.Children != nil {
							glyph("chevron-right").Style(muted)
						}
					})
				})
			})
		})
	})
}
