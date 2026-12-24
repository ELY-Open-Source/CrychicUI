package layout

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScrollerOptions tune a Scroller.
type ScrollerOptions struct {
	// OnBack and OnForward run as an arrow pages.
	OnBack, OnForward func()
}

// Scroller scrolls sideways; arrows move it a page.
func Scroller(o ScrollerOptions, content func()) ui.Element {
	need("Scroller", "content", content)
	c, st := ui.Current(), ui.NewScrollState()
	atStart, atEnd := func() bool { return st.X() <= 0 }, func() bool { return st.X() >= st.MaxX() }
	var back, view, forward ui.Element
	// hand passes the focus on before its arrow turns off.
	hand := func(off func() bool, from, to *ui.Element) {
		ui.Watch(off, func(now, _ bool) {
			if now && from.Focused() {
				c.Post(func() { to.Focus() })
			}
		})
	}
	hand(atStart, &back, &forward)
	hand(atEnd, &forward, &back)
	arrow := func(glyph, label string, off func() bool, page func()) ui.Element {
		b := ui.Button("").Label(label).Disabled(off).Children(func() { ui.Icon(icon.Must(glyph)).Style(iconSize) })
		return kit.OnClick(kit.Press(b), sound.Tap, page)
	}
	return ui.Box().BaseStyle(rowed, s.Gap(8)).Style(s.Width(s.Fill)).Children(func() {
		back = arrow("chevron-left", "Scroll back", atStart, func() {
			st.ScrollTo(max(0, st.X()-view.LayoutBounds().W), 0, ui.Smooth)
			kit.Log("Scroller", "back", "x", st.X())
			if o.OnBack != nil {
				o.OnBack()
			}
		})
		view = ui.ScrollView().Style(sideways, equal).TrackScroll(st).Focusable().
			Label("Scrollable row").Children(func() {
			ui.Box().BaseStyle(rowed, s.Gap(12)).Children(content)
		})
		forward = arrow("chevron-right", "Scroll forward", atEnd, func() {
			st.ScrollTo(min(st.MaxX(), st.X()+view.LayoutBounds().W), 0, ui.Smooth)
			kit.Log("Scroller", "forward", "x", st.X())
			if o.OnForward != nil {
				o.OnForward()
			}
		})
	})
}
