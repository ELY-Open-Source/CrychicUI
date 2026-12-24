package layout

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Bar rows start, center and end slots; nil stays empty.
func Bar(start, center, end func()) ui.Element {
	return ui.Box().BaseStyle(rowed, s.Gap(12), s.Padding(8, 12)).Style(s.Width(s.Fill)).Children(func() {
		for i, fill := range []func(){start, center, end} {
			slot := ui.Box().BaseStyle(rowed, s.Gap(8))
			if i != 1 {
				slot.Style(equal)
			}
			if i == 2 {
				slot.Style(s.Justify(s.End))
			}
			kit.Arrive(slot, kit.From{Fade: 1}, time.Duration(i)*60*time.Millisecond)
			if fill != nil {
				slot.Children(fill)
			}
		}
	})
}
