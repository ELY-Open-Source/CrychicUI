package dashboard

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RegionValue is one region and value; Code tags it.
type RegionValue struct {
	ID, Name, Code string
	Value          float64
}

// RegionsOptions word the card; Total takes the sum.
type RegionsOptions struct{ Title, Total string }

var codeBase = s.Of(s.Padding(1, 6))

// Regions ranks regions with value bars and shares.
func Regions[V ui.ListValue[RegionValue]](regions V, o RegionsOptions) ui.Element {
	def(&o.Title, "Regions")
	def(&o.Total, "%s total")
	list := listed(items[RegionValue](regions), func(r RegionValue) string { return r.ID }, fmt.Sprintf("dashboard: Regions %q", o.Title), func(all []RegionValue) {
		if len(all) == 0 {
			panic("dashboard: Regions needs regions")
		}
		total := 0.0
		for _, r := range all {
			if r.Value < 0 || !finite(r.Value) {
				panic(fmt.Sprintf("dashboard: Regions %q needs a finite value of zero or more", r.Name))
			}
			total += r.Value
		}
		unique("Regions", column(all, func(r RegionValue) string { return r.Name }))
		if !finite(total) {
			panic("dashboard: Regions total overflows")
		}
	})
	sums := ui.NewMemo(func() (v struct{ peak, total float64 }) {
		for _, r := range list.all.Get() {
			v.peak = max(v.peak, r.Value)
			v.total += r.Value
		}
		return v
	})
	// of is a share; a leaving row may pass one.
	of := func(v, whole float64) float64 {
		if whole <= 0 {
			return 0
		}
		return min(1, v/whole)
	}
	number := numbers()
	return card().Children(func() {
		kit.CardHead("map-pin", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprintf(o.Total, number(sums.Get().total)) }, s.Palette.TextMuted)
		})
		stack(bodyBase).Children(func() {
			arrive := kit.Stagger()
			list.each(func(_ string, region func() RegionValue, _ func() int) {
				name := func() string { return region().Name }
				arrive(stack(s.Gap(6))).Children(func() {
					line().Children(func() {
						code := ui.Box().BaseStyle(codeBase).Style(kept, s.Radius(kit.Space(1)), s.Background(s.Palette.Surface))
						code.Hidden(func() bool { return region().Code == "" }).Children(func() {
							ui.Text(func() string { return region().Code }).Style(s.Font("monospace"), rem(0.7), bold, kept)
						})
						ui.Text(name).Style(rem(0.85), restLine)
						kit.Numeric(func() string { return number(region().Value) }).Style(rem(0.85), bold, kept)
						kit.Muted(func() string { return percent(of(region().Value, sums.Get().total)) }).BaseStyle(s.Width(36)).
							Style(rem(0.75), kept, s.TextAlign(s.End))
					})
					progress(name, func() float64 { return of(region().Value, sums.Get().peak) }, ui.NewAnimatedColor(s.Palette.Accent, ui.Snappy))
				})
			})
		})
	})
}
