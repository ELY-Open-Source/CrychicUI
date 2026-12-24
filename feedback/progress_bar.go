package feedback

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ProgressBar is a bar whose fill eases to the value.
func ProgressBar[L ui.StringValue, V ui.FloatValue](label L, value V) ui.Element {
	name := named("ProgressBar", label)
	v := fraction("ProgressBar", ui.Untrack(name), "value", value)
	fill := eases(v, ui.Smooth)
	return track(6, 0.75).Role(ui.RoleProgress).Label(name).Range(0, 1, v).Children(func() {
		ui.Box().Style(lane, s.Radius(kit.Space(0.75)), s.Background(s.Palette.Accent), share(fill.Get))
	})
}
