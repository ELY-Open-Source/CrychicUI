package display

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LegendItem pairs a swatch color with a label.
type LegendItem struct {
	ID, Label string
	Color     s.Color
}

var (
	legendBase = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Width(s.Fill), s.Wrap(true), s.Gap(12))
	keyBase    = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4))
)

// Legend fades in swatches with labels.
func Legend[V ui.ListValue[LegendItem]](items V) ui.Element {
	all := follow("Legend", items, func(it LegendItem) string { return it.ID })
	return ui.Box().BaseStyle(legendBase).Children(func() {
		rows(all, func(i int, at func() spot[LegendItem]) {
			row := ui.Box().BaseStyle(keyBase)
			kit.Arrive(row, kit.From{Fade: 1}, time.Duration(i)*40*time.Millisecond).Children(func() {
				ui.Box().BaseStyle(s.Size(10, 10)).Style(s.Radius(kit.Space(0.5)), s.Background(func() s.Color {
					it := at().item
					if it.Label == "" || !paints(it.Color) {
						panic("display: Legend items need a label and color")
					}
					return it.Color
				}))
				ui.Text(func() string { return at().item.Label }).Style(s.FontSize(kit.Rem(0.85)))
			})
		})
	})
}

// paints reports a color that shows; bare literals are unset.
func paints(c s.Color) bool { return c.IsSet() && c.A != 0 }
