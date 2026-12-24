package feedback

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FieldError is error text that shakes in; empty shows nothing.
func FieldError[V ui.StringValue](message V) ui.Element {
	needed("FieldError", "", "message", message)
	read, last := words(message), ""
	// The row on its way out keeps the last message.
	text := ui.NewMemo(func() string {
		if m := read(); m != "" {
			last = m
		}
		return last
	})
	return ui.Column().Style(filled).Children(func() {
		ui.Show(func() bool { return read() != "" }, func() {
			x := ui.NewAnimated(0, ui.Animation{})
			ui.Watch(text.Get, func(string, string) { x.Play(shake) })
			row := ui.Box().BaseStyle(across, s.Gap(6)).
				Style(collapse, s.TextColor(s.Palette.Danger), ui.LivePose(ui.AnimatedPose{X: x})).Role(ui.RoleStatus).Label(text)
			kit.Arrive(row, kit.From{Fade: 1}, 0).Children(func() {
				glyph("circle-alert")
				ui.Text(text).Style(s.FontSize(kit.Rem(0.85)))
			})
		})
	})
}
