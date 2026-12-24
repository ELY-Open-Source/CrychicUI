package dashboard

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SLAOptions word the card; Budget takes the error budget left.
type SLAOptions struct{ Title, Actual, Target, Met, Missed, Budget string }

// level is a service level against its target.
type level struct {
	actual, target, left float64
	met                  bool
}

var figureBase = s.Of(s.Direction(s.Horizontal), s.Align(s.End), s.Gap(8))

// SLA shows met percent against target and error budget.
func SLA[A, T ui.FloatValue](actual A, target T, o SLAOptions) ui.Element {
	def(&o.Title, "SLA")
	def(&o.Actual, "%.2f%%")
	def(&o.Target, "Target %.2f%%")
	def(&o.Met, "Met")
	def(&o.Missed, "Missed")
	def(&o.Budget, "%s of error budget left")
	readActual, readTarget := num(actual), num(target)
	now := ui.NewMemo(func() level {
		v := level{actual: readActual(), target: readTarget()}
		if v.actual < 0 || v.actual > 100 || v.target <= 0 || v.target > 100 || !finite(v.actual) || !finite(v.target) {
			panic("dashboard: SLA needs actual in [0,100] and target in (0,100]")
		}
		v.met = v.actual >= v.target
		switch {
		case v.target == 100 && v.actual == 100:
			v.left = 1
		case v.target < 100:
			v.left = max(0, 1-(100-v.actual)/(100-v.target))
		}
		return v
	})
	met := func() bool { return now.Get().met }
	ink := func() s.Color {
		switch v := now.Get(); {
		case !v.met:
			return s.Palette.Danger
		case v.left < 0.25:
			return s.Palette.Warning
		}
		return s.Palette.Success
	}
	return card().Children(func() {
		kit.CardHead("shield-check", o.Title, func() {
			kit.Chip(either(met, o.Met, o.Missed), either(met, s.Palette.Success, s.Palette.Danger))
		})
		stack(s.Gap(10), s.Padding(12)).Children(func() {
			ui.Box().BaseStyle(figureBase).Style(filled).Children(func() {
				kit.Numeric(func() string { return fmt.Sprintf(o.Actual, now.Get().actual) }).Style(rem(1.8), bold, kept, s.TextColor(ink))
				kit.Muted(func() string { return fmt.Sprintf(o.Target, now.Get().target) }).BaseStyle(s.Padding(0, 0, 4, 0)).
					Style(rem(0.8), restLine, s.TextAlign(s.End))
			})
			progress(always(o.Title), func() float64 { return now.Get().left }, ui.AnimateColorTo(ink, ui.Snappy))
			kit.Muted(func() string { return fmt.Sprintf(o.Budget, percent(now.Get().left)) }).
				ContentTransition(ui.ContentTransition{Numeric: true}).Style(rem(0.75), kept)
		})
	})
}
