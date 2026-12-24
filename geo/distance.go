package geo

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DistanceOptions dress the badge.
type DistanceOptions struct {
	Icon, Time, Hours string
	// Minutes follows; nil or zero hides the time.
	Minutes  func() int
	Imperial bool
	Units    Units
}

// Distance is a pill with distance and optional time.
func Distance[V ui.FloatValue](m V, o DistanceOptions) ui.Element {
	def(&o.Icon, "navigation")
	def(&o.Time, "%d min")
	def(&o.Hours, "%d h %d min")
	o.Units.fill()
	read, time := num(m), optional(o.Minutes)
	long := checked(func() float64 {
		v := read()
		meters("Distance", o.Icon, v)
		return v
	})
	minutes := checked(func() int {
		v := time()
		if v < 0 {
			panic(fmt.Sprintf("geo: Distance %q needs minutes >= 0, got %d", o.Icon, v))
		}
		return v
	})
	root := ui.Box().BaseStyle(row, s.Gap(6), s.Padding(4, 10)).
		Style(kept, pill, s.Background(s.Palette.Accent.Alpha(0.1))).Role(ui.RoleGroup)
	return kit.Arrive(root, kit.From{Scale: 0.9, Fade: 1}, 0).Children(func() {
		glyph(o.Icon, 14).Style(accent)
		capped(kit.Numeric(func() string { return span(long.Get(), o.Imperial, o.Units) }), 28).Style(rem(0.8), bold, accent)
		ui.Show(func() bool { return minutes.Get() > 0 }, func() {
			ui.Box().BaseStyle(s.Size(3)).Style(kept, pill, s.Background(s.Palette.Accent.Alpha(0.5)))
			capped(kit.Numeric(func() string { return duration(minutes.Get(), o.Time, o.Hours) }), 28).
				Style(rem(0.78), s.TextColor(blend(s.Palette.Text, s.Palette.Accent, 0.4)))
		})
	})
}
