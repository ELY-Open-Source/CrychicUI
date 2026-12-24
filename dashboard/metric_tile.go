package dashboard

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MetricTileOptions word the tile; Note sits under the value.
type MetricTileOptions struct {
	Icon string
	// Note follows; nil or empty shows none.
	Note func() string
}

// MetricTile shows a value, its delta and a sparkline.
func MetricTile[V, D ui.StringValue, P ui.ListValue[float64]](label string, value V, delta D, points P, o MetricTileOptions) ui.Element {
	if kit.IsNil(delta) {
		panic(fmt.Sprintf("dashboard: MetricTile %q requires non-nil delta", label))
	}
	def(&o.Icon, "activity")
	read, trend := text(value), items[float64](points)
	type metric struct {
		value  string
		points []Point
	}
	now := ui.NewMemoFunc(func() metric {
		m := metric{read(), unnamed(trend())}
		if label == "" || m.value == "" || len(m.points) < 2 {
			panic(fmt.Sprintf("dashboard: MetricTile %q needs a label, a value and two points", label))
		}
		return m
	}, nil)
	change := ui.NewMemo(text(delta)).Get
	ink := either(func() bool { return falling(change()) }, s.Palette.Danger, s.Palette.Accent)
	return card(s.Gap(8), s.Padding(16)).Children(func() {
		line(s.Gap(12)).Children(func() {
			tile(always(o.Icon), ink)
			kit.Muted(label).Style(rem(0.85), restLine)
			deltaChip(change)
		})
		ui.Column().BaseStyle(s.Gap(2)).Children(func() {
			kit.Numeric(func() string { return now.Get().value }).Style(rem(1.8), bold, kept)
			note(optional(o.Note), 0.75)
		})
		series(always(fmt.Sprintf("MetricTile %q", label)), always(label), func() []Point { return now.Get().points }, ui.AnimateColorTo(ink, ui.Snappy), 14)
	})
}
