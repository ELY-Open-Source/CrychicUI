package display

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	statusBase = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.AlignSelf(s.Start), s.Gap(6), s.Padding(4, 8), s.Radius(999),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	pulsing = []ui.Keyframe{{Value: 0.35}, {At: 1200 * time.Millisecond, Value: 1, Ease: ui.Linear}}
)

// StatusBadge is a pill with a status dot and text.
func StatusBadge[T ui.StringValue, L ui.BoolValue](text T, live L) ui.Element {
	need(text, "StatusBadge", "text")
	need(live, "StatusBadge", "live")
	return ui.Box().BaseStyle(statusBase).Children(func() {
		ui.Show(live, func() {
			pulse := ui.Keyframes(pulsing, ui.KeyframeOptions{Repeat: ui.RepeatForever, NonMotion: true})
			ui.Box().BaseStyle(smallDot).Style(s.Background(s.Palette.Success), ui.LiveOpacity(pulse))
		}, func() { ui.Box().BaseStyle(smallDot).Style(s.Background(s.Palette.TextMuted)) })
		ui.Text(text).Style(s.FontSize(kit.Rem(0.85)))
	})
}
