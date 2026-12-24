package display

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	accentBar = s.Of(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Bottom(0), s.Width(4), s.Background(s.Palette.Accent),
		s.Origin(0.5, 0))
	accentBody = s.Padding(16, 16, 16, 28)
)

// AccentCard is a card with an accent border growing in.
func AccentCard(content func()) ui.Element {
	need(content, "AccentCard", "content")
	return kit.Card().Style(s.Width(s.Fill), s.Overflow(s.Clip)).Children(func() {
		ui.Box().BaseStyle(accentBar).Style(s.ScaleY(growing()))
		ui.Column().BaseStyle(accentBody).Children(content)
	})
}

// growing goes from nothing to full size once.
func growing() func() float32 {
	return ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 200 * time.Millisecond, Value: 1, Ease: ui.EaseOut}}).Get
}
