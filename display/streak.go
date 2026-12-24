package display

import (
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var flicker = []ui.Keyframe{{Value: 1}, {At: 450 * time.Millisecond, Value: 1.08, Ease: ui.Linear},
	{At: 900 * time.Millisecond, Value: 1, Ease: ui.Linear}}

// Streak is a flickering flame beside a rolling day count.
func Streak(days func() int) ui.Element {
	need(days, "Streak", "days")
	n := checked(days, natural, "display: Streak days must be non-negative")
	return ui.Box().BaseStyle(valueBase).Children(func() {
		scale := ui.Keyframes(flicker, ui.KeyframeOptions{Repeat: ui.RepeatForever})
		ui.Icon(icon.Must("flame")).Style(s.Size(16, 16), s.TextColor(s.Palette.Warning), ui.LivePose(ui.AnimatedPose{Scale: scale}))
		kit.Numeric(func() string { return strconv.Itoa(n.Get()) }).Style(s.FontWeight(s.Bold), s.FontSize(kit.Rem(1.25)))
	})
}
