package display

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Stat is a muted label over a rolling value.
func Stat[V ui.FloatValue](label string, value V) ui.Element {
	at := number(value, named("Stat", label), "value")
	return ui.Column().BaseStyle(s.AlignSelf(s.Start), s.Gap(2)).Children(func() {
		kit.Muted(label).Style(s.FontSize(kit.Rem(0.85)))
		kit.Numeric(formatNumber(at)).Style(s.FontWeight(s.Bold), s.FontSize(kit.Rem(1.25)))
	})
}
