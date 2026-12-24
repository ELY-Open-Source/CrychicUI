package desktop

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ClockItemOptions set the time layout.
type ClockItemOptions struct{ Format string }

var clockBase = s.Of(across, s.Padding(4, 8))

// ClockItem is a menu bar clock; it turns each minute.
func ClockItem(o ClockItemOptions) ui.Element {
	def(&o.Format, "Mon Jan 2  15:04")
	now := minute()
	root := ui.Box().BaseStyle(clockBase).Style(rounded(1)).Role(ui.RoleStatus)
	return kit.Arrive(root, kit.From{Y: -4, Fade: 1}, 0).Children(func() {
		kit.Numeric(func() string { return now.Get().Format(o.Format) }).BaseStyle(s.MaxWidth(240)).Style(rem(0.78), hugging)
	})
}
