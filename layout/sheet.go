package layout

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Sheet is a centered paper page; it rises in.
func Sheet(content func()) ui.Element {
	need("Sheet", "content", content)
	page := kit.Card().BaseStyle(s.Gap(12), s.Padding(40)).Style(s.Width(s.Fill), s.MaxWidth(kit.Rem(48)), s.Margin(0, s.AutoMargin))
	return kit.Arrive(page, kit.From{Y: 12, Fade: 1}, 0).Children(content)
}
