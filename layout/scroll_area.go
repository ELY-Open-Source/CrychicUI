package layout

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScrollArea scrolls content; edge shadows fade with the offset.
func ScrollArea(content func()) ui.Element {
	need("ScrollArea", "content", content)
	st, shade := ui.NewScrollState(), kit.Space(3)
	return ui.Box().Style(s.Overflow(s.Clip)).Children(func() {
		ui.ScrollView().Style(filled).TrackScroll(st).Focusable().FocusRingOffset(-2).
			Label("Scrollable area").Children(content)
		edge := func(side s.Attr, angle float32, show func() bool) {
			ink := ui.AnimateTo(func() float32 {
				if show() {
					return 1
				}
				return 0
			}, fade)
			ui.Box().PassThrough(true).Style(s.Position(s.Absolute), s.Left(0), s.Right(0), side, s.Height(shade),
				ui.GradientFill(ui.LinearGradient{From: kit.Shade(0.12), To: kit.Shade(0), Angle: angle}), ui.LiveOpacity(ink))
		}
		edge(s.Top(0), 180, func() bool { return st.Y() > 0 })
		edge(s.Bottom(0), 0, func() bool { return st.Y() < st.MaxY() })
	})
}
