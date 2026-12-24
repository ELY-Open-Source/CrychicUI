package dashboard

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScoreGoal is one scorecard goal.
type ScoreGoal struct {
	ID, Label       string
	Current, Target float64
}

// ScorecardOptions word the card; Count and Of take numbers.
type ScorecardOptions struct{ Title, Met, Behind, Count, Of string }

// Scorecard lists goals with progress and a status per row.
func Scorecard[V ui.ListValue[ScoreGoal]](goals V, o ScorecardOptions) ui.Element {
	def(&o.Title, "Scorecard")
	def(&o.Met, "Met")
	def(&o.Behind, "Behind")
	def(&o.Count, "%d of %d met")
	def(&o.Of, "%s of %s")
	list := listed(items[ScoreGoal](goals), func(g ScoreGoal) string { return g.ID }, fmt.Sprintf("dashboard: Scorecard %q", o.Title), func(all []ScoreGoal) {
		if len(all) == 0 {
			panic("dashboard: Scorecard needs goals")
		}
		for _, g := range all {
			if g.Current < 0 || g.Target <= 0 || !finite(g.Current) || !finite(g.Target) || !finite(g.Current/g.Target) {
				panic(fmt.Sprintf("dashboard: Scorecard goal %q needs current of zero or more and a positive target", g.Label))
			}
		}
		unique("Scorecard", column(all, func(g ScoreGoal) string { return g.Label }))
	})
	met := ui.NewMemo(func() int {
		n := 0
		for _, g := range list.all.Get() {
			if g.Current >= g.Target {
				n++
			}
		}
		return n
	})
	number := numbers()
	return card().Children(func() {
		kit.CardHead("clipboard-check", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprintf(o.Count, met.Get(), len(list.all.Get())) },
				either(func() bool { return met.Get() < len(list.all.Get()) }, s.Palette.Warning, s.Palette.Success))
		})
		stack(s.Padding(4, 12, 8, 12)).Children(func() {
			arrive := kit.Stagger()
			list.each(func(_ string, goal func() ScoreGoal, place func() int) {
				label := func() string { return goal().Label }
				done := func() bool { return goal().Current >= goal().Target }
				ink := either(done, s.Palette.Success, s.Palette.Warning)
				row := ui.Box().BaseStyle(eventBase).Style(filled, ruled(func() bool { return place() < list.last() }))
				arrive(row).Children(func() {
					glyph(either(done, "circle-check", "circle-alert"), 16).Style(s.TextColor(ink))
					ui.Column().BaseStyle(s.Gap(4)).Style(flexible).Children(func() {
						line().Children(func() {
							ui.Text(label).Style(rem(0.85), bold, restLine)
							kit.Muted(func() string { return fmt.Sprintf(o.Of, number(goal().Current), number(goal().Target)) }).
								Style(rem(0.75), kept)
						})
						progress(label, func() float64 { return min(1, goal().Current/goal().Target) }, ui.AnimateColorTo(ink, ui.Snappy))
					})
					kit.Chip(either(done, o.Met, o.Behind), ink)
				})
			})
		})
	})
}
