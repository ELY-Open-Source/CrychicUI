package dashboard

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// KPI is one tile; Icon is Lucide, Points a trend.
type KPI struct {
	ID, Label, Value, Delta, Icon string
	Points                        []float64
}

var (
	kpisBase = s.Of(halves, s.Gap(12))
	kpiBase  = s.Of(s.Gap(6), s.Padding(12))
	kpiHead  = s.Of(across, s.Gap(6))
)

// KPIGrid shows KPI tiles in two columns; values roll.
func KPIGrid[V ui.ListValue[KPI]](tiles V) ui.Element {
	list := listed(items[KPI](tiles), func(k KPI) string { return k.ID }, "dashboard: KPIGrid", func(all []KPI) {
		if len(all) == 0 {
			panic("dashboard: KPIGrid needs tiles")
		}
		for _, k := range all {
			if k.Value == "" || len(k.Points) == 1 {
				panic(fmt.Sprintf("dashboard: KPIGrid tile %q needs a value and no single point", k.Label))
			}
		}
		unique("KPIGrid", column(all, func(k KPI) string { return k.Label }))
	})
	c := ui.Current()
	return ui.Box().BaseStyle(kpisBase).Style(filled).Role(ui.RoleGroup).Children(func() {
		arrive := kit.Stagger()
		list.each(func(_ string, tile func() KPI, _ func() int) {
			box := kit.Card().BaseStyle(kpiBase).Style(s.MinWidth(0), eased, s.Dynamic(func() s.Attr {
				return s.Hover(s.BorderColor(mixed(c.Theme(), s.Palette.Border, s.Palette.Accent, 0.5)))
			}))
			arrive(box).Children(func() { kpiTile(tile) })
		})
	})
}

// kpiTile is a label, value, delta and trend.
func kpiTile(tile func() KPI) {
	label := func() string { return tile().Label }
	ui.Box().BaseStyle(kpiHead).Style(filled, muted).Children(func() {
		ui.Show(func() bool { return tile().Icon != "" }, func() {
			last := "circle"
			glyph(func() string {
				if name := tile().Icon; name != "" {
					last = name
				}
				return last
			}, 14)
		})
		kit.Muted(label).Style(rem(0.8), restLine)
	})
	line().Children(func() {
		kit.Numeric(func() string { return tile().Value }).Style(rem(1.5), bold, restLine)
		deltaChip(func() string { return tile().Delta })
	})
	ui.Show(func() bool { return len(tile().Points) > 1 }, func() {
		var last []Point
		series(func() string { return fmt.Sprintf("KPIGrid tile %q", label()) }, label, func() []Point {
			// A trend on its way out keeps its points.
			if values := tile().Points; len(values) > 1 {
				last = unnamed(values)
			}
			return last
		}, ui.NewAnimatedColor(s.Palette.Accent, ui.Snappy), 10)
	})
}

// unnamed makes points of values without labels.
func unnamed(values []float64) []Point {
	points := make([]Point, len(values))
	for i, v := range values {
		points[i] = Point{Value: v}
	}
	return points
}
