package color

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BeforeAfterOptions tune a BeforeAfter.
type BeforeAfterOptions struct {
	// Before and After caption the two swatches.
	Before, After string
}

// BeforeAfter sets two swatches apart with an arrow.
func BeforeAfter[B, A s.ColorValue](before B, after A, o BeforeAfterOptions) ui.Element {
	from, to := follow(before), follow(after)
	if from == nil || to == nil {
		panic("color: BeforeAfter requires non-nil before or after")
	}
	def(&o.Before, "Before")
	def(&o.After, "After")
	side := func(caption string, col func() s.Color) {
		ui.Column().BaseStyle(s.Align(s.Center), s.Gap(4)).Children(func() {
			swatch(col, s.Size(64, 64))
			ui.Text(caption).Style(s.FontSize(kit.Rem(0.85)), bold)
			kit.Muted(func() string { return hexOf(col()) }).Style(s.FontSize(kit.Rem(0.75))).
				ContentTransition(ui.ContentTransition{})
		})
	}
	return ui.Row().BaseStyle(row, s.Gap(12)).Style(start).Children(func() {
		side(o.Before, from.Get)
		arrow := ui.Icon(icon.Must("arrow-right")).Style(s.Size(16, 16), s.TextColor(s.Palette.TextMuted))
		kit.Arrive(arrow, kit.From{X: -8, Fade: 1}, 150*time.Millisecond)
		side(o.After, to.Get)
	})
}
