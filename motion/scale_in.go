package motion

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScaleIn grows content in from 0.9 on first build.
func ScaleIn(content func()) ui.Element {
	if content == nil {
		panic("motion: ScaleIn needs content")
	}
	k := ui.Keyframes(arrive)
	return ui.Box().Style(ui.LiveOpacity(k), ui.LivePose(func() s.Transform {
		return s.Transform{Scale: 0.9 + 0.1*k.Get()}
	})).Children(content)
}
