package shop

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SaleBadgeOptions word the badge, "%d" taking the percent.
type SaleBadgeOptions struct{ Format string }

var saleBadge = s.Of(row, s.Gap(4), s.Padding(3, 10))

// SaleBadge is a tagged discount badge that wobbles in.
func SaleBadge(percent int, o SaleBadgeOptions) ui.Element {
	if percent <= 0 || percent > 100 {
		panic(fmt.Sprintf("shop: SaleBadge percent %d is outside 1..100", percent))
	}
	def(&o.Format, "-%d%%")
	text := fmt.Sprintf(o.Format, percent)
	fast := 200 * time.Millisecond
	wobble := ui.Keyframes([]ui.Keyframe{
		{Value: -10}, {At: 140 * time.Millisecond, Value: 8, Ease: ui.EaseOut}, {At: 280 * time.Millisecond, Value: -4, Ease: ui.EaseInOut},
		{At: 420 * time.Millisecond, Value: 0, Ease: ui.EaseOut},
	})
	grown := ui.Keyframes([]ui.Keyframe{{Value: 0.6}, {At: fast, Value: 1, Ease: ui.EaseOut}})
	fade := ui.Keyframes([]ui.Keyframe{{}, {At: fast, Value: 1, Ease: ui.EaseOut}}, ui.KeyframeOptions{NonMotion: true})
	return ui.Row().BaseStyle(saleBadge).Role(ui.RoleStatus).Label(text).Style(hug, kept, pill, s.Background(s.Palette.Danger),
		s.TextColor(s.Palette.AccentText), ui.LivePose(ui.AnimatedPose{Rotate: wobble, Scale: grown}), ui.LiveOpacity(fade)).Children(func() {
		glyph("tag", 12)
		ui.Text(text).Style(size(0.8), bold, kept)
	})
}
