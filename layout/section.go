package layout

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Section is a muted heading, growing divider and body.
func Section[V ui.StringValue](title V, content func()) ui.Element {
	need("Section", "title", title)
	need(titled("Section", title), "content", content)
	return ui.Column().BaseStyle(s.Gap(8)).Children(func() {
		kit.Muted(title).Style(s.FontWeight(s.Bold), s.FontSize(kit.Rem(0.85)))
		long := grow()
		ui.Box().Style(hairs, s.NoShrink(true), ui.LivePose(func() s.Transform {
			return s.Transform{ScaleX: max(long.Get(), least), OriginX: s.Frac(0), OriginY: s.Frac(0.5)}
		}))
		ui.Column().BaseStyle(s.Gap(8)).Children(content)
	})
}
