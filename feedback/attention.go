package feedback

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Attention pulses a ring around its content while on.
func Attention[V ui.BoolValue](on V, content func()) ui.Element {
	needed("Attention", "", "on", on)
	if content == nil {
		panic("feedback: Attention needs content")
	}
	c := ui.Current()
	return ui.Box().Style(atStart).Children(func() {
		content()
		ui.Show(on, func() {
			const beat = 1400 * time.Millisecond
			ui.Box().PassThrough(true).Style(over, s.BorderWidth(kit.Space(0.5)), s.BorderColor(s.Palette.Accent.Alpha(0.7)),
				s.Radius(func() float32 { return c.Theme().Radius + c.Theme().Space(1) }),
				ui.LivePose(ui.AnimatedPose{Scale: pulse(1, 1.08, beat, ui.EaseOut)}), ui.LiveOpacity(glow(1, 0, beat, ui.EaseOut)))
		})
	})
}
