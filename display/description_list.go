package display

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	describedBase = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Width(s.Fill), s.Gap(12), s.Padding(8, 12))
	ruleBase      = s.Of(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
)

// DescriptionList fades in key and value rows with dividers.
func DescriptionList[V ui.ListValue[KeyValuePair]](items V) ui.Element {
	all := follow("DescriptionList", items, KeyValuePair.id)
	return ui.Column().Style(s.Width(s.Fill), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(kit.Radius(1))).Children(func() {
		rows(all, func(i int, at func() spot[KeyValuePair]) {
			row := ui.Column().Style(s.Width(s.Fill))
			kit.Arrive(row, kit.From{Fade: 1}, time.Duration(i)*40*time.Millisecond).Children(func() {
				ui.Box().BaseStyle(ruleBase).Hidden(func() bool { return at().index == 0 })
				ui.Box().BaseStyle(describedBase).Children(func() {
					kit.Muted(func() string { return at().item.Key }).Style(s.Width(kit.Rem(10)))
					ui.Text(func() string { return at().item.Value }).Style(s.Grow(1))
				})
			})
		})
	})
}
