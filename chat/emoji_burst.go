package chat

import (
	"time"

	"github.com/egoist/mygo/ui"
)

var burst = []ui.Keyframe{
	{Value: 0.2},
	{At: 140 * time.Millisecond, Value: 1.15, Ease: ui.EaseOut},
	{At: 260 * time.Millisecond, Value: 1, Ease: ui.EaseOut},
}

// EmojiBurst is a big emoji message that bounces.
func EmojiBurst(emoji string) ui.Element {
	if emoji == "" {
		panic("chat: EmojiBurst needs an emoji")
	}
	return ui.Text(emoji).Label(emoji).Style(rem(3), hugged, ui.LivePose(ui.AnimatedPose{Scale: ui.Keyframes(burst)}))
}
