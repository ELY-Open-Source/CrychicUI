package motion

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FlipIn turns content in about its top edge.
func FlipIn(content func()) ui.Element {
	if content == nil {
		panic("motion: FlipIn needs content")
	}
	k, depth := ui.Keyframes(arrive), kit.Space(200)
	return ui.Box().Style(ui.LiveOpacity(k), ui.LivePose(func() s.Transform {
		return s.Transform{RotateX: -90 * (1 - k.Get()), Perspective: depth(), OriginX: s.Frac(0.5), OriginY: s.Frac(0)}
	})).Children(content)
}
