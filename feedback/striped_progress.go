package feedback

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StripedProgress is a bar whose fill carries moving stripes.
func StripedProgress[V ui.FloatValue](label string, value V) ui.Element {
	v := fraction("StripedProgress", ui.Untrack(named("StripedProgress", label)), "value", value)
	fill, run := eases(v, ui.Smooth), pulse(0, 1, 700*time.Millisecond, ui.Linear)
	height := kit.Space(2.5)
	period := func() float32 { return height() * 2 * 1.4142 }
	return track(10, 1.25).Role(ui.RoleProgress).Label(label).Range(0, 1, v).Children(func() {
		ui.Box().Style(lane, s.Radius(kit.Space(1.25)), s.Background(s.Palette.Accent), s.Overflow(s.Clip), share(fill.Get)).Children(func() {
			ui.Box().Style(over, ui.LivePose(func() s.Transform { return s.Transform{X: run.Get() * period()} }),
				s.Dynamic(func() s.Attr {
					h := height()
					return s.Of(s.Left(s.Offset(-period())),
						ui.GradientFill(ui.Stripes{Color: s.Palette.AccentText.Alpha(0.22), Width: h, Gap: h, Angle: 45}))
				}))
		})
	})
}
