package display

import (
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var countBase = s.Of(s.Position(s.Absolute), s.Direction(s.Horizontal), s.Align(s.Center), s.Padding(2, 4), s.Radius(999),
	s.Background(s.Palette.Danger), s.TextColor(s.Palette.AccentText), s.BorderWidth(1), s.BorderColor(s.Palette.Background))

// CountBadge shows a rolling count over a child's corner.
func CountBadge(count func() int, content func()) ui.Element {
	need(count, "CountBadge", "count")
	need(content, "CountBadge", "content")
	n := checked(count, natural, "display: CountBadge count must be non-negative")
	return ui.Box().Style(s.AlignSelf(s.Start)).Children(func() {
		content()
		out := past(1.5)
		ui.Box().BaseStyle(countBase).Style(s.Top(out), s.Right(out)).Children(func() {
			kit.Numeric(func() string {
				if n.Get() > 99 {
					return "99+"
				}
				return strconv.Itoa(n.Get())
			}).Style(s.FontSize(kit.Rem(0.75)))
		})
	})
}

// past is an inset n units beyond the parent's edge.
func past(n float32) func() float32 {
	space := kit.Space(n)
	return func() float32 { return -space() }
}
