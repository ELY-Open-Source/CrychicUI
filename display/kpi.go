package display

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// KPI pairs a big number with a sliding trend arrow.
func KPI[V, D ui.FloatValue](label string, value V, delta D) ui.Element {
	who := named("KPI", label)
	at := number(value, who, "value")
	change := checked(number(delta, who, "delta"), finite, "display: KPI delta must be finite")
	return ui.Column().BaseStyle(s.AlignSelf(s.Start), s.Gap(4)).Children(func() {
		kit.Muted(label).Style(s.FontSize(kit.Rem(0.85)))
		ui.Box().BaseStyle(valueBase).Children(func() {
			kit.Numeric(formatNumber(at)).Style(s.FontWeight(s.Bold), s.FontSize(kit.Rem(2)))
			arrow := ui.Icon(func() *ui.SVG {
				switch d := change.Get(); {
				case d > 0:
					return icon.Must("trending-up")
				case d < 0:
					return icon.Must("trending-down")
				}
				return icon.Must("minus")
			}).Style(s.Size(16, 16), s.TextColor(func() s.Color { return trend(change.Get()) }))
			kit.Arrive(arrow, kit.From{X: -4, Fade: 1}, 0)
		})
	})
}
