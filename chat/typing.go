package chat

import (
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	typingBase = s.Size(6)
	typingLook = s.Of(kept, pill, s.Background(s.Palette.TextMuted))
)

// Typing is three dots bouncing in a bubble.
func Typing(label string) ui.Element {
	if label == "" {
		panic("chat: Typing needs a label")
	}
	return shellRow(4).Role(ui.RoleStatus).Label(label).Children(func() {
		phase, height := looping(900*time.Millisecond), kit.Space(1.5)
		for i := range 3 {
			ui.Box().BaseStyle(typingBase).Style(typingLook, ui.LivePose(func() s.Transform {
				lift := math.Max(0, math.Sin(2*math.Pi*(float64(phase.Get())-float64(i)*0.15)))
				return s.Transform{Y: -float32(lift) * height()}
			}))
		}
	})
}
