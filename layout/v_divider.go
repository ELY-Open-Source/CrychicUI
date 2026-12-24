package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VDivider is a vertical hairline growing from center.
func VDivider() ui.Element {
	long := grow()
	return ui.Box().Style(s.Width(1), s.Height(s.Fill), s.Background(s.Palette.Border), ui.LivePose(func() s.Transform {
		return s.Transform{ScaleY: max(long.Get(), least)}
	}))
}
