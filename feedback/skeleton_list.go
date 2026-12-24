package feedback

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SkeletonList is rows of a sheen avatar and two lines.
func SkeletonList(rows int) ui.Element {
	if rows < 1 {
		panic("feedback: SkeletonList needs a row")
	}
	line := func(width float32) {
		sheen(ui.Box().BaseStyle(s.Height(12)).Style(s.Width(s.Percent(width))), true)
	}
	return ui.Column().BaseStyle(s.Gap(16)).Style(filled).Role(ui.RoleNone).Children(func() {
		for range rows {
			ui.Box().BaseStyle(across, s.Gap(12)).Style(filled).Children(func() {
				sheen(ui.Box().BaseStyle(s.Size(40, 40)).Style(s.NoShrink(true)), true)
				ui.Column().BaseStyle(s.Gap(8)).Style(s.Grow(1)).Children(func() {
					line(40)
					line(80)
				})
			})
		}
	})
}
