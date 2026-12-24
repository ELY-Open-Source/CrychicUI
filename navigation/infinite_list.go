package navigation

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// InfiniteListOptions tune an InfiniteList.
type InfiniteListOptions struct {
	// Loading names the spinner row.
	Loading string
}

var (
	feedBase = s.Of(upward, s.Gap(4), s.Padding(8))
	waitBase = s.Of(across, s.Gap(8), s.Padding(8))
)

// InfiniteList asks for more near its end.
func InfiniteList[T any, K comparable, V ui.ListValue[T]](label string, items V, key func(T) K, loading func() bool, item func(T), more func(), o InfiniteListOptions) ui.Element {
	read := kit.List[T](items)
	if label == "" || read == nil || item == nil || more == nil {
		panic(fmt.Sprintf("navigation: InfiniteList %q needs a count, an item builder and more", label))
	}
	def(&o.Loading, "Loading")
	busy := func() bool { return loading != nil && loading() }
	all := func() []T {
		now := read()
		kit.Unique(now, key, who("InfiniteList", label))
		return now
	}
	c, st, near := ui.Current(), ui.NewScrollState(), kit.Space(30)
	asked, laid := -1, ui.NewSignal(-1)
	root := ui.ScrollView().Label(label).TrackScroll(st)
	return root.Children(func() {
		body := ui.Column().BaseStyle(feedBase).Style(fill)
		body.Children(func() {
			ui.For(all, key, func(it T) { ui.Column().Style(fill, kit.Enter).Children(func() { item(it) }) })
			ui.Show(busy, func() {
				ui.Row().BaseStyle(waitBase).Style(fill, kit.Enter).Children(func() {
					feedback.Spin(o.Loading, feedback.SpinOptions{})
					kit.Muted(o.Loading)
				})
			})
		})
		// Paint follows the layout of the rows it counts.
		body.DrawOver(func(*ui.Painter, ui.Rect) {
			if n := len(ui.Untrack(read)); n != laid.Peek() {
				c.Post(func() { laid.Set(n) })
			}
		})
		ui.Effect(func() {
			read()
			laid.Get()
			body.Repaint()
		})
		ui.Watch(func() int {
			n, tall := len(read()), body.Size().Get().Height
			if tall > 0 && laid.Get() == n && !busy() && st.MaxY()-st.Y() < near() {
				return n
			}
			return -1
		}, func(n, _ int) {
			if n < 0 || n == asked {
				return
			}
			asked = n
			kit.Log("InfiniteList", "more", "count", n)
			more()
		})
	})
}
