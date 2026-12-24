package dashboard

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Goal is one quarter's current and target values.
type Goal struct {
	ID, Quarter string
	Current     float64
	Target      float64
}

// GoalProgressOptions word the card; Of takes current and target.
type GoalProgressOptions struct{ Title, Of, Met string }

// GoalProgress shows goal bars by quarter; met goals turn green.
func GoalProgress[V ui.ListValue[Goal]](goals V, o GoalProgressOptions) ui.Element {
	def(&o.Title, "Goals")
	def(&o.Of, "%s of %s")
	def(&o.Met, "%d of %d met")
	list := listed(items[Goal](goals), func(g Goal) string { return g.ID }, fmt.Sprintf("dashboard: GoalProgress %q", o.Title), func(all []Goal) {
		if len(all) == 0 {
			panic("dashboard: GoalProgress needs goals")
		}
		for _, g := range all {
			if g.Current < 0 || g.Target <= 0 || !finite(g.Current) || !finite(g.Target) {
				panic(fmt.Sprintf("dashboard: GoalProgress %q needs current of zero or more and a positive target", g.Quarter))
			}
			if !finite(100 * (g.Current / g.Target)) {
				panic(fmt.Sprintf("dashboard: GoalProgress %q percent overflows", g.Quarter))
			}
		}
		unique("GoalProgress", column(all, func(g Goal) string { return g.Quarter }))
	})
	number := numbers()
	return card().Children(func() {
		kit.CardHead("target", o.Title, func() {
			kit.Chip(func() string {
				met := 0
				for _, g := range list.all.Get() {
					if g.Current >= g.Target {
						met++
					}
				}
				return fmt.Sprintf(o.Met, met, len(list.all.Get()))
			}, s.Palette.Success)
		})
		stack(s.Gap(14), s.Padding(12)).Children(func() {
			arrive := kit.Stagger()
			list.each(func(_ string, goal func() Goal, _ func() int) {
				name := func() string { return goal().Quarter }
				reached := func() float64 { return goal().Current / goal().Target }
				done := func() bool { return reached() >= 1 }
				ink := either(done, s.Palette.Success, s.Palette.Accent)
				arrive(stack(s.Gap(6))).Children(func() {
					line().Children(func() {
						ui.Text(name).Style(rem(0.85), bold, kept)
						kit.Muted(func() string { return fmt.Sprintf(o.Of, number(goal().Current), number(goal().Target)) }).
							Style(rem(0.75), restLine)
						ui.Show(done, func() { glyph("circle-check", 14).Style(s.TextColor(s.Palette.Success)) })
						kit.Numeric(func() string { return percent(reached()) }).Style(rem(0.85), bold, kept, s.TextColor(ink))
					})
					progress(name, func() float64 { return min(1, reached()) }, ui.AnimateColorTo(ink, ui.Snappy))
				})
			})
		})
	})
}
