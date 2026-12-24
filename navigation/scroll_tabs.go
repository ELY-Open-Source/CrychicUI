package navigation

import (
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScrollTabsOptions tune ScrollTabs.
type ScrollTabsOptions struct {
	// Back and Forth name the arrow buttons.
	Back, Forth string
	// OnBack and OnForth run as an arrow scrolls the tabs.
	OnBack, OnForth func()
}

var sideways = s.Of(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Grow(1), s.MinWidth(0))

// ScrollTabs are overflowing tabs with arrow buttons.
func ScrollTabs(label string, names []string, active *ui.Signal[string], o ScrollTabsOptions) ui.Element {
	tabs("ScrollTabs", label, names, active)
	def(&o.Back, "Scroll back")
	def(&o.Forth, "Scroll forward")
	st, step := ui.NewScrollState(), kit.Space(40)
	scroll := func(dir float32, told func()) func() {
		return func() {
			x := st.X() + dir*step()
			st.ScrollTo(min(max(0, x), st.MaxX()), 0, ui.Smooth)
			kit.Log("ScrollTabs", "scrolled", "dir", dir)
			if told != nil {
				told()
			}
		}
	}
	root := ui.Row().BaseStyle(across, s.Gap(4)).Style(fill)
	return root.Children(func() {
		arrowButton(o.Back, always("chevron-left"), func() bool { return st.X() <= 0 }, sound.Tap, scroll(-1, o.OnBack))
		ui.Box().Style(sideways).TrackScroll(st).Children(func() {
			parts, slide := tabRow("ScrollTabs", label, names, active), slides()
			parts.List.OnChange(func() { root.SetChanged() })
			all := make([]ui.Element, len(names))
			parts.List.BaseStyle(tabsBase).Children(func() {
				for i, name := range names {
					all[i] = underlined(parts.Tab(), name, func() bool { return active.Get() == name }, slide, nil)
				}
			})
			last := active.Peek()
			ui.Watch(active.Get, func(id, _ string) {
				if i := slices.Index(names, id); id != last && i >= 0 {
					all[i].ScrollIntoView(ui.ScrollIntoViewOptions{})
				}
				last = id
			})
		})
		arrowButton(o.Forth, always("chevron-right"), func() bool { return st.X() >= st.MaxX() }, sound.Tap, scroll(1, o.OnForth))
	})
}
