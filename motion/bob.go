package motion

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var bob = []ui.Keyframe{{Value: 0}, {At: 1200 * time.Millisecond, Value: 1, Ease: ui.EaseInOut},
	{At: 2400 * time.Millisecond, Value: 0, Ease: ui.EaseInOut}}

// Bob floats content up and down in a loop.
func Bob(content func()) ui.Element {
	if content == nil {
		panic("motion: Bob needs content")
	}
	k, rise := ui.Keyframes(bob, forever), kit.Space(1.5)
	return ui.Box().Style(ui.LivePose(func() s.Transform { return s.Transform{Y: -rise() * k.Get()} })).Children(content)
}
