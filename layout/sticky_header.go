package layout

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var stickyShade = s.Shadow(s.BoxShadow{Y: 1, Blur: 4, Color: kit.Shade(0.1)})

// StickyHeader tops a scroll; its shadow fades in once scrolled.
func StickyHeader(header, content func()) ui.Element {
	need("StickyHeader", "header", header)
	need("StickyHeader", "content", content)
	st := ui.NewScrollState()
	return ui.Column().Style(s.Overflow(s.Clip)).Children(func() {
		head := ui.Box().BaseStyle(rowed, s.Gap(8), s.Padding(8, 12)).
			Style(s.Width(s.Fill), s.Background(s.Palette.Background), ui.Animate(&ui.Transition{Animation: ui.Snappy, Shadow: true}),
				s.When(func() bool { return st.Y() > 0 }, stickyShade)).
			Children(header)
		ui.ScrollView().Style(equal).TrackScroll(st).Focusable().FocusRingOffset(-2).LabelledBy(head).Children(content)
	})
}
