package navigation

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RouterTabs are tabs over r's pages, which slide.
func RouterTabs(label string, r *ui.Router, pages []Page, page func(rt *ui.Route)) ui.Element {
	at := func() int { return routed("RouterTabs", label, r, pages) }
	shown := ui.NewSignal(ui.Untrack(at))
	if page == nil {
		panic(fmt.Sprintf("navigation: RouterTabs %q needs a page builder", label))
	}
	c, reach, last, x := ui.Current(), kit.Space(8), shown.Peek(), ui.NewAnimated(0, ui.Animation{})
	ui.Watch(at, func(i, _ int) {
		if i == last {
			return
		}
		from := reach()
		if (i < last) != (c.Direction() == ui.RightToLeft) {
			from = -from
		}
		last = i
		shown.Set(i)
		x.Jump(from)
		x.Play([]ui.Keyframe{{Value: from}, {At: 250 * time.Millisecond, Ease: ui.EaseOut}})
	})
	root := ui.Column().BaseStyle(upward, s.Gap(12)).Style(fill)
	return root.Children(func() {
		parts, slide := ui.TabsBase(shown), slides()
		kit.OnChange(parts.List.Label(label), sound.Select).OnChange(func() {
			i := shown.Peek()
			r.Push(pages[i].Path)
			root.SetChanged()
			kit.Log("RouterTabs", "pushed", "index", i)
		})
		parts.List.BaseStyle(tabsBase).Children(func() {
			for i, p := range pages {
				underlined(parts.Tab(), p.Name, func() bool { return shown.Get() == i }, slide, nil)
			}
		})
		ui.Box().Style(fill, s.Overflow(s.Clip)).Children(func() {
			ui.Column().Style(fill, ui.LivePose(ui.AnimatedPose{X: x})).Children(func() { r.View(page) })
		})
	})
}
