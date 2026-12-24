package display

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var statCardBase = s.Of(s.AlignSelf(s.Start), s.Gap(8), s.Padding(16))

// StatCard pairs a rolling value with a delta.
func StatCard[V, D ui.FloatValue](label string, value V, delta D) ui.Element {
	who := named("StatCard", label)
	at := number(value, who, "value")
	change := checked(number(delta, who, "delta"), finite, "display: StatCard delta must be finite")
	return kit.Card().BaseStyle(statCardBase).Children(func() {
		kit.Muted(label).Style(s.FontSize(kit.Rem(0.85)))
		kit.Numeric(formatNumber(at)).Style(s.FontWeight(s.Bold), s.FontSize(kit.Rem(1.5)))
		kit.Numeric(func() string { return fmt.Sprintf("%+.1f%%", change.Get()) }).
			Style(s.FontSize(kit.Rem(0.85)), s.TextColor(func() s.Color { return trend(change.Get()) }))
	})
}
