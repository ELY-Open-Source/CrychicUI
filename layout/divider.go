package layout

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DividerOptions tune a Divider.
type DividerOptions struct {
	// Label follows; nil or empty leaves the line whole.
	Label func() string
}

// Divider is a hairline, labeled or not, growing from center.
func Divider(o DividerOptions) ui.Element {
	return ui.Box().BaseStyle(rowed, s.Gap(12)).Style(s.Width(s.Fill)).Children(func() {
		hair := func() {
			long := grow()
			ui.Box().Style(equal, s.Height(1), s.Background(s.Palette.Border), ui.LivePose(func() s.Transform {
				return s.Transform{ScaleX: max(long.Get(), least)}
			}))
		}
		hair()
		if o.Label != nil {
			ui.Show(func() bool { return o.Label() != "" }, func() {
				kit.Muted(o.Label).Style(s.FontSize(kit.Rem(0.85)))
				hair()
			})
		}
	})
}
