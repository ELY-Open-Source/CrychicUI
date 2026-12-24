package navigation

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RecentNavOptions tune a RecentNav.
type RecentNavOptions struct {
	Back, Forward, Recent string
}

// seen is a page RecentNav saw shown.
type seen struct{ loc, title string }

// RecentNav is back, forward and a menu of recent pages.
func RecentNav(label string, r *ui.Router, open *ui.Signal[bool], o RecentNavOptions) ui.Element {
	if label == "" || r == nil || open == nil {
		panic(fmt.Sprintf("navigation: RecentNav %q needs a router and open", label))
	}
	def(&o.Back, "Back")
	def(&o.Forward, "Forward")
	def(&o.Recent, "Recent pages")
	now := func() seen {
		at := seen{r.Location(), r.Title()}
		if at.title == "" {
			at.title = r.Path()
		}
		return at
	}
	var recent []seen
	// Newest first; a page seen again moves up.
	ui.Watch(now, func(at, _ seen) {
		rest := slices.DeleteFunc(slices.Clone(recent), func(p seen) bool { return p.loc == at.loc })
		recent = append([]seen{at}, rest[:min(len(rest), 7)]...)
	})
	root := ui.Row().BaseStyle(across, s.Gap(4)).Style(start).FocusGroup(ui.Horizontal).Label(label)
	went := func(event string) {
		root.SetChanged()
		kit.Log("RecentNav", event)
	}
	return root.Children(func() {
		arrowButton(o.Back, mirrored("chevron-left", "chevron-right"), func() bool { return !r.CanGoBack() }, sound.Tap, func() {
			r.Back()
			went("back")
		})
		arrowButton(o.Forward, mirrored("chevron-right", "chevron-left"), func() bool { return !r.CanGoForward() }, sound.Tap, func() {
			r.Forward()
			went("forward")
		})
		m := dropdown("RecentNav", open)
		m.Trigger.OnChange(func() { root.SetChanged() })
		opening(m.Trigger.BaseStyle(menuBase), o.Recent, open.Get).Children(func() {
			ui.Text(func() string { return now().title }).Style(bold, single).ContentTransition(ui.ContentTransition{})
			chevron(open.Get)
		})
		popup(m, 56, func() {
			for _, p := range recent {
				checked(m, p.title, func() bool { return now().loc == p.loc }, sound.Tap, nil, func() {
					if p.loc != r.Location() {
						r.Push(p.loc)
						kit.Log("RecentNav", "opened recent")
					}
				})
			}
		})
	})
}
