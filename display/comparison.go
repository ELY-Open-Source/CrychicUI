package display

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// valueBase is a row that hugs values, 8 apart.
var valueBase = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.AlignSelf(s.Start), s.Gap(8))

// Comparison shows before and after values with an arrow.
func Comparison[B, A ui.FloatValue](before B, after A) ui.Element {
	from, to := number(before, "Comparison", "before"), number(after, "Comparison", "after")
	return ui.Box().BaseStyle(valueBase).Children(func() {
		kit.Muted(formatNumber(from))
		ui.Icon(icon.Must("arrow-right")).Style(s.Size(16, 16), s.TextColor(s.Palette.TextMuted))
		kit.Numeric(formatNumber(to)).Style(s.FontWeight(s.Bold), s.TextColor(func() s.Color { return trend(to() - from()) }))
	})
}
