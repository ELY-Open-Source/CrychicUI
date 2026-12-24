package motion

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var shake = []ui.Keyframe{{Value: 0}, {At: 60 * time.Millisecond, Value: -1}, {At: 120 * time.Millisecond, Value: 1},
	{At: 180 * time.Millisecond, Value: -0.6}, {At: 240 * time.Millisecond, Value: 0.6}, {At: 300 * time.Millisecond, Value: 0}}

// Shake shakes content sideways each time run changes.
func Shake(run func() uint64, content func()) ui.Element {
	if content == nil {
		panic("motion: Shake needs content")
	}
	x, d := changing("Shake", run, shake), kit.Space(1.5)
	return ui.Box().Style(ui.LivePose(func() s.Transform { return s.Transform{X: x.Get() * d()} })).Children(content)
}
