package geo

import (
	"fmt"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Step is one route leg; Turn names an icon.
type Step struct {
	ID, Text, Turn string
	Meters         float64
	Minutes        int
}

// DirectionsOptions word the route and its arrival.
type DirectionsOptions struct {
	Title, Time, Hours, Arrive string
	Imperial                   bool
	Units                      Units
}

// Directions lists a route's steps on a rail, with totals.
func Directions[V ui.ListValue[Step]](steps V, o DirectionsOptions) ui.Element {
	def(&o.Title, "Directions")
	def(&o.Time, "%d min")
	def(&o.Hours, "%d h %d min")
	def(&o.Arrive, "You have arrived")
	o.Units.fill()
	list := listed(steps, func(p Step) string { return p.ID }, fmt.Sprintf("geo: Directions %q", o.Title), func(all []Step) {
		if len(all) == 0 {
			panic(fmt.Sprintf("geo: Directions %q needs steps", o.Title))
		}
		for _, p := range all {
			if strings.TrimSpace(p.Text) == "" || strings.TrimSpace(p.Turn) == "" || p.Minutes < 0 || p.Minutes > 100000 {
				panic(fmt.Sprintf("geo: Directions step %q needs text, a turn icon and 0 to 100,000 minutes", p.Text))
			}
			meters("Directions", p.Text, p.Meters)
		}
		meters("Directions", o.Title, route(all).Meters)
	})
	return card(s.Gap(12), s.Padding(16)).Children(func() {
		ui.Box().BaseStyle(row, s.Gap(12)).Style(filled).Children(func() {
			tile(always("route"), always(s.Palette.Accent), 9)
			ui.Text(o.Title).Style(rem(0.92), bold, rest)
		})
		ui.Box().BaseStyle(row, s.Gap(6)).Style(filled, s.Wrap(true)).Children(func() {
			chip := func(mark string, text func() string) {
				ui.Box().BaseStyle(badgeBase).Style(kept, pill, s.Background(s.Palette.SurfaceHover)).Children(func() {
					glyph(mark, 12).Style(muted)
					capped(ui.Text(text), 56).Style(rem(0.72), bold)
				})
			}
			chip("navigation", func() string { return span(route(list.all.Get()).Meters, o.Imperial, o.Units) })
			chip("clock", func() string { return duration(route(list.all.Get()).Minutes, o.Time, o.Hours) })
		})
		ui.Column().Style(filled).Role(ui.RoleList).Label(o.Title).Children(func() {
			arrive := kit.Stagger()
			list.each(list.ids, func(id string, step func() Step) {
				arrive(stop(func() string { return step().Turn }, func() string { return step().Text }, func() string {
					if step().Meters > 0 {
						return span(step().Meters, o.Imperial, o.Units)
					}
					return ""
				}, pick(func() bool { return list.index(id) == 0 }, s.Palette.Accent, s.Palette.TextMuted), false))
			})
			arrive(stop(always("flag"), always(o.Arrive), always(""), always(s.Palette.Danger), true))
		})
	})
}

// route is the total of all steps.
func route(all []Step) (sum Step) {
	for _, p := range all {
		sum.Meters += p.Meters
		sum.Minutes += p.Minutes
	}
	return sum
}

// stop is a row on the rail, ending at last.
func stop(mark, text, meta func() string, ink func() s.Color, last bool) ui.Element {
	line := ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Stretch), s.Gap(12)).Style(filled).Role(ui.RoleListItem)
	return line.Children(func() {
		ui.Column().BaseStyle(s.Width(32), s.Align(s.Center)).Style(kept).Children(func() {
			ui.Box().BaseStyle(centered, s.Size(32)).Style(pill, s.TextColor(ink), s.Background(func() s.Color { return ink().Alpha(0.12) })).
				Children(func() { swap(mark, 16) })
			if !last {
				ui.Box().BaseStyle(s.Width(2), s.MinHeight(8)).Style(s.Grow(1), s.Background(s.Palette.Border))
			}
		})
		ui.Column().BaseStyle(s.Gap(2), s.Padding(6, 0, 12, 0)).Style(rest).Children(func() {
			ui.Text(text).Style(rem(0.84), filled)
			when(meta, func() { kit.Muted(meta).Style(rem(0.72), filled, single) })
		})
	})
}
