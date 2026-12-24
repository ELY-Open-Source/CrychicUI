package motion

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// jump holds heights in spaces.
var jump = []ui.Keyframe{{Value: 0}, {At: 160 * time.Millisecond, Value: -3, Ease: ui.EaseOut},
	{At: 320 * time.Millisecond, Value: 0, Ease: ui.EaseIn}, {At: 400 * time.Millisecond, Value: -1, Ease: ui.EaseOut},
	{At: 480 * time.Millisecond, Value: 0, Ease: ui.EaseIn}}

// Jump bounces content once each time run changes.
func Jump(run func() uint64, content func()) ui.Element {
	if content == nil {
		panic("motion: Jump needs content")
	}
	y, unit := changing("Jump", run, jump), kit.Space(1)
	return ui.Box().Style(ui.LivePose(func() s.Transform { return s.Transform{Y: y.Get() * unit()} })).Children(content)
}
