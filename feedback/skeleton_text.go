package feedback

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SkeletonText is n sheen lines, the last one shorter.
func SkeletonText(lines int) ui.Element {
	if lines < 1 {
		panic("feedback: SkeletonText needs a line")
	}
	return ui.Column().BaseStyle(s.Gap(8)).Style(filled).Role(ui.RoleNone).Children(func() {
		for i := range lines {
			width := s.Percent(100)
			if i == lines-1 && lines > 1 {
				width = s.Percent(60)
			}
			sheen(ui.Box().BaseStyle(s.Height(12)).Style(s.Width(width)), true)
		}
	})
}
