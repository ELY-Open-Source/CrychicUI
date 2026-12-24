package display

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TimelineItem is one event of a Timeline.
type TimelineItem struct{ ID, Text string }

var (
	timelineBase = s.Of(s.Width(s.Fill), s.Gap(12))
	eventBase    = s.Of(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(8))
	stemBase     = s.Of(s.Width(1), s.Height(24), s.Background(s.Palette.Border))
)

// Timeline staggers vertical events with dots and a line.
func Timeline[V ui.ListValue[TimelineItem]](events V) ui.Element {
	all := follow("Timeline", events, func(it TimelineItem) string { return it.ID })
	return ui.Column().BaseStyle(timelineBase).Children(func() {
		rows(all, func(i int, at func() spot[TimelineItem]) {
			row := ui.Box().BaseStyle(eventBase)
			kit.Arrive(row, kit.From{Y: 4, Fade: 1}, time.Duration(i)*40*time.Millisecond).Children(func() {
				ui.Column().BaseStyle(s.Width(8), s.Align(s.Center)).Children(func() {
					ui.Box().BaseStyle(smallDot, s.Background(s.Palette.Accent))
					ui.Box().BaseStyle(stemBase).Hidden(func() bool { return at().last })
				})
				ui.Text(func() string { return at().item.Text }).Style(s.Grow(1))
			})
		})
	})
}
