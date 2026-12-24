package feedback

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SkeletonCard is a sheen image block, title and lines.
func SkeletonCard() ui.Element {
	root := kit.Card().BaseStyle(s.MaxWidth(320), s.Padding(12), s.Gap(12)).Style(filled).Role(ui.RoleNone)
	return root.Children(func() {
		sheen(ui.Box().Style(filled, s.AspectRatio(16.0/9)), false)
		sheen(ui.Box().BaseStyle(s.Height(16)).Style(s.Width(s.Percent(50))), true)
		SkeletonText(2)
	})
}
