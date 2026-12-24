package form

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RequiredLegendOptions tune a RequiredLegend.
type RequiredLegendOptions struct {
	// Text follows the mark; "Required" when empty.
	Text string
}

// RequiredLegend explains the required mark; it fades in.
func RequiredLegend(o RequiredLegendOptions) ui.Element {
	def(&o.Text, "Required")
	row := ui.Box().BaseStyle(across, s.Gap(4)).Label("* " + o.Text)
	return kit.Arrive(row, kit.From{Fade: 1}, 0).Children(func() {
		ui.Text("*").Style(s.TextColor(s.Palette.Danger), s.FontWeight(600))
		kit.Muted(o.Text)
	})
}
