package display

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var ribbonBase = s.Of(s.Position(s.Absolute), s.Direction(s.Horizontal), s.Align(s.Center), s.Padding(2, 16),
	s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), s.Rotate(45))

// Ribbon slides a corner label over its content.
func Ribbon(label string, content func()) ui.Element {
	need(content, named("Ribbon", label), "content")
	return ui.Box().Style(s.AlignSelf(s.Start), s.Overflow(s.Clip)).Children(func() {
		content()
		ribbon := ui.Box().BaseStyle(ribbonBase).Style(s.Top(kit.Space(2)), s.Right(past(4)))
		kit.Arrive(ribbon, kit.From{X: 12, Fade: 1}, 0).Children(func() {
			ui.Text(label).Style(s.FontSize(kit.Rem(0.75)), s.FontWeight(s.Bold))
		})
	})
}
