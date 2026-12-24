package motion

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// turns is one full turn over period.
func turns(period time.Duration) []ui.Keyframe {
	return []ui.Keyframe{{Value: 0}, {At: period, Value: 360, Ease: ui.Linear}}
}

// Spinning turns content continuously.
func Spinning(content func()) ui.Element {
	if content == nil {
		panic("motion: Spinning needs content")
	}
	spin := ui.Keyframes(turns(1600*time.Millisecond), forever)
	return ui.Box().Style(ui.LivePose(ui.AnimatedPose{Rotate: spin})).Children(content)
}
